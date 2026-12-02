package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/dto"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/service"
)

type MembershipHandler struct {
	members *service.MembershipService
}

func NewMembershipHandler(members *service.MembershipService) *MembershipHandler {
	return &MembershipHandler{members: members}
}

// Request godoc
// @Summary      Подать заявку в участники
// @Tags         membership
// @Produce      json
// @Security     BearerAuth
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {object}  dto.MembershipStatusResponse
// @Failure      422  {object}  dto.ErrorResponse  "NOTHING_TO_REQUEST"
// @Router       /orgs/{org}/membership/request [post]
func (h *MembershipHandler) Request(c *gin.Context) {
	status, err := h.members.Request(c.Request.Context(), orgAccess(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.MembershipStatusResponse{Status: status})
}

// RedeemCode godoc
// @Summary      Вступить по коду
// @Tags         membership
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        org   path      string           true  "Адрес организации"
// @Param        body  body      dto.CodeRequest  true  "Код приглашения"
// @Success      200   {object}  dto.MembershipStatusResponse
// @Failure      404   {object}  dto.ErrorResponse  "INVALID_CODE"
// @Failure      422   {object}  dto.ErrorResponse  "CODE_EXPIRED или CODE_EXHAUSTED"
// @Router       /orgs/{org}/membership/code [post]
func (h *MembershipHandler) RedeemCode(c *gin.Context) {
	var req dto.CodeRequest
	if !bind(c, &req) {
		return
	}
	status, err := h.members.RedeemCode(c.Request.Context(), orgAccess(c), req.Code)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.MembershipStatusResponse{Status: status})
}

