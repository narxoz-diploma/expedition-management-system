package service

import (
	"errors"
	"time"

	"github.com/google/uuid"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/repository"
)

// Actor - кто делает запрос. nil - аноним.
type Actor struct {
	UserID       uuid.UUID
	PlatformRole string
}

func (a *Actor) IsPlatformAdmin() bool {
	return a != nil && a.PlatformRole == model.PlatformRoleAdmin
}

// OrgAccess - организация и членство того, кто спрашивает. Member == nil -
// человек в организации не состоит (или не вошёл).
type OrgAccess struct {
	Org    *model.Organization
	Actor  *Actor
	Member *model.OrganizationMember
}

func (a OrgAccess) IsStaff() bool { return a.Member.IsStaff() }
func (a OrgAccess) IsAdmin() bool { return a.Member.IsAdmin() }

func (a OrgAccess) RequireStaff() error {
	if a.Actor == nil {
		return errNotAuthed()
	}
	if !a.IsStaff() {
		return apperr.Forbidden(apperr.CodeForbidden, "Действие доступно только лидерам организации")
	}
	return nil
}

func (a OrgAccess) RequireAdmin() error {
	if a.Actor == nil {
		return errNotAuthed()
	}
	if !a.IsAdmin() {
		return apperr.Forbidden(apperr.CodeForbidden, "Действие доступно только админу организации")
	}
	return nil
}

func errNotAuthed() error {
	return apperr.Unauthorized(apperr.CodeNotAuthed, "Нужно войти")
}

func requireActor(actor *Actor) error {
	if actor == nil {
		return errNotAuthed()
	}
	return nil
}

func forbidden(message string) error {
	return apperr.Forbidden(apperr.CodeForbidden, message)
}

// notFoundOr превращает «строки нет» в понятную клиенту ошибку, а всё
// остальное - во внутреннюю. Сбой базы не должен выглядеть как «не найдено».
func notFoundOr(err error, code, message string) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, repository.ErrNotFound) {
		return apperr.NotFound(code, message)
	}
	return internal(err)
}

// internal оборачивает неожиданную ошибку, но пропускает уже готовые
// ошибки бизнес-правил как есть.
func internal(err error) error {
	if err == nil {
		return nil
	}
	if _, ok := apperr.As(err); ok {
		return err
	}
	return apperr.Internal(err)
}

func isNotFound(err error) bool { return errors.Is(err, repository.ErrNotFound) }

func isDuplicate(err error) bool { return errors.Is(err, repository.ErrDuplicate) }

type Clock func() time.Time

func systemClock() time.Time { return time.Now().UTC() }

func ptr[T any](v T) *T { return &v }

func ClampPage(limit, offset, def, max int) (int, int) {
	if limit <= 0 {
		limit = def
	}
	if limit > max {
		limit = max
	}
	if offset < 0 {
		offset = 0
	}
	return limit, offset
}
