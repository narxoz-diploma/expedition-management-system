package service

import (
	"context"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
)

// Отмечать явку можно с начала сбора: за два часа до выхода. Раньше отметка
// - это ошибка пальцем, а не явка.
const attendanceOpensBefore = 2 * time.Hour

var attendanceResults = map[string]bool{
	model.AttendanceArrived: true, model.AttendanceCompleted: true,
	model.AttendanceTurnedBack: true, model.AttendanceNoShow: true,
}

type AttendanceService struct {
	events  EventRepository
	regs    RegistrationRepository
	members MemberRepository
	guard   *EventGuard
	tx      TxManager
	log     logrus.FieldLogger
	now     Clock
}

func NewAttendanceService(events EventRepository, regs RegistrationRepository, members MemberRepository,
	guard *EventGuard, tx TxManager, log logrus.FieldLogger) *AttendanceService {
	return &AttendanceService{events: events, regs: regs, members: members, guard: guard, tx: tx, log: log, now: systemClock}
}

func (s *AttendanceService) Roster(ctx context.Context, actor *Actor, eventID uuid.UUID) ([]model.AttendanceRow, error) {
	if _, err := s.guard.RequireLeader(ctx, actor, eventID); err != nil {
		return nil, err
	}
	rows, err := s.regs.AttendanceRoster(ctx, eventID)
	return rows, internal(err)
}

// Mark ставит отметку явки. Две фазы: на сборе «пришёл», после маршрута -
// итог. Первый засчитанный поход делает гостя участником организации, а
// снятие этой отметки - возвращает обратно.
func (s *AttendanceService) Mark(ctx context.Context, actor *Actor, eventID, userID uuid.UUID, result string) error {
	if !attendanceResults[result] {
		return apperr.BadRequest(apperr.CodeBadRequest, "Неизвестная отметка явки")
	}
	event, err := s.guard.RequireLeader(ctx, actor, eventID)
	if err != nil {
		return err
	}
	if s.now().Before(event.StartsAt.Add(-attendanceOpensBefore)) {
		return apperr.Rule(apperr.CodeHikeNotStarted, "Отмечать явку можно с начала сбора")
	}
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		return s.mark(ctx, actor, event, userID, result)
	})
	if err != nil {
		return err
	}
	s.log.WithFields(logrus.Fields{"event_id": eventID, "user_id": userID, "result": result}).Info("Attendance marked")
	return nil
}

func (s *AttendanceService) mark(ctx context.Context, actor *Actor, event *model.Event, userID uuid.UUID, result string) error {
	var previous string
	prev, err := s.regs.Attendance(ctx, event.ID, userID)
	switch {
	case err == nil:
		previous = prev.Result
	case !isNotFound(err):
		return internal(err)
	}

	if err := s.regs.UpsertAttendance(ctx, &model.Attendance{
		EventID: event.ID, UserID: userID, Result: result, MarkedBy: &actor.UserID,
	}); err != nil {
		return internal(err)
	}

	if result != previous {
		switch {
		case result == model.AttendanceCompleted:
			if err := s.grantFirstHike(ctx, actor, event.OrganizationID, userID); err != nil {
				return err
			}
		case previous == model.AttendanceCompleted:
			if err := s.members.RevokeFirstHike(ctx, event.OrganizationID, userID); err != nil {
				return internal(err)
			}
		}
	}
	if result == model.AttendanceCompleted || result == model.AttendanceTurnedBack {
		return internal(s.events.CompleteIfStarted(ctx, event.ID))
	}
	return nil
}

func (s *AttendanceService) grantFirstHike(ctx context.Context, actor *Actor, orgID, userID uuid.UUID) error {
	member, err := s.members.Ensure(ctx, orgID, userID)
	if err != nil {
		return internal(err)
	}
	if member.Status != model.StatusGuest && member.Status != model.StatusPending {
		return nil
	}
	now := s.now()
	member.Status = model.StatusMember
	if member.JoinedAt == nil {
		member.JoinedAt = &now
	}
	if member.VerificationMethod == nil {
		member.VerificationMethod = ptr(model.VerifyFirstHike)
	}
	if member.VerifiedBy == nil {
		member.VerifiedBy = &actor.UserID
	}
	return internal(s.members.Save(ctx, member))
}

func (s *AttendanceService) Clear(ctx context.Context, actor *Actor, eventID, userID uuid.UUID) error {
	event, err := s.guard.RequireLeader(ctx, actor, eventID)
	if err != nil {
		return err
	}
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		prev, err := s.regs.Attendance(ctx, eventID, userID)
		if isNotFound(err) {
			return nil
		}
		if err != nil {
			return internal(err)
		}
		if err := s.regs.DeleteAttendance(ctx, eventID, userID); err != nil {
			return internal(err)
		}
		if prev.Result == model.AttendanceCompleted {
			return internal(s.members.RevokeFirstHike(ctx, event.OrganizationID, userID))
		}
		return nil
	})
	if err != nil {
		return err
	}
	s.log.WithFields(logrus.Fields{"event_id": eventID, "user_id": userID}).Info("Attendance cleared")
	return nil
}

// MarkAllCompleted - все, кто пришёл на сбор, дошли. Одна кнопка вместо
// двадцати нажатий в конце маршрута.
func (s *AttendanceService) MarkAllCompleted(ctx context.Context, actor *Actor, eventID uuid.UUID) (int, error) {
	event, err := s.guard.RequireLeader(ctx, actor, eventID)
	if err != nil {
		return 0, err
	}
	if s.now().Before(event.StartsAt.Add(-attendanceOpensBefore)) {
		return 0, apperr.Rule(apperr.CodeHikeNotStarted, "Отмечать явку можно с начала сбора")
	}
	count := 0
	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		arrived, err := s.regs.ArrivedUsers(ctx, eventID)
		if err != nil {
			return internal(err)
		}
		for _, userID := range arrived {
			if err := s.mark(ctx, actor, event, userID, model.AttendanceCompleted); err != nil {
				return err
			}
			count++
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	s.log.WithFields(logrus.Fields{"event_id": eventID, "count": count}).Info("Marked all arrived as completed")
	return count, nil
}