// Leave godoc
// @Summary      Выйти из организации
// @Tags         membership
// @Produce      json
// @Security     BearerAuth
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {object}  dto.OKResponse
// @Failure      422  {object}  dto.ErrorResponse  "LAST_ADMIN"
// @Router       /orgs/{org}/membership [delete]
func (h *MembershipHandler) Leave(c *gin.Context) {
	if err := h.members.Leave(c.Request.Context(), orgAccess(c)); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

// Applicants godoc
// @Summary      Заявки и гости
// @Tags         membership
// @Produce      json
// @Security     BearerAuth
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {array}   dto.MemberDTO
// @Failure      403  {object}  dto.ErrorResponse
// @Router       /orgs/{org}/members/applicants [get]
func (h *MembershipHandler) Applicants(c *gin.Context) {
	rows, err := h.members.Applicants(c.Request.Context(), orgAccess(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewMembers(rows))
}

// Staff godoc
// @Summary      Лидеры организации
// @Description  Из этого списка выбирают лидеров события.
// @Tags         membership
// @Produce      json
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {array}   dto.MemberDTO
// @Router       /orgs/{org}/members/staff [get]
func (h *MembershipHandler) Staff(c *gin.Context) {
	rows, err := h.members.Staff(c.Request.Context(), orgAccess(c))
	if err != nil {
		fail(c, err)
		return
	}
	members := dto.NewMembers(rows)
	// Телефоны лидеров на публичной ручке не нужны.
	for i := range members {
		members[i].Phone = nil
	}
	c.JSON(http.StatusOK, members)
}

// Directory godoc
// @Summary      Справочник участников
// @Description  Все люди организации со статистикой. truncated - список упёрся в потолок 1000.
// @Tags         membership
// @Produce      json
// @Security     BearerAuth
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {object}  dto.DirectoryResponse
// @Failure      403  {object}  dto.ErrorResponse
// @Router       /orgs/{org}/members/directory [get]
func (h *MembershipHandler) Directory(c *gin.Context) {
	rows, truncated, err := h.members.Directory(c.Request.Context(), orgAccess(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewDirectory(rows, truncated))
}

// Stale godoc
// @Summary      Давно неактивные
// @Description  Участники без записей больше года. Только админ организации.
// @Tags         membership
// @Produce      json
// @Security     BearerAuth
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {array}   dto.StaleDTO
// @Router       /orgs/{org}/members/stale [get]
func (h *MembershipHandler) Stale(c *gin.Context) {
	rows, err := h.members.Stale(c.Request.Context(), orgAccess(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewStale(rows))
}

// SetStatus godoc
// @Summary      Статус участника
// @Tags         membership
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        org     path      string             true  "Адрес организации"
// @Param        userId  path      string             true  "Пользователь"
// @Param        body    body      dto.StatusRequest  true  "guest, pending, member или alumni"
// @Success      200     {object}  dto.OKResponse
// @Router       /orgs/{org}/members/{userId}/status [put]
func (h *MembershipHandler) SetStatus(c *gin.Context) {
	userID, valid := uuidParam(c, "userId")
	if !valid {
		return
	}
	var req dto.StatusRequest
	if !bind(c, &req) {
		return
	}
	if err := h.members.SetStatus(c.Request.Context(), orgAccess(c), userID, req.Status); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

// SetRole godoc
// @Summary      Роль участника
// @Description  Только админ организации. Последнего админа понизить нельзя.
// @Tags         membership
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        org     path      string           true  "Адрес организации"
// @Param        userId  path      string           true  "Пользователь"
// @Param        body    body      dto.RoleRequest  true  "participant, leader или admin"
// @Success      200     {object}  dto.OKResponse
// @Failure      422     {object}  dto.ErrorResponse  "LAST_ADMIN"
// @Router       /orgs/{org}/members/{userId}/role [put]
func (h *MembershipHandler) SetRole(c *gin.Context) {
	userID, valid := uuidParam(c, "userId")
	if !valid {
		return
	}
	var req dto.RoleRequest
	if !bind(c, &req) {
		return
	}
	if err := h.members.SetRole(c.Request.Context(), orgAccess(c), userID, req.Role); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

// SetTeamCard godoc
// @Summary      Должность и порядок в команде
// @Tags         membership
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        org     path      string                     true  "Адрес организации"
// @Param        userId  path      string                     true  "Пользователь"
// @Param        body    body      dto.MemberTeamCardRequest  true  "Должность и порядок"
// @Success      200     {object}  dto.OKResponse
// @Router       /orgs/{org}/members/{userId}/team-card [put]
func (h *MembershipHandler) SetTeamCard(c *gin.Context) {
	userID, valid := uuidParam(c, "userId")
	if !valid {
		return
	}
	var req dto.MemberTeamCardRequest
	if !bind(c, &req) {
		return
	}
	if err := h.members.SetTeamCard(c.Request.Context(), orgAccess(c), userID, req.ClubTitle, req.TeamOrder); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

// SetChatStatus godoc
// @Summary      Статус в общем чате
// @Tags         membership
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        org     path      string                 true  "Адрес организации"
// @Param        userId  path      string                 true  "Пользователь"
// @Param        body    body      dto.ChatStatusRequest  true  "added, invited или null"
// @Success      200     {object}  dto.OKResponse
// @Router       /orgs/{org}/members/{userId}/chat-status [put]
func (h *MembershipHandler) SetChatStatus(c *gin.Context) {
	userID, valid := uuidParam(c, "userId")
	if !valid {
		return
	}
	var req dto.ChatStatusRequest
	if !bind(c, &req) {
		return
	}
	if err := h.members.SetChatStatus(c.Request.Context(), orgAccess(c), userID, req.Status); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

// Ban godoc
// @Summary      Заблокировать
// @Description  Закрывает запись на события организации и снимает с будущих. Освободившиеся места уходят очереди.
// @Tags         membership
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        org     path      string          true  "Адрес организации"
// @Param        userId  path      string          true  "Пользователь"
// @Param        body    body      dto.BanRequest  true  "Причина"
// @Success      200     {object}  dto.CountResponse  "Сколько записей снято"
// @Router       /orgs/{org}/members/{userId}/ban [post]
func (h *MembershipHandler) Ban(c *gin.Context) {
	userID, valid := uuidParam(c, "userId")
	if !valid {
		return
	}
	var req dto.BanRequest
	if !bind(c, &req) {
		return
	}
	count, err := h.members.Ban(c.Request.Context(), orgAccess(c), userID, req.Reason)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.CountResponse{Count: count})
}

// Unban godoc
// @Summary      Снять блокировку
// @Tags         membership
// @Produce      json
// @Security     BearerAuth
// @Param        org     path      string  true  "Адрес организации"
// @Param        userId  path      string  true  "Пользователь"
// @Success      200     {object}  dto.OKResponse
// @Router       /orgs/{org}/members/{userId}/ban [delete]
func (h *MembershipHandler) Unban(c *gin.Context) {
	userID, valid := uuidParam(c, "userId")
	if !valid {
		return
	}
	if err := h.members.Unban(c.Request.Context(), orgAccess(c), userID); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

// Remove godoc
// @Summary      Исключить из организации
// @Tags         membership
// @Produce      json
// @Security     BearerAuth
// @Param        org     path      string  true  "Адрес организации"
// @Param        userId  path      string  true  "Пользователь"
// @Success      200     {object}  dto.OKResponse
// @Router       /orgs/{org}/members/{userId} [delete]
func (h *MembershipHandler) Remove(c *gin.Context) {
	userID, valid := uuidParam(c, "userId")
	if !valid {
		return
	}
	if err := h.members.Remove(c.Request.Context(), orgAccess(c), userID); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

// InviteCodes godoc
// @Summary      Коды приглашения
// @Tags         membership
// @Produce      json
// @Security     BearerAuth
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {array}   dto.InviteCodeDTO
// @Router       /orgs/{org}/invite-codes [get]
func (h *MembershipHandler) InviteCodes(c *gin.Context) {
	codes, err := h.members.InviteCodes(c.Request.Context(), orgAccess(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewInviteCodes(codes))
}

// CreateInviteCode godoc
// @Summary      Создать код приглашения
// @Tags         membership
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        org   path      string                 true  "Адрес организации"
// @Param        body  body      dto.InviteCodeRequest  true  "Код, подпись, срок, лимит"
// @Success      201   {object}  dto.InviteCodeDTO
// @Failure      409   {object}  dto.ErrorResponse  "CODE_TAKEN"
// @Router       /orgs/{org}/invite-codes [post]
func (h *MembershipHandler) CreateInviteCode(c *gin.Context) {
	var req dto.InviteCodeRequest
	if !bind(c, &req) {
		return
	}
	code, err := h.members.CreateInviteCode(c.Request.Context(), orgAccess(c), req.Code, req.Label, req.ExpiresAt, req.MaxUses)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.NewInviteCodes([]model.InviteCode{*code})[0])
}

// KnownPhones godoc
// @Summary      Известные номера
// @Tags         membership
// @Produce      json
// @Security     BearerAuth
// @Param        org  path      string  true  "Адрес организации"
// @Success      200  {array}   dto.KnownPhoneDTO
// @Router       /orgs/{org}/known-phones [get]
func (h *MembershipHandler) KnownPhones(c *gin.Context) {
	phones, err := h.members.KnownPhones(c.Request.Context(), orgAccess(c))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewKnownPhones(phones))
}

// ImportPhones godoc
// @Summary      Загрузить номера участников
// @Description  Список из группы мессенджера: по строке или через запятую. Совпавшие с профилями гости становятся участниками.
// @Tags         membership
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        org   path      string                  true  "Адрес организации"
// @Param        body  body      dto.PhoneImportRequest  true  "Номера и пометка"
// @Success      200   {object}  dto.PhoneImportResponse
// @Router       /orgs/{org}/known-phones [post]
func (h *MembershipHandler) ImportPhones(c *gin.Context) {
	var req dto.PhoneImportRequest
	if !bind(c, &req) {
		return
	}
	result, err := h.members.ImportPhones(c.Request.Context(), orgAccess(c), req.Phones, req.Note)
	if err != nil {
		fail(c, err)
		return
	}
	rejected := result.Rejected
	if rejected == nil {
		rejected = []string{}
	}
	c.JSON(http.StatusOK, dto.PhoneImportResponse{Added: result.Added, MatchedNow: result.MatchedNow, Rejected: rejected})
}
