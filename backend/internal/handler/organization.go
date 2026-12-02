package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/dto"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/service"
)

type OrganizationHandler struct {
	orgs    *service.OrganizationService
	members *service.MembershipService
	events  *service.EventService
	files   *service.FileService
	gear    *service.GearService
	strikes *service.StrikeService
}

func NewOrganizationHandler(orgs *service.OrganizationService, members *service.MembershipService,
	events *service.EventService, files *service.FileService, gear *service.GearService,
	strikes *service.StrikeService) *OrganizationHandler {
	return &OrganizationHandler{orgs: orgs, members: members, events: events, files: files, gear: gear, strikes: strikes}
}

// List godoc
// @Summary      Каталог организаций
// @Description  Поиск по названию, городу и описанию с пагинацией. Сначала самые большие.
// @Tags         organizations
// @Produce      json
// @Param        q       query     string  false  "Поиск"
// @Param        limit   query     int     false  "Сколько, до 100"  default(20)
// @Param        offset  query     int     false  "Смещение"         default(0)
// @Success      200     {object}  dto.OrganizationPage
// @Router       /orgs [get]
func (h *OrganizationHandler) List(c *gin.Context) {
	limit, offset := service.ClampPage(queryInt(c, "limit", 20), queryInt(c, "offset", 0), 20, 100)
	items, total, err := h.orgs.List(c.Request.Context(), c.Query("q"), limit, offset)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.OrganizationPage{Items: dto.NewOrganizations(items), Total: total, Limit: limit, Offset: offset})
}

