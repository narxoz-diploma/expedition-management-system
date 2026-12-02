package service

import (
	"context"
	"fmt"
	"net/url"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/textutil"
)

var eventTypes = map[string]bool{"hike": true, "tour": true, "training": true, "trip": true}

type EventInput struct {
	Title                string
	Type                 string
	RouteName            *string
	Summary              *string
	Description          *string
	Category             int
	DistanceKm           *float64
	ElevationGainM       *int
	DurationHours        *float64
	StartsAt             time.Time
	MeetingPoint         *string
	MeetingPointURL      *string
	RegistrationOpensAt  *time.Time
	RegistrationClosesAt *time.Time
	RouteLat             *float64
	RouteLon             *float64
	RouteAltitudeM       *int
	Capacity             int
	OpenToNewcomers      bool
	CostAmount           *int
	CostNote             *string
}

type PublicEventFilter struct {
	OrgSlug  string
	Query    string
	Category *int
	Type     string
	Scope    string
	Limit    int
	Offset   int
}

// LeaderSync - как лидер встаёт в состав события и уходит из него. Живёт в
// записи: у лидера тоже есть строка в registrations, только места участника
// она не занимает.
type LeaderSync interface {
	SyncLeader(ctx context.Context, event *model.Event, userID uuid.UUID) error
	UnsyncLeader(ctx context.Context, event *model.Event, userID uuid.UUID) error
	FillOpenSpots(ctx context.Context, eventID uuid.UUID) error
}

type MeetingPoint struct {
	Visible bool
	Point   *string
	URL     *string
}

type EventService struct {
	events  EventRepository
	orgs    OrganizationRepository
	members MemberRepository
	regs    RegistrationRepository
	sync    LeaderSync
	guard   *EventGuard
	tx      TxManager
	log     logrus.FieldLogger
	now     Clock
}

func NewEventService(events EventRepository, orgs OrganizationRepository, members MemberRepository,
	regs RegistrationRepository, sync LeaderSync, guard *EventGuard, tx TxManager, log logrus.FieldLogger) *EventService {
	return &EventService{events: events, orgs: orgs, members: members, regs: regs, sync: sync,
		guard: guard, tx: tx, log: log, now: systemClock}
}

// ListPublic - общий поиск по всем организациям: только опубликованное и
// прошедшее, черновиков и отменённых здесь нет.
func (s *EventService) ListPublic(ctx context.Context, f PublicEventFilter) ([]model.EventView, int64, error) {
	filter := model.EventFilter{
		Query: strings.TrimSpace(f.Query), Category: f.Category, Type: f.Type, Scope: f.Scope,
		Statuses: []string{model.EventPublished, model.EventCompleted},
	}
	if f.OrgSlug != "" {
		org, err := s.orgs.FindBySlug(ctx, f.OrgSlug)
		if err != nil {
			return nil, 0, notFoundOr(err, apperr.CodeOrgNotFound, "Организация не найдена")
		}
		filter.OrganizationID = &org.ID
	}
	if filter.Scope == "past" {
		filter.Sort = "date_desc"
	}
	filter.Limit, filter.Offset = ClampPage(f.Limit, f.Offset, 12, 100)
	views, total, err := s.events.List(ctx, filter)
	return views, total, internal(err)
}

// ListForOrg - события организации для её страниц. scope=all со всеми
// статусами - только лидерам: это список админки с черновиками.
func (s *EventService) ListForOrg(ctx context.Context, access OrgAccess, scope string) ([]model.EventView, error) {
	filter := model.EventFilter{OrganizationID: &access.Org.ID, Limit: 500}
	switch scope {
	case "upcoming":
		filter.Scope, filter.Statuses = "upcoming", []string{model.EventPublished}
	case "past":
		filter.Scope, filter.Sort, filter.Limit = "past", "date_desc", 50
		filter.Statuses = []string{model.EventPublished, model.EventCompleted}
	case "all":
		if err := access.RequireStaff(); err != nil {
			return nil, err
		}
		filter.Sort = "date_desc"
	default:
		return nil, apperr.BadRequest(apperr.CodeBadRequest, "scope: upcoming, past или all")
	}
	views, _, err := s.events.List(ctx, filter)
	return views, internal(err)
}

func (s *EventService) ByIDs(ctx context.Context, ids []uuid.UUID) ([]model.EventView, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	views, _, err := s.events.List(ctx, model.EventFilter{IDs: ids, Limit: len(ids)})
	return views, internal(err)
}

