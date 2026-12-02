package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/dto"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/service"
)

type EventHandler struct {
	events     *service.EventService
	regs       *service.RegistrationService
	attendance *service.AttendanceService
	strikes    *service.StrikeService
	files      *service.FileService
	gear       *service.GearService
}

func NewEventHandler(events *service.EventService, regs *service.RegistrationService,
	attendance *service.AttendanceService, strikes *service.StrikeService,
	files *service.FileService, gear *service.GearService) *EventHandler {
	return &EventHandler{events: events, regs: regs, attendance: attendance, strikes: strikes, files: files, gear: gear}
}

// Search godoc
// @Summary      Поиск событий
// @Description  Общий поиск по всем организациям: только опубликованные и прошедшие. Фильтры, сортировка по дате, пагинация.
// @Tags         events
// @Produce      json
// @Param        q         query     string  false  "Поиск по названию, маршруту, организации"
// @Param        org       query     string  false  "Адрес организации"
// @Param        category  query     int     false  "Сложность 1-5"
// @Param        type      query     string  false  "hike, tour, training, trip"
// @Param        scope     query     string  false  "upcoming или past"
// @Param        limit     query     int     false  "Сколько, до 100"  default(12)
// @Param        offset    query     int     false  "Смещение"         default(0)
// @Success      200       {object}  dto.EventPage
// @Router       /events [get]
func (h *EventHandler) Search(c *gin.Context) {
	limit, offset := service.ClampPage(queryInt(c, "limit", 12), queryInt(c, "offset", 0), 12, 100)
	views, total, err := h.events.ListPublic(c.Request.Context(), service.PublicEventFilter{
		OrgSlug: c.Query("org"), Query: c.Query("q"), Category: queryIntPtr(c, "category"),
		Type: c.Query("type"), Scope: c.Query("scope"), Limit: limit, Offset: offset,
	})
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.EventPage{Items: dto.NewEvents(views), Total: total, Limit: limit, Offset: offset})
}

// ByIDs godoc
// @Summary      События по списку id
// @Tags         events
// @Produce      json
// @Param        id  query     []string  true  "id событий"  collectionFormat(multi)
// @Success      200 {array}   dto.EventDTO
// @Router       /events/batch [get]
func (h *EventHandler) ByIDs(c *gin.Context) {
	var ids []uuid.UUID
	for _, raw := range c.QueryArray("id") {
		if id, err := uuid.Parse(raw); err == nil {
			ids = append(ids, id)
		}
	}
	views, err := h.events.ByIDs(c.Request.Context(), ids)
	if err != nil {
		fail(c, err)
		return
	}
	visible := views[:0]
	for _, v := range views {
		if v.Status != model.EventDraft {
			visible = append(visible, v)
		}
	}
	c.JSON(http.StatusOK, dto.NewEvents(visible))
}

// Get godoc
// @Summary      Событие
// @Description  По id или по адресу. Черновик видят только лидеры его организации.
// @Tags         events
// @Produce      json
// @Param        id   path      string  true  "id или адрес события"
// @Success      200  {object}  dto.EventDTO
// @Failure      404  {object}  dto.ErrorResponse  "HIKE_NOT_FOUND"
// @Router       /events/{id} [get]
func (h *EventHandler) Get(c *gin.Context) {
	view, err := h.events.Get(c.Request.Context(), actor(c), c.Param("id"))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewEvent(*view))
}

// Update godoc
// @Summary      Изменить событие
// @Description  Править может ответственный, идущие лидеры и админ организации. Рост вместимости сразу поднимает людей из очереди.
// @Tags         events
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string            true  "id события"
// @Param        body  body      dto.EventRequest  true  "Событие"
// @Success      200   {object}  dto.CreatedResponse
// @Failure      400   {object}  dto.ErrorResponse
// @Failure      403   {object}  dto.ErrorResponse
// @Router       /events/{id} [put]
func (h *EventHandler) Update(c *gin.Context) {
	id, valid := uuidParam(c, "id")
	if !valid {
		return
	}
	var req dto.EventRequest
	if !bind(c, &req) {
		return
	}
	event, err := h.events.Update(c.Request.Context(), actor(c), id, eventInput(req))
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.CreatedResponse{ID: event.ID, Slug: event.Slug})
}

