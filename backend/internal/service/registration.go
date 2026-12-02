package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
)

type Placement struct {
	Status      string
	WaitlistPos *int
}

// StrikeChecker - набрал ли человек порог отметок в организации.
type StrikeChecker interface {
	Restricted(ctx context.Context, orgID, userID uuid.UUID) (bool, error)
}

// RegistrationService - запись, очередь и отмены. Единственный путь в
// registrations: все изменения мест идут через транзакцию с блокировкой
// строки события, иначе одновременные нажатия перебирают места.
type RegistrationService struct {
	events  EventRepository
	regs    RegistrationRepository
	members MemberRepository
	users   UserRepository
	strikes StrikeChecker
	guard   *EventGuard
	tx      TxManager
	log     logrus.FieldLogger
	now     Clock
}

func NewRegistrationService(events EventRepository, regs RegistrationRepository, members MemberRepository,
	users UserRepository, strikes StrikeChecker, guard *EventGuard, tx TxManager, log logrus.FieldLogger) *RegistrationService {
	return &RegistrationService{events: events, regs: regs, members: members, users: users,
		strikes: strikes, guard: guard, tx: tx, log: log, now: systemClock}
}

// Register - запись на событие самим участником. Порядок проверок взят из
// register_for_hike(): сначала событие, потом человек.
func (s *RegistrationService) Register(ctx context.Context, actor *Actor, eventID uuid.UUID) (*Placement, error) {
	if err := requireActor(actor); err != nil {
		return nil, err
	}
	var placement *Placement
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		event, err := s.events.FindForUpdate(ctx, eventID)
		if err != nil {
			return notFoundOr(err, apperr.CodeHikeNotFound, "Событие не найдено")
		}
		now := s.now()
		switch {
		case event.Status != model.EventPublished:
			return apperr.Rule(apperr.CodeHikeNotOpen, "Запись на это событие не открыта")
		case event.RegistrationOpensAt != nil && now.Before(*event.RegistrationOpensAt):
			return apperr.Rule(apperr.CodeRegistrationNotOpen, "Запись ещё не открылась")
		case event.RegistrationClosesAt != nil && now.After(*event.RegistrationClosesAt):
			return apperr.Rule(apperr.CodeRegistrationClosed, "Запись уже закрыта")
		}

		member, err := s.members.Find(ctx, event.OrganizationID, actor.UserID)
		if err != nil && !isNotFound(err) {
			return internal(err)
		}
		status := model.StatusGuest
		if member != nil && err == nil {
			if member.BannedAt != nil {
				return apperr.Rule(apperr.CodeBanned, "Запись на события для вас закрыта")
			}
			status = member.Status
		}

		complete, err := s.users.IsComplete(ctx, actor.UserID)
		if err != nil {
			return internal(err)
		}
		if !complete {
			return apperr.Rule(apperr.CodeProfileIncomplete, "Сначала заполните профиль")
		}
		if (status == model.StatusGuest || status == model.StatusPending) && !event.OpenToNewcomers {
			return apperr.Rule(apperr.CodeMembersOnly, "Событие только для участников организации")
		}
		if status == model.StatusAlumni {
			return apperr.Rule(apperr.CodeAlumniManual, "Выпускника записывает лидер вручную")
		}
		// Гость появляется в организации с первой записью - так его видит
		// лидер в справочнике и заявках.
		if _, err := s.members.Ensure(ctx, event.OrganizationID, actor.UserID); err != nil {
			return internal(err)
		}

		placement, err = s.place(ctx, event, actor.UserID, false)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.log.WithFields(logrus.Fields{"event_id": eventID, "user_id": actor.UserID, "status": placement.Status}).
		Info("Registered for event")
	return placement, nil
}

// place - место или очередь. Вызывается только под блокировкой события.
// manual - записал лидер: проверку отметок он берёт на себя.
func (s *RegistrationService) place(ctx context.Context, event *model.Event, userID uuid.UUID, manual bool) (*Placement, error) {
	confirmed, err := s.regs.CountConfirmed(ctx, event.ID)
	if err != nil {
		return nil, internal(err)
	}
	restricted := false
	if !manual {
		if restricted, err = s.strikes.Restricted(ctx, event.OrganizationID, userID); err != nil {
			return nil, err
		}
	}

	reg := &model.Registration{EventID: event.ID, UserID: userID, ManualOverride: manual}
	if confirmed < event.Capacity && !restricted {
		reg.Status = model.RegConfirmed
	} else {
		pos, err := s.regs.NextWaitlistPos(ctx, event.ID)
		if err != nil {
			return nil, internal(err)
		}
		reg.Status, reg.WaitlistPos = model.RegWaitlist, &pos
	}
	if err := s.regs.Create(ctx, reg); err != nil {
		if isDuplicate(err) {
			return nil, apperr.Conflict(apperr.CodeAlreadyRegistered, "Вы уже записаны на это событие")
		}
		return nil, internal(err)
	}
	return &Placement{Status: reg.Status, WaitlistPos: reg.WaitlistPos}, nil
}

