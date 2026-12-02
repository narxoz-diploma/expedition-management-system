package service

import (
	"context"

	"github.com/google/uuid"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
)

// EventGuard - кто что может с событием. Одно место на все сервисы: правило,
// которое помнят в пяти местах, однажды забывают в шестом.
//
// Ответственный - автор события или тот, кому его передали. Лидер события -
// ответственный, любой из идущих лидеров и админ организации. Идущие лидеры
// правят карточку наравне с автором: за день до выхода меняется время сбора,
// автор недоступен, и страдать из-за этого группе незачем.
type EventGuard struct {
	events  EventRepository
	members MemberRepository
}

func NewEventGuard(events EventRepository, members MemberRepository) *EventGuard {
	return &EventGuard{events: events, members: members}
}

func errEventNotFound() error {
	return apperr.NotFound(apperr.CodeHikeNotFound, "Событие не найдено")
}

func (g *EventGuard) Load(ctx context.Context, eventID uuid.UUID) (*model.Event, error) {
	event, err := g.events.FindByID(ctx, eventID)
	if err != nil {
		return nil, notFoundOr(err, apperr.CodeHikeNotFound, "Событие не найдено")
	}
	return event, nil
}

func (g *EventGuard) Member(ctx context.Context, orgID uuid.UUID, actor *Actor) (*model.OrganizationMember, error) {
	if actor == nil {
		return nil, nil
	}
	member, err := g.members.Find(ctx, orgID, actor.UserID)
	if isNotFound(err) {
		return nil, nil
	}
	return member, internal(err)
}

func (g *EventGuard) IsResponsible(ctx context.Context, actor *Actor, event *model.Event) (bool, error) {
	if actor == nil {
		return false, nil
	}
	if event.LeaderID == actor.UserID {
		return true, nil
	}
	member, err := g.Member(ctx, event.OrganizationID, actor)
	return member.IsAdmin(), err
}

func (g *EventGuard) IsLeader(ctx context.Context, actor *Actor, event *model.Event) (bool, error) {
	if actor == nil {
		return false, nil
	}
	responsible, err := g.IsResponsible(ctx, actor, event)
	if err != nil || responsible {
		return responsible, err
	}
	going, err := g.events.IsLeader(ctx, event.ID, actor.UserID)
	return going, internal(err)
}

// CanView - черновик видят только лидеры организации, остальное - все.
func (g *EventGuard) CanView(ctx context.Context, actor *Actor, event *model.Event) (bool, error) {
	if event.Status != model.EventDraft {
		return true, nil
	}
	member, err := g.Member(ctx, event.OrganizationID, actor)
	return member.IsStaff(), err
}

func (g *EventGuard) RequireLeader(ctx context.Context, actor *Actor, eventID uuid.UUID) (*model.Event, error) {
	if err := requireActor(actor); err != nil {
		return nil, err
	}
	event, err := g.Load(ctx, eventID)
	if err != nil {
		return nil, err
	}
	ok, err := g.IsLeader(ctx, actor, event)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, forbidden("Это может только лидер события")
	}
	return event, nil
}

func (g *EventGuard) RequireResponsible(ctx context.Context, actor *Actor, eventID uuid.UUID) (*model.Event, error) {
	if err := requireActor(actor); err != nil {
		return nil, err
	}
	event, err := g.Load(ctx, eventID)
	if err != nil {
		return nil, err
	}
	ok, err := g.IsResponsible(ctx, actor, event)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, forbidden("Это может только тот, кто отвечает за событие")
	}
	return event, nil
}