// Get - событие по id или адресу. Черновик для посторонних выглядит как
// несуществующий: сам факт черновика - уже информация.
func (s *EventService) Get(ctx context.Context, actor *Actor, idOrSlug string) (*model.EventView, error) {
	var view *model.EventView
	var err error
	if id, parseErr := uuid.Parse(idOrSlug); parseErr == nil {
		view, err = s.events.View(ctx, id)
	} else {
		view, err = s.events.ViewBySlug(ctx, idOrSlug)
	}
	if err != nil {
		return nil, notFoundOr(err, apperr.CodeHikeNotFound, "Событие не найдено")
	}
	ok, err := s.guard.CanView(ctx, actor, &view.Event)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errEventNotFound()
	}
	return view, nil
}

func (s *EventService) Create(ctx context.Context, access OrgAccess, in EventInput) (*model.Event, error) {
	if err := access.RequireStaff(); err != nil {
		return nil, err
	}
	event := &model.Event{OrganizationID: access.Org.ID, Status: model.EventDraft, LeaderID: access.Actor.UserID}
	if err := applyEventInput(event, in); err != nil {
		return nil, err
	}

	loc, err := time.LoadLocation(access.Org.Timezone)
	if err != nil {
		loc = time.UTC
	}
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		slug, err := s.uniqueSlug(ctx, textutil.EventSlug(in.Title, in.StartsAt, loc))
		if err != nil {
			return err
		}
		event.Slug = slug
		if err := s.events.Create(ctx, event); err != nil {
			return internal(err)
		}
		// Автор ведёт своё событие: он в составе лидеров с первой минуты.
		if _, err := s.events.AddLeader(ctx, event.ID, access.Actor.UserID, access.Actor.UserID); err != nil {
			return internal(err)
		}
		return s.sync.SyncLeader(ctx, event, access.Actor.UserID)
	})
	if err != nil {
		return nil, err
	}
	s.log.WithFields(logrus.Fields{"event_id": event.ID, "org_id": access.Org.ID}).Info("Creating new event")
	s.log.WithFields(logrus.Fields{"event_id": event.ID, "title": event.Title, "starts_at": event.StartsAt,
		"capacity": event.Capacity}).Debug("Event created")
	return event, nil
}

func (s *EventService) uniqueSlug(ctx context.Context, base string) (string, error) {
	for attempt := range 20 {
		candidate := base
		if attempt > 0 {
			candidate = fmt.Sprintf("%s-%d", base, attempt+1)
		}
		exists, err := s.events.SlugExists(ctx, candidate)
		if err != nil {
			return "", internal(err)
		}
		if !exists {
			return candidate, nil
		}
	}
	return fmt.Sprintf("%s-%d", base, s.now().Unix()), nil
}

// Update правит событие. Если выросла вместимость, очередь занимает новые
// места в той же транзакции: иначе они достались бы тому, кто нажмёт
// «Записаться» последним.
func (s *EventService) Update(ctx context.Context, actor *Actor, eventID uuid.UUID, in EventInput) (*model.Event, error) {
	event, err := s.guard.RequireLeader(ctx, actor, eventID)
	if err != nil {
		return nil, err
	}
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		locked, err := s.events.FindForUpdate(ctx, eventID)
		if err != nil {
			return notFoundOr(err, apperr.CodeHikeNotFound, "Событие не найдено")
		}
		if err := applyEventInput(locked, in); err != nil {
			return err
		}
		if err := s.events.Update(ctx, locked); err != nil {
			return internal(err)
		}
		event = locked
		return s.sync.FillOpenSpots(ctx, eventID)
	})
	if err != nil {
		return nil, err
	}
	s.log.WithField("event_id", eventID).Info("Event updated")
	return event, nil
}

func (s *EventService) Publish(ctx context.Context, actor *Actor, eventID uuid.UUID) error {
	return s.setStatus(ctx, actor, eventID, model.EventPublished, []string{model.EventDraft}, nil)
}

func (s *EventService) Unpublish(ctx context.Context, actor *Actor, eventID uuid.UUID) error {
	return s.setStatus(ctx, actor, eventID, model.EventDraft, []string{model.EventPublished}, nil)
}