// Cancel - отмена записи. Свою отменяет сам человек, чужую - лидер события.
// Поздней считается отмена после рубежа, если место было получено до него:
// поднятый из очереди в последний момент за отказ не наказывается.
func (s *RegistrationService) Cancel(ctx context.Context, actor *Actor, eventID uuid.UUID, target *uuid.UUID) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	userID := actor.UserID
	if target != nil {
		userID = *target
	}
	byLeader := userID != actor.UserID
	if byLeader {
		if _, err := s.guard.RequireLeader(ctx, actor, eventID); err != nil {
			return err
		}
	}

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		event, err := s.events.FindForUpdate(ctx, eventID)
		if err != nil {
			return notFoundOr(err, apperr.CodeHikeNotFound, "Событие не найдено")
		}
		reg, err := s.regs.Active(ctx, eventID, userID)
		if err != nil {
			return notFoundOr(err, apperr.CodeNotRegistered, "Записи на это событие нет")
		}
		if reg.AsLeader {
			return apperr.Rule(apperr.CodeLeaderRegistration, "Лидер снимается через состав лидеров")
		}

		now := s.now()
		cutoff := event.CancellationCutoff()
		spotSince := reg.CreatedAt
		if reg.PromotedAt != nil {
			spotSince = *reg.PromotedAt
		}
		reg.WasLateCancel = !byLeader && reg.Status == model.RegConfirmed &&
			now.After(cutoff) && !spotSince.After(cutoff)
		reg.CancelledByLeader = byLeader
		if err := s.cancelRegistration(ctx, reg); err != nil {
			return err
		}
		if _, err := s.promote(ctx, event); err != nil {
			return err
		}
		return internal(s.regs.Resequence(ctx, eventID))
	})
	if err != nil {
		return err
	}
	s.log.WithFields(logrus.Fields{"event_id": eventID, "user_id": userID, "by_leader": byLeader}).
		Info("Registration cancelled")
	return nil
}

func (s *RegistrationService) cancelRegistration(ctx context.Context, reg *model.Registration) error {
	reg.Status = model.RegCancelled
	reg.CancelledAt = ptr(s.now())
	reg.WaitlistPos = nil
	return internal(s.regs.Save(ctx, reg))
}

// promote поднимает из очереди одного человека, если есть свободное место.
// Проверка рубежа живёт здесь, а не у вызывающих: после закрытия записи
// очередь стоит, и лидер берёт из неё руками, - какой бы путь ни освободил
// место.
func (s *RegistrationService) promote(ctx context.Context, event *model.Event) (*uuid.UUID, error) {
	if s.now().After(event.CancellationCutoff()) {
		return nil, nil
	}
	taken, err := s.regs.CountConfirmed(ctx, event.ID)
	if err != nil {
		return nil, internal(err)
	}
	if taken >= event.Capacity {
		return nil, nil
	}
	queue, err := s.regs.Waitlist(ctx, event.ID)
	if err != nil {
		return nil, internal(err)
	}
	for i := range queue {
		reg := &queue[i]
		if !reg.ManualOverride {
			restricted, err := s.strikes.Restricted(ctx, event.OrganizationID, reg.UserID)
			if err != nil {
				return nil, err
			}
			if restricted {
				continue
			}
		}
		reg.Status = model.RegConfirmed
		reg.WaitlistPos = nil
		reg.PromotedAt = ptr(s.now())
		if err := s.regs.Save(ctx, reg); err != nil {
			return nil, internal(err)
		}
		if err := s.regs.Resequence(ctx, event.ID); err != nil {
			return nil, internal(err)
		}
		s.log.WithFields(logrus.Fields{"event_id": event.ID, "user_id": reg.UserID}).Info("Promoted from waitlist")
		return &reg.UserID, nil
	}
	return nil, nil
}

