package service

import (
	"context"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
)

// StrikeService - отметки за позднюю отмену и неявку. Не хранятся, а
// считаются из записей и явки при каждом чтении: правило поменяли - и все
// отметки сразу посчитаны по новому.
type StrikeService struct {
	regs   RegistrationRepository
	events EventRepository
	guard  *EventGuard
	filler SpotFiller
	tx     TxManager
	log    logrus.FieldLogger
}

// SpotFiller - кто умеет поднимать людей из очереди на свободные места.
// Снятая отметка может открыть человеку место, которое ему не давали.
type SpotFiller interface {
	FillOpenSpots(ctx context.Context, eventID uuid.UUID) error
}

func NewStrikeService(regs RegistrationRepository, events EventRepository, guard *EventGuard, tx TxManager, log logrus.FieldLogger) *StrikeService {
	return &StrikeService{regs: regs, events: events, guard: guard, tx: tx, log: log}
}

// SetFiller замыкает цикл зависимостей: запись спрашивает отметки, а снятие
// отметки двигает очередь записи.
func (s *StrikeService) SetFiller(filler SpotFiller) { s.filler = filler }

func (s *StrikeService) Rows(ctx context.Context, orgID uuid.UUID, userIDs []uuid.UUID) ([]model.StrikeRow, error) {
	rows, err := s.regs.StrikeRows(ctx, orgID, userIDs)
	return rows, internal(err)
}

// Restricted - набрал ли человек порог: такому место не даётся, только очередь.
func (s *StrikeService) Restricted(ctx context.Context, orgID, userID uuid.UUID) (bool, error) {
	rows, err := s.regs.StrikeRows(ctx, orgID, []uuid.UUID{userID})
	if err != nil {
		return false, internal(err)
	}
	return SumStrikes(rows) >= thresholdOf(rows) && len(rows) > 0, nil
}

func (s *StrikeService) Mine(ctx context.Context, access OrgAccess) ([]model.StrikeRow, error) {
	if err := requireActor(access.Actor); err != nil {
		return nil, err
	}
	return s.Rows(ctx, access.Org.ID, []uuid.UUID{access.Actor.UserID})
}

func (s *StrikeService) ForStaff(ctx context.Context, access OrgAccess, userIDs []uuid.UUID) ([]model.StrikeRow, error) {
	if err := access.RequireStaff(); err != nil {
		return nil, err
	}
	return s.Rows(ctx, access.Org.ID, userIDs)
}

func (s *StrikeService) Excuses(ctx context.Context, actor *Actor, eventID uuid.UUID) ([]model.StrikeExcuse, error) {
	if _, err := s.guard.RequireLeader(ctx, actor, eventID); err != nil {
		return nil, err
	}
	rows, err := s.regs.Excuses(ctx, eventID)
	return rows, internal(err)
}

// Excuse снимает или возвращает отметку. Снятие может вернуть человеку
// право на место - поэтому сразу двигаем очереди, где он стоит.
func (s *StrikeService) Excuse(ctx context.Context, actor *Actor, eventID, userID uuid.UUID, kind string, excused bool) error {
	event, err := s.guard.RequireLeader(ctx, actor, eventID)
	if err != nil {
		return err
	}
	if kind != model.StrikeLateCancel && kind != model.StrikeNoShow {
		return apperr.BadRequest(apperr.CodeBadRequest, "Неизвестный вид отметки")
	}
	if !excused {
		return internal(s.regs.RemoveExcuse(ctx, eventID, userID, kind))
	}
	if err := s.regs.AddExcuse(ctx, &model.StrikeExcuse{
		EventID: eventID, UserID: userID, Kind: kind, ExcusedBy: &actor.UserID,
	}); err != nil {
		return internal(err)
	}
	waiting, err := s.regs.FutureWaitlistEvents(ctx, userID, event.OrganizationID)
	if err != nil {
		return internal(err)
	}
	for _, id := range waiting {
		if err := s.filler.FillOpenSpots(ctx, id); err != nil {
			return err
		}
	}
	s.log.WithFields(logrus.Fields{"event_id": eventID, "user_id": userID, "kind": kind}).Info("Strike excused")
	return nil
}

func SumStrikes(rows []model.StrikeRow) int {
	total := 0
	for _, r := range rows {
		total += r.Weight
	}
	return total
}

func thresholdOf(rows []model.StrikeRow) int {
	if len(rows) == 0 {
		return 0
	}
	return rows[0].Threshold
}
