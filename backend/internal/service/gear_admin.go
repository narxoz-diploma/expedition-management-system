package service

import (
	"context"
	"strings"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
)

var gearOwnership = map[string]bool{model.GearOwn: true, model.GearWillGet: true, model.GearNone: true}

type GearService struct {
	gear  GearRepository
	guard *EventGuard
	log   logrus.FieldLogger
}

func NewGearService(gear GearRepository, guard *EventGuard, log logrus.FieldLogger) *GearService {
	return &GearService{gear: gear, guard: guard, log: log}
}

func (s *GearService) Catalog(ctx context.Context, access OrgAccess) ([]model.GearItem, error) {
	items, err := s.gear.Items(ctx, access.Org.ID)
	return items, internal(err)
}

// Owned - отметки снаряжения людей. Своё видит каждый, чужое - только
// лидер события, где эти люди записаны (см. Roster).
func (s *GearService) Owned(ctx context.Context, userIDs []uuid.UUID) ([]model.UserGear, error) {
	rows, err := s.gear.Owned(ctx, userIDs)
	return rows, internal(err)
}

func (s *GearService) Mine(ctx context.Context, actor *Actor) ([]model.UserGear, error) {
	if err := requireActor(actor); err != nil {
		return nil, err
	}
	return s.Owned(ctx, []uuid.UUID{actor.UserID})
}

func (s *GearService) ForEvent(ctx context.Context, actor *Actor, eventID uuid.UUID, userIDs []uuid.UUID) ([]model.UserGear, error) {
	if _, err := s.guard.RequireLeader(ctx, actor, eventID); err != nil {
		return nil, err
	}
	return s.Owned(ctx, userIDs)
}

func (s *GearService) Set(ctx context.Context, actor *Actor, gearID uuid.UUID, ownership string) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	if !gearOwnership[ownership] {
		return apperr.BadRequest(apperr.CodeBadRequest, "Отметка: own, will_get или none")
	}
	if _, err := s.gear.FindItem(ctx, gearID); err != nil {
		return notFoundOr(err, apperr.CodeGearNotFound, "Такой вещи нет в списке")
	}
	if err := s.gear.Set(ctx, &model.UserGear{UserID: actor.UserID, GearID: gearID, Ownership: ownership}); err != nil {
		return internal(err)
	}
	s.log.WithFields(logrus.Fields{"user_id": actor.UserID, "gear_id": gearID}).Info("Gear mark changed")
	return nil
}

// AdminService - раздел админа платформы: пользователи и их роли. Админ
// платформы не правит содержимое организаций, это дело их админов.
type AdminService struct {
	users UserRepository
	log   logrus.FieldLogger
}

func NewAdminService(users UserRepository, log logrus.FieldLogger) *AdminService {
	return &AdminService{users: users, log: log}
}

func requirePlatformAdmin(actor *Actor) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	if !actor.IsPlatformAdmin() {
		return forbidden("Раздел только для админа платформы")
	}
	return nil
}

func (s *AdminService) Users(ctx context.Context, actor *Actor, query string, limit, offset int) ([]model.UserListItem, int64, error) {
	if err := requirePlatformAdmin(actor); err != nil {
		return nil, 0, err
	}
	limit, offset = ClampPage(limit, offset, 20, 100)
	items, total, err := s.users.List(ctx, strings.TrimSpace(query), limit, offset)
	return items, total, internal(err)
}

func (s *AdminService) SetPlatformRole(ctx context.Context, actor *Actor, userID uuid.UUID, role string) error {
	if err := requirePlatformAdmin(actor); err != nil {
		return err
	}
	if role != model.PlatformRoleUser && role != model.PlatformRoleAdmin {
		return apperr.BadRequest(apperr.CodeBadRequest, "Роль: user или admin")
	}
	user, err := s.users.FindByID(ctx, userID)
	if err != nil {
		return notFoundOr(err, apperr.CodeUserNotFound, "Пользователь не найден")
	}
	if user.PlatformRole == model.PlatformRoleAdmin && role != model.PlatformRoleAdmin {
		admins, err := s.users.CountAdmins(ctx)
		if err != nil {
			return internal(err)
		}
		if admins <= 1 {
			return apperr.Rule(apperr.CodeLastAdmin, "Нельзя оставить платформу без админа")
		}
	}
	if err := s.users.UpdatePlatformRole(ctx, userID, role); err != nil {
		return notFoundOr(err, apperr.CodeUserNotFound, "Пользователь не найден")
	}
	s.log.WithFields(logrus.Fields{"user_id": userID, "role": role, "by": actor.UserID}).Info("Platform role changed")
	return nil
}