// FillOpenSpots поднимает из очереди всех, на кого хватает мест. Правило про
// состояние, а не про событие: «свободных мест не больше нуля, пока есть
// очередь», - поэтому зовётся из всех мест, где меняется вместимость или
// право на место.
func (s *RegistrationService) FillOpenSpots(ctx context.Context, eventID uuid.UUID) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		event, err := s.events.FindForUpdate(ctx, eventID)
		if err != nil {
			return notFoundOr(err, apperr.CodeHikeNotFound, "Событие не найдено")
		}
		return s.fill(ctx, event)
	})
}

func (s *RegistrationService) fill(ctx context.Context, event *model.Event) error {
	for range event.Capacity + 1 {
		promoted, err := s.promote(ctx, event)
		if err != nil {
			return err
		}
		if promoted == nil {
			return nil
		}
	}
	return nil
}

// AddParticipant - лидер записывает человека сам, минуя проверки профиля и
// отметок. Бан всё равно действует.
func (s *RegistrationService) AddParticipant(ctx context.Context, actor *Actor, eventID, userID uuid.UUID) (*Placement, error) {
	if _, err := s.guard.RequireLeader(ctx, actor, eventID); err != nil {
		return nil, err
	}
	var placement *Placement
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		event, err := s.events.FindForUpdate(ctx, eventID)
		if err != nil {
			return notFoundOr(err, apperr.CodeHikeNotFound, "Событие не найдено")
		}
		if event.Status == model.EventCancelled {
			return apperr.Rule(apperr.CodeHikeCancelled, "Событие отменено")
		}
		if _, err := s.users.FindByID(ctx, userID); err != nil {
			return notFoundOr(err, apperr.CodeUserNotFound, "Пользователь не найден")
		}
		member, err := s.members.Ensure(ctx, event.OrganizationID, userID)
		if err != nil {
			return internal(err)
		}
		if member.BannedAt != nil {
			return apperr.Rule(apperr.CodeBanned, "Человек заблокирован в организации")
		}
		placement, err = s.place(ctx, event, userID, true)
		return err
	})
	if err != nil {
		return nil, err
	}
	s.log.WithFields(logrus.Fields{"event_id": eventID, "user_id": userID, "by": actor.UserID}).
		Info("Participant added by leader")
	return placement, nil
}

// TakeFromWaitlist - лидер берёт человека из очереди вне порядка, например
// после закрытия записи, когда очередь сама не двигается.
func (s *RegistrationService) TakeFromWaitlist(ctx context.Context, actor *Actor, eventID, userID uuid.UUID) error {
	if _, err := s.guard.RequireLeader(ctx, actor, eventID); err != nil {
		return err
	}
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		event, err := s.events.FindForUpdate(ctx, eventID)
		if err != nil {
			return notFoundOr(err, apperr.CodeHikeNotFound, "Событие не найдено")
		}
		if event.Status == model.EventCancelled {
			return apperr.Rule(apperr.CodeHikeCancelled, "Событие отменено")
		}
		taken, err := s.regs.CountConfirmed(ctx, eventID)
		if err != nil {
			return internal(err)
		}
		if taken >= event.Capacity {
			return apperr.Rule(apperr.CodeNoFreeSpot, "Свободных мест нет")
		}
		reg, err := s.regs.Active(ctx, eventID, userID)
		if err != nil && !isNotFound(err) {
			return internal(err)
		}
		if err != nil || reg.Status != model.RegWaitlist {
			return apperr.Rule(apperr.CodeNotInWaitlist, "Этого человека уже нет в очереди")
		}
		reg.Status = model.RegConfirmed
		reg.WaitlistPos = nil
		reg.PromotedAt = ptr(s.now())
		if err := s.regs.Save(ctx, reg); err != nil {
			return internal(err)
		}
		return internal(s.regs.Resequence(ctx, eventID))
	})
	if err != nil {
		return err
	}
	s.log.WithFields(logrus.Fields{"event_id": eventID, "user_id": userID}).Info("Taken from waitlist")
	return nil
}