func (h *EventHandler) status(c *gin.Context, change func(a *service.Actor, id uuid.UUID) error) {
	id, valid := uuidParam(c, "id")
	if !valid {
		return
	}
	if err := change(actor(c), id); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

// Publish godoc
// @Summary      Опубликовать черновик
// @Tags         events
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "id события"
// @Success      200  {object}  dto.OKResponse
// @Failure      409  {object}  dto.ErrorResponse  "STATUS_CHANGED"
// @Router       /events/{id}/publish [post]
func (h *EventHandler) Publish(c *gin.Context) {
	h.status(c, func(a *service.Actor, id uuid.UUID) error { return h.events.Publish(c.Request.Context(), a, id) })
}

// Unpublish godoc
// @Summary      Вернуть в черновик
// @Tags         events
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "id события"
// @Success      200  {object}  dto.OKResponse
// @Router       /events/{id}/unpublish [post]
func (h *EventHandler) Unpublish(c *gin.Context) {
	h.status(c, func(a *service.Actor, id uuid.UUID) error { return h.events.Unpublish(c.Request.Context(), a, id) })
}

// Cancel godoc
// @Summary      Отменить событие
// @Tags         events
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string                  true  "id события"
// @Param        body  body      dto.CancelEventRequest  true  "Причина"
// @Success      200   {object}  dto.OKResponse
// @Router       /events/{id}/cancel [post]
func (h *EventHandler) Cancel(c *gin.Context) {
	var req dto.CancelEventRequest
	if !bind(c, &req) {
		return
	}
	h.status(c, func(a *service.Actor, id uuid.UUID) error {
		return h.events.Cancel(c.Request.Context(), a, id, req.Reason)
	})
}

// Delete godoc
// @Summary      Удалить черновик
// @Description  Только черновик без записей и фотографий.
// @Tags         events
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "id события"
// @Success      200  {object}  dto.OKResponse
// @Failure      422  {object}  dto.ErrorResponse  "NOT_A_DRAFT, DRAFT_HAS_REGISTRATIONS, DRAFT_HAS_PHOTOS"
// @Router       /events/{id} [delete]
func (h *EventHandler) Delete(c *gin.Context) {
	h.status(c, func(a *service.Actor, id uuid.UUID) error { return h.events.DeleteDraft(c.Request.Context(), a, id) })
}

// MeetingPoint godoc
// @Summary      Место сбора
// @Description  Видно только записанным с местом и лидерам. Остальным visible=false.
// @Tags         events
// @Produce      json
// @Param        id   path      string  true  "id события"
// @Success      200  {object}  dto.MeetingPointDTO
// @Router       /events/{id}/meeting-point [get]
func (h *EventHandler) MeetingPoint(c *gin.Context) {
	id, valid := uuidParam(c, "id")
	if !valid {
		return
	}
	point, err := h.events.MeetingPoint(c.Request.Context(), actor(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.MeetingPointDTO{Visible: point.Visible, Point: point.Point, URL: point.URL})
}

// MyRegistration godoc
// @Summary      Моя запись на событие
// @Description  null, если записи нет.
// @Tags         registrations
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "id события"
// @Success      200  {object}  dto.RegistrationDTO
// @Router       /events/{id}/registration [get]
func (h *EventHandler) MyRegistration(c *gin.Context) {
	id, valid := uuidParam(c, "id")
	if !valid {
		return
	}
	reg, err := h.regs.Mine(c.Request.Context(), actor(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewRegistration(reg))
}

// Register godoc
// @Summary      Записаться
// @Description  Место или очередь. Одновременные записи не перебирают места: строка события блокируется на время записи.
// @Tags         registrations
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "id события"
// @Success      201  {object}  dto.PlacementDTO
// @Failure      409  {object}  dto.ErrorResponse  "ALREADY_REGISTERED"
// @Failure      422  {object}  dto.ErrorResponse  "PROFILE_INCOMPLETE, MEMBERS_ONLY, REGISTRATION_CLOSED, BANNED и другие"
// @Router       /events/{id}/registration [post]
func (h *EventHandler) Register(c *gin.Context) {
	id, valid := uuidParam(c, "id")
	if !valid {
		return
	}
	placement, err := h.regs.Register(c.Request.Context(), actor(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.PlacementDTO{Status: placement.Status, WaitlistPos: placement.WaitlistPos})
}

// CancelRegistration godoc
// @Summary      Отменить свою запись
// @Description  После рубежа (закрытие записи) отмена считается поздней и даёт отметку.
// @Tags         registrations
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "id события"
// @Success      200  {object}  dto.OKResponse
// @Failure      404  {object}  dto.ErrorResponse  "NOT_REGISTERED"
// @Router       /events/{id}/registration [delete]
func (h *EventHandler) CancelRegistration(c *gin.Context) {
	h.status(c, func(a *service.Actor, id uuid.UUID) error { return h.regs.Cancel(c.Request.Context(), a, id, nil) })
}

// Roster godoc
// @Summary      Состав для лидера
// @Description  Все записи с телефонами, контактами на случай ЧП, явкой и снаряжением. Только лидерам события.
// @Tags         registrations
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "id события"
// @Success      200  {object}  dto.RosterResponse
// @Failure      403  {object}  dto.ErrorResponse
// @Router       /events/{id}/roster [get]
func (h *EventHandler) Roster(c *gin.Context) {
	id, valid := uuidParam(c, "id")
	if !valid {
		return
	}
	ctx := c.Request.Context()
	data, err := h.regs.Roster(ctx, actor(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	byUser := map[uuid.UUID][]dto.EmergencyContactDTO{}
	for _, ec := range data.Contacts {
		byUser[ec.UserID] = append(byUser[ec.UserID], dto.EmergencyContactDTO{
			ID: ec.ID, FullName: ec.FullName, Phone: ec.Phone, Relation: ec.Relation, IsParent: ec.IsParent,
		})
	}
	entries := make([]dto.RosterEntryDTO, len(data.Rows))
	ids := make([]uuid.UUID, 0, len(data.Rows))
	for i, row := range data.Rows {
		contacts := byUser[row.UserID]
		if contacts == nil {
			contacts = []dto.EmergencyContactDTO{}
		}
		entries[i] = dto.NewRosterEntry(row, contacts)
		if row.Status != model.RegCancelled {
			ids = append(ids, row.UserID)
		}
	}
	gear, err := h.gear.ForEvent(ctx, actor(c), id, ids)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.RosterResponse{Entries: entries, Gear: dto.NewGearMarks(gear)})
}

// ChatRoster godoc
// @Summary      Состав для сборки чата
// @Tags         registrations
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "id события"
// @Success      200  {array}   dto.RosterEntryDTO
// @Router       /events/{id}/chat-roster [get]
func (h *EventHandler) ChatRoster(c *gin.Context) {
	id, valid := uuidParam(c, "id")
	if !valid {
		return
	}
	rows, err := h.regs.ChatRoster(c.Request.Context(), actor(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	out := make([]dto.RosterEntryDTO, len(rows))
	for i, row := range rows {
		out[i] = dto.NewRosterEntry(row, []dto.EmergencyContactDTO{})
	}
	c.JSON(http.StatusOK, out)
}

// SetChatStatus godoc
// @Summary      Добавлен ли в чат события
// @Tags         registrations
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id      path      string                 true  "id события"
// @Param        userId  path      string                 true  "Пользователь"
// @Param        body    body      dto.ChatStatusRequest  true  "added, invited или null"
// @Success      200     {object}  dto.OKResponse
// @Router       /events/{id}/participants/{userId}/chat-status [put]
func (h *EventHandler) SetChatStatus(c *gin.Context) {
	id, valid := uuidParam(c, "id")
	if !valid {
		return
	}
	userID, valid := uuidParam(c, "userId")
	if !valid {
		return
	}
	var req dto.ChatStatusRequest
	if !bind(c, &req) {
		return
	}
	if err := h.regs.SetChatStatus(c.Request.Context(), actor(c), id, userID, req.Status); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

// AddParticipant godoc
// @Summary      Записать человека вручную
// @Description  Лидер записывает участника, минуя проверки профиля и отметок.
// @Tags         registrations
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string             true  "id события"
// @Param        body  body      dto.UserIDRequest  true  "Кого записать"
// @Success      201   {object}  dto.PlacementDTO
// @Router       /events/{id}/participants [post]
func (h *EventHandler) AddParticipant(c *gin.Context) {
	id, valid := uuidParam(c, "id")
	if !valid {
		return
	}
	var req dto.UserIDRequest
	if !bind(c, &req) {
		return
	}
	placement, err := h.regs.AddParticipant(c.Request.Context(), actor(c), id, req.UserID)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.PlacementDTO{Status: placement.Status, WaitlistPos: placement.WaitlistPos})
}

// RemoveParticipant godoc
// @Summary      Снять участника
// @Description  Отмена лидером не считается поздней.
// @Tags         registrations
// @Produce      json
// @Security     BearerAuth
// @Param        id      path      string  true  "id события"
// @Param        userId  path      string  true  "Пользователь"
// @Success      200     {object}  dto.OKResponse
// @Router       /events/{id}/participants/{userId} [delete]
func (h *EventHandler) RemoveParticipant(c *gin.Context) {
	userID, valid := uuidParam(c, "userId")
	if !valid {
		return
	}
	h.status(c, func(a *service.Actor, id uuid.UUID) error {
		return h.regs.Cancel(c.Request.Context(), a, id, &userID)
	})
}

// TakeFromWaitlist godoc
// @Summary      Взять из очереди
// @Description  Лидер берёт человека из очереди вне порядка, если есть свободное место.
// @Tags         registrations
// @Produce      json
// @Security     BearerAuth
// @Param        id      path      string  true  "id события"
// @Param        userId  path      string  true  "Пользователь"
// @Success      200     {object}  dto.OKResponse
// @Failure      422     {object}  dto.ErrorResponse  "NO_FREE_SPOT, NOT_IN_WAITLIST"
// @Router       /events/{id}/waitlist/{userId}/take [post]
func (h *EventHandler) TakeFromWaitlist(c *gin.Context) {
	userID, valid := uuidParam(c, "userId")
	if !valid {
		return
	}
	h.status(c, func(a *service.Actor, id uuid.UUID) error {
		return h.regs.TakeFromWaitlist(c.Request.Context(), a, id, userID)
	})
}

// AttendanceRoster godoc
// @Summary      Состав для отметки явки
// @Tags         attendance
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "id события"
// @Success      200  {array}   dto.AttendanceEntryDTO
// @Router       /events/{id}/attendance [get]
func (h *EventHandler) AttendanceRoster(c *gin.Context) {
	id, valid := uuidParam(c, "id")
	if !valid {
		return
	}
	rows, err := h.attendance.Roster(c.Request.Context(), actor(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	out := make([]dto.AttendanceEntryDTO, len(rows))
	for i, r := range rows {
		out[i] = dto.AttendanceEntryDTO{UserID: r.UserID, FullName: r.FullName, Result: r.Result}
	}
	c.JSON(http.StatusOK, out)
}

// MarkAttendance godoc
// @Summary      Отметить явку
// @Description  arrived на сборе, затем completed, turned_back или no_show. Открывается за 2 часа до выхода.
// @Tags         attendance
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id      path      string                 true  "id события"
// @Param        userId  path      string                 true  "Пользователь"
// @Param        body    body      dto.AttendanceRequest  true  "Отметка"
// @Success      200     {object}  dto.OKResponse
// @Failure      422     {object}  dto.ErrorResponse  "HIKE_NOT_STARTED"
// @Router       /events/{id}/attendance/{userId} [put]
func (h *EventHandler) MarkAttendance(c *gin.Context) {
	userID, valid := uuidParam(c, "userId")
	if !valid {
		return
	}
	var req dto.AttendanceRequest
	if !bind(c, &req) {
		return
	}
	h.status(c, func(a *service.Actor, id uuid.UUID) error {
		return h.attendance.Mark(c.Request.Context(), a, id, userID, req.Result)
	})
}

// ClearAttendance godoc
// @Summary      Снять отметку явки
// @Tags         attendance
// @Produce      json
// @Security     BearerAuth
// @Param        id      path      string  true  "id события"
// @Param        userId  path      string  true  "Пользователь"
// @Success      200     {object}  dto.OKResponse
// @Router       /events/{id}/attendance/{userId} [delete]
func (h *EventHandler) ClearAttendance(c *gin.Context) {
	userID, valid := uuidParam(c, "userId")
	if !valid {
		return
	}
	h.status(c, func(a *service.Actor, id uuid.UUID) error {
		return h.attendance.Clear(c.Request.Context(), a, id, userID)
	})
}

// CompleteAll godoc
// @Summary      Все пришедшие дошли
// @Tags         attendance
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "id события"
// @Success      200  {object}  dto.CountResponse
// @Router       /events/{id}/attendance/complete-all [post]
func (h *EventHandler) CompleteAll(c *gin.Context) {
	id, valid := uuidParam(c, "id")
	if !valid {
		return
	}
	count, err := h.attendance.MarkAllCompleted(c.Request.Context(), actor(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.CountResponse{Count: count})
}

// Excuses godoc
// @Summary      Уважительные причины
// @Tags         strikes
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "id события"
// @Success      200  {array}   dto.ExcuseDTO
// @Router       /events/{id}/excuses [get]
func (h *EventHandler) Excuses(c *gin.Context) {
	id, valid := uuidParam(c, "id")
	if !valid {
		return
	}
	rows, err := h.strikes.Excuses(c.Request.Context(), actor(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	out := make([]dto.ExcuseDTO, len(rows))
	for i, r := range rows {
		out[i] = dto.ExcuseDTO{UserID: r.UserID, Kind: r.Kind}
	}
	c.JSON(http.StatusOK, out)
}

// Excuse godoc
// @Summary      Снять или вернуть отметку
// @Tags         strikes
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string             true  "id события"
// @Param        body  body      dto.ExcuseRequest  true  "Кому, вид, снять или вернуть"
// @Success      200   {object}  dto.OKResponse
// @Router       /events/{id}/excuses [put]
func (h *EventHandler) Excuse(c *gin.Context) {
	var req dto.ExcuseRequest
	if !bind(c, &req) {
		return
	}
	h.status(c, func(a *service.Actor, id uuid.UUID) error {
		return h.strikes.Excuse(c.Request.Context(), a, id, req.UserID, req.Kind, req.Excused)
	})
}

// Leaders godoc
// @Summary      Лидеры события
// @Description  Телефоны видят только лидеры и участники с подтверждённым местом.
// @Tags         leaders
// @Produce      json
// @Param        id   path      string  true  "id события"
// @Success      200  {array}   dto.LeaderDTO
// @Router       /events/{id}/leaders [get]
func (h *EventHandler) Leaders(c *gin.Context) {
	id, valid := uuidParam(c, "id")
	if !valid {
		return
	}
	event, leaders, err := h.events.Leaders(c.Request.Context(), actor(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	out := make([]dto.LeaderDTO, len(leaders))
	for i, l := range leaders {
		out[i] = dto.LeaderDTO{ID: l.UserID, FullName: l.FullName, Phone: l.Phone, AvatarURL: dto.MediaURL(l.AvatarKey),
			Responsible: l.UserID == event.LeaderID}
	}
	c.JSON(http.StatusOK, out)
}

// AddLeader godoc
// @Summary      Добавить лидера
// @Description  Только ответственный или админ. Лидер места участника не занимает.
// @Tags         leaders
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string             true  "id события"
// @Param        body  body      dto.UserIDRequest  true  "Кого добавить"
// @Success      200   {object}  dto.OKResponse
// @Failure      422   {object}  dto.ErrorResponse  "NOT_A_LEADER"
// @Router       /events/{id}/leaders [post]
func (h *EventHandler) AddLeader(c *gin.Context) {
	var req dto.UserIDRequest
	if !bind(c, &req) {
		return
	}
	h.status(c, func(a *service.Actor, id uuid.UUID) error {
		return h.events.AddLeader(c.Request.Context(), a, id, req.UserID)
	})
}

// RemoveLeader godoc
// @Summary      Убрать лидера
// @Tags         leaders
// @Produce      json
// @Security     BearerAuth
// @Param        id      path      string  true  "id события"
// @Param        userId  path      string  true  "Лидер"
// @Success      200     {object}  dto.OKResponse
// @Failure      422     {object}  dto.ErrorResponse  "CANNOT_REMOVE_RESPONSIBLE"
// @Router       /events/{id}/leaders/{userId} [delete]
func (h *EventHandler) RemoveLeader(c *gin.Context) {
	userID, valid := uuidParam(c, "userId")
	if !valid {
		return
	}
	h.status(c, func(a *service.Actor, id uuid.UUID) error {
		return h.events.RemoveLeader(c.Request.Context(), a, id, userID)
	})
}

// Transfer godoc
// @Summary      Передать ответственность
// @Tags         leaders
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string             true  "id события"
// @Param        body  body      dto.UserIDRequest  true  "Новый ответственный"
// @Success      200   {object}  dto.OKResponse
// @Router       /events/{id}/transfer [post]
func (h *EventHandler) Transfer(c *gin.Context) {
	var req dto.UserIDRequest
	if !bind(c, &req) {
		return
	}
	h.status(c, func(a *service.Actor, id uuid.UUID) error {
		return h.events.Transfer(c.Request.Context(), a, id, req.UserID)
	})
}

// Photos godoc
// @Summary      Альбом события
// @Description  Первый снимок - обложка.
// @Tags         photos
// @Produce      json
// @Param        id   path      string  true  "id события"
// @Success      200  {array}   dto.PhotoDTO
// @Router       /events/{id}/photos [get]
func (h *EventHandler) Photos(c *gin.Context) {
	id, valid := uuidParam(c, "id")
	if !valid {
		return
	}
	photos, err := h.files.Photos(c.Request.Context(), actor(c), id)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.NewPhotos(photos))
}

// AddPhoto godoc
// @Summary      Загрузить снимок
// @Description  Снимок и превью, уменьшенные браузером. JPEG, PNG или WebP.
// @Tags         photos
// @Accept       multipart/form-data
// @Produce      json
// @Security     BearerAuth
// @Param        id     path      string  true  "id события"
// @Param        full   formData  file    true  "Снимок"
// @Param        thumb  formData  file    true  "Превью"
// @Success      201    {object}  dto.PhotoDTO
// @Failure      400    {object}  dto.ErrorResponse  "BAD_FILE"
// @Router       /events/{id}/photos [post]
func (h *EventHandler) AddPhoto(c *gin.Context) {
	id, valid := uuidParam(c, "id")
	if !valid {
		return
	}
	full, valid := formFile(c, "full")
	if !valid {
		return
	}
	thumb, valid := formFile(c, "thumb")
	if !valid {
		return
	}
	photo, err := h.files.AddPhoto(c.Request.Context(), actor(c), id, full, thumb)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusCreated, dto.NewPhotos([]model.EventPhoto{*photo})[0])
}

// ReorderPhotos godoc
// @Summary      Порядок снимков
// @Tags         photos
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string                 true  "id события"
// @Param        body  body      dto.PhotoOrderRequest  true  "id снимков по порядку"
// @Success      200   {object}  dto.OKResponse
// @Router       /events/{id}/photos/order [put]
func (h *EventHandler) ReorderPhotos(c *gin.Context) {
	var req dto.PhotoOrderRequest
	if !bind(c, &req) {
		return
	}
	h.status(c, func(a *service.Actor, id uuid.UUID) error {
		return h.files.ReorderPhotos(c.Request.Context(), a, id, req.IDs)
	})
}

// DeletePhoto godoc
// @Summary      Удалить снимок
// @Tags         photos
// @Produce      json
// @Security     BearerAuth
// @Param        photoId  path      string  true  "id снимка"
// @Success      200      {object}  dto.OKResponse
// @Router       /photos/{photoId} [delete]
func (h *EventHandler) DeletePhoto(c *gin.Context) {
	id, valid := uuidParam(c, "photoId")
	if !valid {
		return
	}
	if err := h.files.DeletePhoto(c.Request.Context(), actor(c), id); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

// SetPhotoFeatured godoc
// @Summary      Снимок в шапку главной
// @Tags         photos
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        photoId  path      string               true  "id снимка"
// @Param        body     body      dto.FeaturedRequest  true  "В шапке или нет"
// @Success      200      {object}  dto.OKResponse
// @Router       /photos/{photoId}/featured [put]
func (h *EventHandler) SetPhotoFeatured(c *gin.Context) {
	id, valid := uuidParam(c, "photoId")
	if !valid {
		return
	}
	var req dto.FeaturedRequest
	if !bind(c, &req) {
		return
	}
	if err := h.files.SetPhotoFeatured(c.Request.Context(), actor(c), id, req.Featured); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}