func (s *EventService) Cancel(ctx context.Context, actor *Actor, eventID uuid.UUID, reason string) error {
	return s.setStatus(ctx, actor, eventID, model.EventCancelled, []string{model.EventPublished},
		trimmedOrNil(&reason))
}

func (s *EventService) setStatus(ctx context.Context, actor *Actor, eventID uuid.UUID, status string, from []string, reason *string) error {
	if _, err := s.guard.RequireLeader(ctx, actor, eventID); err != nil {
		return err
	}
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		event, err := s.events.FindForUpdate(ctx, eventID)
		if err != nil {
			return notFoundOr(err, apperr.CodeHikeNotFound, "Событие не найдено")
		}
		allowed := false
		for _, st := range from {
			allowed = allowed || event.Status == st
		}
		if !allowed {
			return apperr.Conflict(apperr.CodeStatusChanged, "Статус события уже изменился, обновите страницу")
		}
		return internal(s.events.UpdateStatus(ctx, eventID, status, reason))
	})
	if err != nil {
		return err
	}
	s.log.WithFields(logrus.Fields{"event_id": eventID, "status": status}).Info("Event status changed")
	return nil
}

// DeleteDraft удаляет только черновик без записей и фотографий: на
// опубликованное могли записаться, и молча стереть чужую запись нельзя.
func (s *EventService) DeleteDraft(ctx context.Context, actor *Actor, eventID uuid.UUID) error {
	if _, err := s.guard.RequireResponsible(ctx, actor, eventID); err != nil {
		return err
	}
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		event, err := s.events.FindForUpdate(ctx, eventID)
		if err != nil {
			return notFoundOr(err, apperr.CodeHikeNotFound, "Событие не найдено")
		}
		if event.Status != model.EventDraft {
			return apperr.Rule(apperr.CodeNotADraft, "Удалить можно только черновик")
		}
		regs, err := s.regs.CountNonLeader(ctx, eventID)
		if err != nil {
			return internal(err)
		}
		if regs > 0 {
			return apperr.Rule(apperr.CodeDraftHasRegs, "На черновик уже записывались")
		}
		photos, err := s.events.CountPhotos(ctx, eventID)
		if err != nil {
			return internal(err)
		}
		if photos > 0 {
			return apperr.Rule(apperr.CodeDraftHasPhotos, "Сначала уберите фотографии")
		}
		return internal(s.events.Delete(ctx, eventID))
	})
	if err != nil {
		return err
	}
	s.log.WithField("event_id", eventID).Info("Draft event deleted")
	return nil
}

func (s *EventService) Leaders(ctx context.Context, actor *Actor, eventID uuid.UUID) (*model.Event, []model.MemberView, error) {
	event, err := s.guard.Load(ctx, eventID)
	if err != nil {
		return nil, nil, err
	}
	ok, err := s.guard.CanView(ctx, actor, event)
	if err != nil {
		return nil, nil, err
	}
	if !ok {
		return nil, nil, errEventNotFound()
	}
	leaders, err := s.events.Leaders(ctx, eventID)
	if err != nil {
		return nil, nil, internal(err)
	}
	// Телефон лидера нужен тому, кто идёт: спросить про расписку, сбор,
	// опоздание. Остальным хватает имён, правило то же, что у места сбора.
	inside, err := s.insider(ctx, actor, event)
	if err != nil {
		return nil, nil, err
	}
	if !inside {
		for i := range leaders {
			leaders[i].Phone = nil
		}
	}
	return event, leaders, nil
}

func (s *EventService) AddLeader(ctx context.Context, actor *Actor, eventID, userID uuid.UUID) error {
	event, err := s.guard.RequireResponsible(ctx, actor, eventID)
	if err != nil {
		return err
	}
	if err := s.requireStaffMember(ctx, event.OrganizationID, userID); err != nil {
		return err
	}
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		locked, err := s.events.FindForUpdate(ctx, eventID)
		if err != nil {
			return internal(err)
		}
		added, err := s.events.AddLeader(ctx, eventID, userID, actor.UserID)
		if err != nil || !added {
			return internal(err)
		}
		return s.sync.SyncLeader(ctx, locked, userID)
	})
	if err != nil {
		return err
	}
	s.log.WithFields(logrus.Fields{"event_id": eventID, "user_id": userID}).Info("Event leader added")
	return nil
}