// SyncLeader - лидер идёт на событие, но места участника не занимает.
// Если он был записан участником, его место освобождается для очереди.
func (s *RegistrationService) SyncLeader(ctx context.Context, event *model.Event, userID uuid.UUID) error {
	reg, err := s.regs.Active(ctx, event.ID, userID)
	switch {
	case err == nil:
		reg.AsLeader = true
		reg.Status = model.RegConfirmed
		reg.WaitlistPos = nil
		if err := s.regs.Save(ctx, reg); err != nil {
			return internal(err)
		}
	case isNotFound(err):
		if err := s.regs.Create(ctx, &model.Registration{
			EventID: event.ID, UserID: userID, Status: model.RegConfirmed, AsLeader: true,
		}); err != nil {
			return internal(err)
		}
	default:
		return internal(err)
	}
	if _, err := s.promote(ctx, event); err != nil {
		return err
	}
	return internal(s.regs.Resequence(ctx, event.ID))
}

func (s *RegistrationService) UnsyncLeader(ctx context.Context, event *model.Event, userID uuid.UUID) error {
	reg, err := s.regs.Active(ctx, event.ID, userID)
	if isNotFound(err) {
		return nil
	}
	if err != nil {
		return internal(err)
	}
	if !reg.AsLeader {
		return nil
	}
	return s.cancelRegistration(ctx, reg)
}

// ReleaseFuture снимает человека со всех будущих событий (в одной
// организации или везде) и двигает очереди. Нужен бану и удалению аккаунта.
func (s *RegistrationService) ReleaseFuture(ctx context.Context, userID uuid.UUID, orgID *uuid.UUID, includeLeader bool) (int, error) {
	regs, err := s.regs.FutureActive(ctx, userID, orgID)
	if err != nil {
		return 0, internal(err)
	}
	released := 0
	for _, r := range regs {
		if r.AsLeader && !includeLeader {
			continue
		}
		err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
			event, err := s.events.FindForUpdate(ctx, r.EventID)
			if err != nil {
				return internal(err)
			}
			if r.AsLeader {
				if _, err := s.events.RemoveLeader(ctx, r.EventID, userID); err != nil {
					return internal(err)
				}
			}
			reg := r
			if err := s.cancelRegistration(ctx, &reg); err != nil {
				return err
			}
			if _, err := s.promote(ctx, event); err != nil {
				return err
			}
			return internal(s.regs.Resequence(ctx, r.EventID))
		})
		if err != nil {
			return released, err
		}
		released++
	}
	return released, nil
}

func (s *RegistrationService) SetChatStatus(ctx context.Context, actor *Actor, eventID, userID uuid.UUID, status *string) error {
	if _, err := s.guard.RequireLeader(ctx, actor, eventID); err != nil {
		return err
	}
	if status != nil && *status != model.ChatAdded && *status != model.ChatInvited {
		return apperr.BadRequest(apperr.CodeBadChatStatus, "Неизвестный статус чата")
	}
	if err := s.regs.SetChatStatus(ctx, eventID, userID, status); err != nil {
		return notFoundOr(err, apperr.CodeNotRegistered, "Человек не записан на событие")
	}
	return nil
}

func (s *RegistrationService) Mine(ctx context.Context, actor *Actor, eventID uuid.UUID) (*model.Registration, error) {
	if actor == nil {
		return nil, nil
	}
	reg, err := s.regs.Active(ctx, eventID, actor.UserID)
	if isNotFound(err) {
		return nil, nil
	}
	return reg, internal(err)
}

type RosterData struct {
	Rows     []model.RosterRow
	Contacts []model.EmergencyContact
	Event    *model.Event
}

// Roster - состав для лидера: телефоны и контакты на случай ЧП видит только
// лидер этого события.
func (s *RegistrationService) Roster(ctx context.Context, actor *Actor, eventID uuid.UUID) (*RosterData, error) {
	event, err := s.guard.RequireLeader(ctx, actor, eventID)
	if err != nil {
		return nil, err
	}
	rows, err := s.regs.Roster(ctx, eventID)
	if err != nil {
		return nil, internal(err)
	}
	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.UserID
	}
	contacts, err := s.users.ContactsOf(ctx, ids)
	if err != nil {
		return nil, internal(err)
	}
	return &RosterData{Rows: rows, Contacts: contacts, Event: event}, nil
}

func (s *RegistrationService) ChatRoster(ctx context.Context, actor *Actor, eventID uuid.UUID) ([]model.RosterRow, error) {
	if _, err := s.guard.RequireLeader(ctx, actor, eventID); err != nil {
		return nil, err
	}
	rows, err := s.regs.ChatRoster(ctx, eventID)
	return rows, internal(err)
}
