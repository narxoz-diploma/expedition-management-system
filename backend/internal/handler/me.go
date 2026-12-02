package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/dto"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/service"
)

type MeHandler struct {
	profiles *service.ProfileService
	orgs     *service.OrganizationService
	files    *service.FileService
	gear     *service.GearService
}

func NewMeHandler(profiles *service.ProfileService, orgs *service.OrganizationService,
	files *service.FileService, gear *service.GearService) *MeHandler {
	return &MeHandler{profiles: profiles, orgs: orgs, files: files, gear: gear}
}

// Get godoc
// @Summary      Мой профиль
// @Description  Профиль вошедшего. С параметром org добавляется его роль и статус в этой организации.
// @Tags         me
// @Produce      json
// @Security     BearerAuth
// @Param        org  query     string  false  "Адрес организации"
// @Success      200  {object}  dto.MeResponse
// @Failure      401  {object}  dto.ErrorResponse
// @Router       /me [get]
func (h *MeHandler) Get(c *gin.Context) {
	ctx := c.Request.Context()
	var org *model.Organization
	if slug := c.Query("org"); slug != "" {
		access, err := h.orgs.Access(ctx, actor(c), slug)
		if err != nil && !apperr.HasCode(err, apperr.CodeOrgNotFound) {
			fail(c, err)
			return
		}
		org = access.Org
	}
	me, err := h.profiles.Me(ctx, actor(c), org)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewMe(me.User, me.Contacts, me.Member, me.Complete))
}

// SaveProfile godoc
// @Summary      Сохранить анкету
// @Description  Анкета и контакт на случай ЧП одним запросом. Телефон приводится к виду +7XXXXXXXXXX, свой номер контактом ЧП быть не может.
// @Tags         me
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.ProfileRequest  true  "Анкета"
// @Success      200   {object}  dto.MeResponse
// @Failure      400   {object}  dto.ErrorResponse  "VALIDATION_ERROR с полями"
// @Router       /me/profile [put]
func (h *MeHandler) SaveProfile(c *gin.Context) {
	var req dto.ProfileRequest
	if !bind(c, &req) {
		return
	}
	birth, valid := dto.ParseDate(req.BirthDate)
	if !valid {
		fail(c, apperr.Validation(map[string]string{"birthDate": "Дата в виде ГГГГ-ММ-ДД"}))
		return
	}
	_, err := h.profiles.SaveProfile(c.Request.Context(), actor(c), service.ProfileInput{
		FullName: req.FullName, Phone: req.Phone, BirthDate: birth,
		Occupation: req.Occupation, Institution: req.Institution, StudyYear: req.StudyYear,
		VisitedPlaces: req.VisitedPlaces, FitnessLevel: req.FitnessLevel,
		EmergencyName: req.EmergencyName, EmergencyPhone: req.EmergencyPhone,
		EmergencyRelation: req.EmergencyRelation, EmergencyIsParent: req.EmergencyIsParent,
	})
	if err != nil {
		fail(c, err)
		return
	}
	h.Get(c)
}

// SetAvatar godoc
// @Summary      Загрузить аватар
// @Description  JPEG, PNG или WebP до 2 МБ. Старый файл удаляется.
// @Tags         me
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        file  formData  file  true  "Изображение"
// @Success      200   {object}  dto.AvatarResponse
// @Failure      400   {object}  dto.ErrorResponse  "BAD_FILE"
// @Router       /me/avatar [put]
func (h *MeHandler) SetAvatar(c *gin.Context) {
	file, valid := formFile(c, "file")
	if !valid {
		return
	}
	key, err := h.files.SetAvatar(c.Request.Context(), actor(c), file)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.AvatarResponse{AvatarURL: *dto.MediaURL(&key)})
}

// SaveTeamCard godoc
// @Summary      Карточка лидера
// @Description  Пара строк о себе и Instagram для страницы команды. Только для лидеров.
// @Tags         me
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.TeamCardRequest  true  "О себе и Instagram"
// @Success      200   {object}  dto.OKResponse
// @Failure      403   {object}  dto.ErrorResponse
// @Router       /me/team-card [put]
func (h *MeHandler) SaveTeamCard(c *gin.Context) {
	var req dto.TeamCardRequest
	if !bind(c, &req) {
		return
	}
	if err := h.profiles.SaveTeamCard(c.Request.Context(), actor(c), req.Bio, req.Instagram); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

// Events godoc
// @Summary      Мои записи
// @Description  События, на которые человек записан или стоит в очереди, во всех организациях.
// @Tags         me
// @Produce      json
// @Security     BearerAuth
// @Success      200  {array}   dto.MyEventDTO
// @Router       /me/events [get]
func (h *MeHandler) Events(c *gin.Context) {
	events, err := h.profiles.MyEvents(c.Request.Context(), actor(c))
	if err != nil {
		fail(c, err)
		return
	}
	out := make([]dto.MyEventDTO, len(events))
	for i, e := range events {
		out[i] = dto.MyEventDTO{Status: e.Status, WaitlistPos: e.WaitlistPos, Hike: dto.NewEvent(e.Event)}
	}
	c.JSON(http.StatusOK, out)
}

// Organizations godoc
// @Summary      Мои организации
// @Tags         me
// @Produce      json
// @Security     BearerAuth
// @Success      200  {array}   dto.OrganizationDTO
// @Router       /me/organizations [get]
func (h *MeHandler) Organizations(c *gin.Context) {
	orgs, err := h.orgs.Mine(c.Request.Context(), actor(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewOrganizations(orgs))
}

// Gear godoc
// @Summary      Моё снаряжение
// @Description  Отметки «есть», «будет» или «нет» по вещам из списков организаций.
// @Tags         me
// @Produce      json
// @Security     BearerAuth
// @Success      200  {array}   dto.GearMarkDTO
// @Router       /me/gear [get]
func (h *MeHandler) Gear(c *gin.Context) {
	rows, err := h.gear.Mine(c.Request.Context(), actor(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewGearMarks(rows))
}

// SetGear godoc
// @Summary      Отметить вещь
// @Tags         me
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        gearId  path      string               true  "Вещь из списка"
// @Param        body    body      dto.GearMarkRequest  true  "own, will_get или none"
// @Success      200     {object}  dto.OKResponse
// @Failure      404     {object}  dto.ErrorResponse  "GEAR_NOT_FOUND"
// @Router       /me/gear/{gearId} [put]
func (h *MeHandler) SetGear(c *gin.Context) {
	gearID, valid := uuidParam(c, "gearId")
	if !valid {
		return
	}
	var req dto.GearMarkRequest
	if !bind(c, &req) {
		return
	}
	if err := h.gear.Set(c.Request.Context(), actor(c), gearID, req.Ownership); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

// Delete godoc
// @Summary      Удалить мой аккаунт
// @Description  Стирает профиль, контакты, снаряжение и записи. Будущие места уходят очереди. Нельзя, пока человек отвечает за будущее событие.
// @Tags         me
// @Produce      json
// @Security     BearerAuth
// @Success      200  {object}  dto.OKResponse
// @Failure      422  {object}  dto.ErrorResponse  "LEADS_FUTURE_HIKE"
// @Router       /me [delete]
func (h *MeHandler) Delete(c *gin.Context) {
	a := actor(c)
	if err := h.profiles.DeleteAccount(c.Request.Context(), a, a.UserID); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}