// RemoveLeader - убрать может ответственный, а уйти сам - любой лидер.
// Ответственного убрать нельзя: событие осталось бы без хозяина.
func (s *EventService) RemoveLeader(ctx context.Context, actor *Actor, eventID, userID uuid.UUID) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	event, err := s.guard.Load(ctx, eventID)
	if err != nil {
		return err
	}
	if userID != actor.UserID {
		if _, err := s.guard.RequireResponsible(ctx, actor, eventID); err != nil {
			return err
		}
	}
	if event.LeaderID == userID {
		return apperr.Rule(apperr.CodeCannotRemoveResp, "Сначала передайте ответственность другому")
	}
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		locked, err := s.events.FindForUpdate(ctx, eventID)
		if err != nil {
			return internal(err)
		}
		removed, err := s.events.RemoveLeader(ctx, eventID, userID)
		if err != nil || !removed {
			return internal(err)
		}
		return s.sync.UnsyncLeader(ctx, locked, userID)
	})
	if err != nil {
		return err
	}
	s.log.WithFields(logrus.Fields{"event_id": eventID, "user_id": userID}).Info("Event leader removed")
	return nil
}

func (s *EventService) Transfer(ctx context.Context, actor *Actor, eventID, userID uuid.UUID) error {
	event, err := s.guard.RequireResponsible(ctx, actor, eventID)
	if err != nil {
		return err
	}
	if event.LeaderID == userID {
		return apperr.Rule(apperr.CodeAlreadyResponsible, "Этот человек и так отвечает за событие")
	}
	if err := s.requireStaffMember(ctx, event.OrganizationID, userID); err != nil {
		return err
	}
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		locked, err := s.events.FindForUpdate(ctx, eventID)
		if err != nil {
			return internal(err)
		}
		added, err := s.events.AddLeader(ctx, eventID, userID, actor.UserID)
		if err != nil {
			return internal(err)
		}
		if added {
			if err := s.sync.SyncLeader(ctx, locked, userID); err != nil {
				return err
			}
		}
		return internal(s.events.UpdateLeader(ctx, eventID, userID))
	})
	if err != nil {
		return err
	}
	s.log.WithFields(logrus.Fields{"event_id": eventID, "user_id": userID}).Info("Event responsibility transferred")
	return nil
}

func (s *EventService) requireStaffMember(ctx context.Context, orgID, userID uuid.UUID) error {
	member, err := s.members.Find(ctx, orgID, userID)
	if err != nil && !isNotFound(err) {
		return internal(err)
	}
	if err != nil || !member.IsStaff() {
		return apperr.Rule(apperr.CodeNotALeader, "У этого человека нет роли лидера в организации")
	}
	return nil
}

// MeetingPoint - место сбора видят только записанные с местом и лидеры:
// адрес и время у подъезда - не для всех, кто открыл ссылку.
func (s *EventService) MeetingPoint(ctx context.Context, actor *Actor, eventID uuid.UUID) (MeetingPoint, error) {
	event, err := s.guard.Load(ctx, eventID)
	if err != nil {
		return MeetingPoint{}, err
	}
	visible, err := s.insider(ctx, actor, event)
	if err != nil || !visible {
		return MeetingPoint{}, err
	}
	return MeetingPoint{Visible: true, Point: event.MeetingPoint, URL: event.MeetingPointURL}, nil
}

func (s *EventService) LeadsFutureEvent(ctx context.Context, actor *Actor) (bool, error) {
	if err := requireActor(actor); err != nil {
		return false, err
	}
	leads, err := s.events.LeadsFutureEvent(ctx, actor.UserID)
	return leads, internal(err)
}