// Create godoc
// @Summary      Создать организацию
// @Description  Любой вошедший создаёт организацию и становится её админом. Новой организации копируется общий список снаряжения.
// @Tags         organizations
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        body  body      dto.OrganizationRequest  true  "Название и адрес"
// @Success      201   {object}  dto.OrganizationDTO
// @Failure      400   {object}  dto.ErrorResponse  "VALIDATION_ERROR, в том числе занятый адрес"
// @Router       /orgs [post]
func (h *OrganizationHandler) Create(c *gin.Context) {
	var req dto.OrganizationRequest
	if !bind(c, &req) {
		return
	}
	org, err := h.orgs.Create(c.Request.Context(), actor(c), service.OrganizationInput{
		Name: req.Name, Slug: req.Slug, Description: req.Description, City: req.City, Address: req.Address,
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.NewOrganization(org))
}

// Get godoc
// @Summary      Организация
// @Tags         organizations
// @Produce      json
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {object}  dto.OrganizationDTO
// @Failure      404  {object}  dto.ErrorResponse  "ORGANIZATION_NOT_FOUND"
// @Router       /orgs/{org} [get]
func (h *OrganizationHandler) Get(c *gin.Context) {
	c.JSON(http.StatusOK, dto.NewOrganization(orgAccess(c).Org))
}

// Update godoc
// @Summary      Изменить организацию
// @Tags         organizations
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        org   path      string                   true  "Адрес организации"
// @Param        body  body      dto.OrganizationRequest  true  "Название, описание, город"
// @Success      200   {object}  dto.OrganizationDTO
// @Failure      403   {object}  dto.ErrorResponse
// @Router       /orgs/{org} [patch]
func (h *OrganizationHandler) Update(c *gin.Context) {
	var req dto.OrganizationRequest
	if !bind(c, &req) {
		return
	}
	org, err := h.orgs.Update(c.Request.Context(), orgAccess(c), service.OrganizationInput{
		Name: req.Name, Description: req.Description, City: req.City, Address: req.Address,
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewOrganization(org))
}

// Delete godoc
// @Summary      Удалить организацию
// @Description  Удаляет организацию со всеми событиями и записями. Только админ организации.
// @Tags         organizations
// @Produce      json
// @Security     BearerAuth
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {object}  dto.OKResponse
// @Failure      403  {object}  dto.ErrorResponse
// @Router       /orgs/{org} [delete]
func (h *OrganizationHandler) Delete(c *gin.Context) {
	if err := h.orgs.Delete(c.Request.Context(), orgAccess(c)); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

// Stats godoc
// @Summary      Цифры организации
// @Description  Проведённые события, участники, суммарный набор высоты, число маршрутов.
// @Tags         organizations
// @Produce      json
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {object}  dto.StatsDTO
// @Router       /orgs/{org}/stats [get]
func (h *OrganizationHandler) Stats(c *gin.Context) {
	stats, err := h.orgs.Stats(c.Request.Context(), orgAccess(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.StatsDTO(stats))
}

// Team godoc
// @Summary      Команда
// @Description  Лидеры и админы с событиями, которые они ведут.
// @Tags         organizations
// @Produce      json
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {array}   dto.TeamMemberDTO
// @Router       /orgs/{org}/team [get]
func (h *OrganizationHandler) Team(c *gin.Context) {
	team, err := h.orgs.Team(c.Request.Context(), orgAccess(c))
	if err != nil {
		fail(c, err)
		return
	}
	out := make([]dto.TeamMemberDTO, len(team))
	for i, t := range team {
		out[i] = dto.NewTeamMember(t.Member, t.EventIDs)
	}
	c.JSON(http.StatusOK, out)
}

// Events godoc
// @Summary      События организации
// @Description  upcoming - ближайшие опубликованные, past - прошедшие, all - все со статусами, только лидерам.
// @Tags         organizations
// @Produce      json
// @Param        org    path      string  true   "Адрес организации"
// @Param        scope  query     string  false  "upcoming, past или all"  default(upcoming)
// @Success      200    {array}   dto.EventDTO
// @Router       /orgs/{org}/events [get]
func (h *OrganizationHandler) Events(c *gin.Context) {
	views, err := h.events.ListForOrg(c.Request.Context(), orgAccess(c), c.DefaultQuery("scope", "upcoming"))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewEvents(views))
}

// CreateEvent godoc
// @Summary      Создать событие
// @Description  Создаёт черновик. Автор становится ответственным и встаёт в состав лидеров.
// @Tags         events
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        org   path      string            true  "Адрес организации"
// @Param        body  body      dto.EventRequest  true  "Событие"
// @Success      201   {object}  dto.CreatedResponse
// @Failure      400   {object}  dto.ErrorResponse  "VALIDATION_ERROR с полями"
// @Failure      403   {object}  dto.ErrorResponse
// @Router       /orgs/{org}/events [post]
func (h *OrganizationHandler) CreateEvent(c *gin.Context) {
	var req dto.EventRequest
	if !bind(c, &req) {
		return
	}
	event, err := h.events.Create(c.Request.Context(), orgAccess(c), eventInput(req))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.CreatedResponse{ID: event.ID, Slug: event.Slug})
}

// HeroPhotos godoc
// @Summary      Снимки для шапки
// @Tags         organizations
// @Produce      json
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {array}   dto.PhotoDTO
// @Router       /orgs/{org}/photos/hero [get]
func (h *OrganizationHandler) HeroPhotos(c *gin.Context) {
	photos, err := h.files.HeroPhotos(c.Request.Context(), orgAccess(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewPhotos(photos))
}

// RecentPhotos godoc
// @Summary      Последние снимки
// @Tags         organizations
// @Produce      json
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {array}   dto.PhotoDTO
// @Router       /orgs/{org}/photos/recent [get]
func (h *OrganizationHandler) RecentPhotos(c *gin.Context) {
	photos, err := h.files.RecentPhotos(c.Request.Context(), orgAccess(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewPhotos(photos))
}

// Gear godoc
// @Summary      Список снаряжения
// @Tags         organizations
// @Produce      json
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {array}   dto.GearItemDTO
// @Router       /orgs/{org}/gear [get]
func (h *OrganizationHandler) Gear(c *gin.Context) {
	items, err := h.gear.Catalog(c.Request.Context(), orgAccess(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewGearItems(items))
}

// StrikeSettings godoc
// @Summary      Правила отметок
// @Tags         strikes
// @Produce      json
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {object}  dto.StrikeSettingsDTO
// @Router       /orgs/{org}/strike-settings [get]
func (h *OrganizationHandler) StrikeSettings(c *gin.Context) {
	settings, err := h.orgs.StrikeSettings(c.Request.Context(), orgAccess(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewStrikeSettings(settings))
}

// UpdateStrikeSettings godoc
// @Summary      Изменить правила отметок
// @Tags         strikes
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        org   path      string                 true  "Адрес организации"
// @Param        body  body      dto.StrikeSettingsDTO  true  "Веса, порог, срок жизни"
// @Success      200   {object}  dto.StrikeSettingsDTO
// @Failure      403   {object}  dto.ErrorResponse
// @Router       /orgs/{org}/strike-settings [put]
func (h *OrganizationHandler) UpdateStrikeSettings(c *gin.Context) {
	var req dto.StrikeSettingsDTO
	if !bind(c, &req) {
		return
	}
	settings, err := h.orgs.UpdateStrikeSettings(c.Request.Context(), orgAccess(c), service.StrikeSettingsInput{
		LateCancelWeight: req.LateCancelWeight, NoShowWeight: req.NoShowWeight,
		RestrictionThreshold: req.RestrictionThreshold, StrikeLifetimeHikes: req.StrikeLifetimeHikes, Active: req.Active,
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewStrikeSettings(settings))
}

// MyStrikes godoc
// @Summary      Мои отметки
// @Tags         strikes
// @Produce      json
// @Security     BearerAuth
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {array}   dto.StrikeDTO
// @Router       /orgs/{org}/me/strikes [get]
func (h *OrganizationHandler) MyStrikes(c *gin.Context) {
	rows, err := h.strikes.Mine(c.Request.Context(), orgAccess(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewStrikes(rows))
}

// Strikes godoc
// @Summary      Отметки участников
// @Description  Без userId - по всей организации. Только лидерам.
// @Tags         strikes
// @Produce      json
// @Security     BearerAuth
// @Param        org     path      string    true   "Адрес организации"
// @Param        userId  query     []string  false  "Чьи отметки"  collectionFormat(multi)
// @Success      200     {array}   dto.StrikeDTO
// @Router       /orgs/{org}/strikes [get]
func (h *OrganizationHandler) Strikes(c *gin.Context) {
	var ids []uuid.UUID
	for _, raw := range c.QueryArray("userId") {
		if id, err := uuid.Parse(raw); err == nil {
			ids = append(ids, id)
		}
	}
	rows, err := h.strikes.ForStaff(c.Request.Context(), orgAccess(c), ids)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewStrikes(rows))
}

// Waivers godoc
// @Summary      Бланки расписки
// @Tags         organizations
// @Produce      json
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {array}   dto.WaiverFormDTO
// @Router       /orgs/{org}/waivers [get]
func (h *OrganizationHandler) Waivers(c *gin.Context) {
	forms, err := h.files.WaiverForms(c.Request.Context(), orgAccess(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewWaiverForms(forms))
}

// SetWaiver godoc
// @Summary      Загрузить бланк расписки
// @Description  PDF, JPEG или PNG до 10 МБ. Предыдущий бланк этого вида заменяется.
// @Tags         organizations
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        org   path      string  true  "Адрес организации"
// @Param        kind  path      string  true  "adult или minor"
// @Param        file  formData  file    true  "Бланк"
// @Success      200   {object}  dto.OKResponse
// @Failure      400   {object}  dto.ErrorResponse  "BAD_FILE"
// @Router       /orgs/{org}/waivers/{kind} [put]
func (h *OrganizationHandler) SetWaiver(c *gin.Context) {
	file, valid := formFile(c, "file")
	if !valid {
		return
	}
	if _, err := h.files.SetWaiverForm(c.Request.Context(), orgAccess(c), c.Param("kind"), file); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

// RemoveWaiver godoc
// @Summary      Убрать бланк расписки
// @Tags         organizations
// @Produce      json
// @Security     BearerAuth
// @Param        org   path      string  true  "Адрес организации"
// @Param        kind  path      string  true  "adult или minor"
// @Success      200   {object}  dto.OKResponse
// @Router       /orgs/{org}/waivers/{kind} [delete]
func (h *OrganizationHandler) RemoveWaiver(c *gin.Context) {
	if err := h.files.RemoveWaiverForm(c.Request.Context(), orgAccess(c), c.Param("kind")); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

func eventInput(r dto.EventRequest) service.EventInput {
	return service.EventInput{
		Title: r.Title, Type: r.Type, RouteName: r.RouteName, Summary: r.Summary, Description: r.Description,
		Category: r.Category, DistanceKm: r.DistanceKm, ElevationGainM: r.ElevationGainM,
		DurationHours: r.DurationHours, StartsAt: r.StartsAt, MeetingPoint: r.MeetingPoint,
		MeetingPointURL: r.MeetingPointURL, RegistrationOpensAt: r.RegistrationOpensAt,
		RegistrationClosesAt: r.RegistrationClosesAt, RouteLat: r.RouteLat, RouteLon: r.RouteLon,
		RouteAltitudeM: r.RouteAltitudeM, Capacity: r.Capacity, OpenToNewcomers: r.OpenToNewcomers,
		CostAmount: r.CostAmount, CostNote: r.CostNote,
	}
}