func applyEventInput(e *model.Event, in EventInput) error {
	fields := map[string]string{}
	title := strings.Join(strings.Fields(in.Title), " ")
	if n := utf8.RuneCountInString(title); n < 3 || n > 120 {
		fields["title"] = "Название от 3 до 120 символов"
	}
	eventType := in.Type
	if eventType == "" {
		eventType = "hike"
	}
	if !eventTypes[eventType] {
		fields["type"] = "Тип: hike, tour, training или trip"
	}
	if in.Category < 1 || in.Category > 5 {
		fields["category"] = "Сложность от 1 до 5"
	}
	if in.Capacity < 1 || in.Capacity > 500 {
		fields["capacity"] = "Мест от 1 до 500"
	}
	if in.StartsAt.IsZero() {
		fields["startsAt"] = "Укажите дату и время выхода"
	}
	if in.RegistrationOpensAt != nil && in.RegistrationClosesAt != nil &&
		!in.RegistrationOpensAt.Before(*in.RegistrationClosesAt) {
		fields["registrationClosesAt"] = "Запись должна закрываться позже, чем открывается"
	}
	if in.RegistrationClosesAt != nil && !in.StartsAt.IsZero() && in.RegistrationClosesAt.After(in.StartsAt) {
		fields["registrationClosesAt"] = "Запись должна закрываться до выхода"
	}
	if in.DistanceKm != nil && (*in.DistanceKm <= 0 || *in.DistanceKm > 1000) {
		fields["distanceKm"] = "Расстояние от 0 до 1000 км"
	}
	if in.ElevationGainM != nil && (*in.ElevationGainM < 0 || *in.ElevationGainM > 9000) {
		fields["elevationGainM"] = "Набор от 0 до 9000 м"
	}
	if in.DurationHours != nil && (*in.DurationHours <= 0 || *in.DurationHours > 999) {
		fields["durationHours"] = "Продолжительность больше нуля"
	}
	if in.CostAmount != nil && *in.CostAmount < 0 {
		fields["costAmount"] = "Стоимость не может быть отрицательной"
	}
	// Одна координата без другой - не «заполнено наполовину», а чужая точка.
	if (in.RouteLat == nil) != (in.RouteLon == nil) {
		fields["routePoint"] = "Нужны обе координаты"
	}
	if in.RouteLat != nil && (*in.RouteLat < -90 || *in.RouteLat > 90) {
		fields["routePoint"] = "Широта от -90 до 90"
	}
	if in.RouteLon != nil && (*in.RouteLon < -180 || *in.RouteLon > 180) {
		fields["routePoint"] = "Долгота от -180 до 180"
	}
	if in.RouteLat != nil && in.RouteAltitudeM == nil {
		fields["routeAltitudeM"] = "Укажите высоту точки маршрута"
	}
	if in.RouteAltitudeM != nil && (*in.RouteAltitudeM < 0 || *in.RouteAltitudeM > 9000) {
		fields["routeAltitudeM"] = "Высота от 0 до 9000 м"
	}
	if u := trimmedOrNil(in.MeetingPointURL); u != nil {
		parsed, err := url.Parse(*u)
		if err != nil || (parsed.Scheme != "http" && parsed.Scheme != "https") || parsed.Host == "" {
			fields["meetingPointUrl"] = "Ссылка должна начинаться с http:// или https://"
		}
	}
	if len(fields) > 0 {
		return apperr.Validation(fields)
	}

	e.Title = title
	e.Type = eventType
	e.RouteName = trimmedOrNil(in.RouteName)
	e.Summary = trimmedOrNil(in.Summary)
	e.Description = trimmedOrNil(in.Description)
	e.Category = int16(in.Category)
	e.DistanceKm = in.DistanceKm
	e.ElevationGainM = in.ElevationGainM
	e.DurationHours = in.DurationHours
	e.StartsAt = in.StartsAt.UTC()
	e.MeetingPoint = trimmedOrNil(in.MeetingPoint)
	e.MeetingPointURL = trimmedOrNil(in.MeetingPointURL)
	e.RegistrationOpensAt = in.RegistrationOpensAt
	e.RegistrationClosesAt = in.RegistrationClosesAt
	e.RouteLat, e.RouteLon = in.RouteLat, in.RouteLon
	e.RouteAltitudeM = nil
	if in.RouteLat != nil {
		e.RouteAltitudeM = in.RouteAltitudeM
	}
	e.Capacity = in.Capacity
	e.OpenToNewcomers = in.OpenToNewcomers
	e.CostAmount = in.CostAmount
	e.CostNote = trimmedOrNil(in.CostNote)
	return nil
}

// insider - лидер события или участник с подтверждённым местом.
func (s *EventService) insider(ctx context.Context, actor *Actor, event *model.Event) (bool, error) {
	if actor == nil {
		return false, nil
	}
	leader, err := s.guard.IsLeader(ctx, actor, event)
	if err != nil || leader {
		return leader, err
	}
	reg, err := s.regs.Active(ctx, event.ID, actor.UserID)
	if isNotFound(err) {
		return false, nil
	}
	if err != nil {
		return false, internal(err)
	}
	return reg.Status == model.RegConfirmed, nil
}
