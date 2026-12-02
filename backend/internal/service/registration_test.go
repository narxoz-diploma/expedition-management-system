package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/repository"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/service/mocks"
)

type regFixture struct {
	events  *mocks.EventRepository
	regs    *mocks.RegistrationRepository
	members *mocks.MemberRepository
	users   *mocks.UserRepository
	strikes *mocks.StrikeChecker
	svc     *RegistrationService
	now     time.Time
	org     uuid.UUID
	user    uuid.UUID
}

func newRegFixture(t *testing.T) regFixture {
	f := regFixture{
		events:  mocks.NewEventRepository(t),
		regs:    mocks.NewRegistrationRepository(t),
		members: mocks.NewMemberRepository(t),
		users:   mocks.NewUserRepository(t),
		strikes: mocks.NewStrikeChecker(t),
		now:     time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
		org:     uuid.New(),
		user:    uuid.New(),
	}
	guard := NewEventGuard(f.events, f.members)
	f.svc = NewRegistrationService(f.events, f.regs, f.members, f.users, f.strikes, guard, fakeTx{}, silentLog())
	f.svc.now = fixedClock(f.now)
	return f
}

// openEvent - опубликованное событие через неделю, запись идёт.
func (f regFixture) openEvent(capacity int, newcomers bool) *model.Event {
	closes := f.now.Add(6 * 24 * time.Hour)
	return &model.Event{
		ID: uuid.New(), OrganizationID: f.org, Status: model.EventPublished,
		StartsAt: f.now.Add(7 * 24 * time.Hour), RegistrationClosesAt: &closes,
		Capacity: capacity, OpenToNewcomers: newcomers, LeaderID: uuid.New(),
	}
}

func (f regFixture) member(status string) *model.OrganizationMember {
	return &model.OrganizationMember{OrganizationID: f.org, UserID: f.user, Role: model.RoleParticipant, Status: status}
}

func (f regFixture) actor() *Actor { return &Actor{UserID: f.user} }

// readyToPlace - всё, что Register спрашивает до размещения: событие,
// членство, готовность профиля и заведение строки гостя.
func (f regFixture) readyToPlace(event *model.Event, member *model.OrganizationMember) {
	f.events.EXPECT().FindForUpdate(mock.Anything, event.ID).Return(event, nil)
	f.members.EXPECT().Find(mock.Anything, f.org, f.user).Return(member, nil)
	f.users.EXPECT().IsComplete(mock.Anything, f.user).Return(true, nil)
	f.members.EXPECT().Ensure(mock.Anything, f.org, f.user).Return(member, nil)
}

func TestRegisterNeedsPublishedEvent(t *testing.T) {
	f := newRegFixture(t)
	event := f.openEvent(10, true)
	event.Status = model.EventDraft
	f.events.EXPECT().FindForUpdate(mock.Anything, event.ID).Return(event, nil)

	_, err := f.svc.Register(context.Background(), f.actor(), event.ID)

	requireCode(t, err, apperr.CodeHikeNotOpen)
}

func TestRegisterAfterCloseIsRejected(t *testing.T) {
	f := newRegFixture(t)
	event := f.openEvent(10, true)
	closed := f.now.Add(-time.Minute)
	event.RegistrationClosesAt = &closed
	f.events.EXPECT().FindForUpdate(mock.Anything, event.ID).Return(event, nil)

	_, err := f.svc.Register(context.Background(), f.actor(), event.ID)

	requireCode(t, err, apperr.CodeRegistrationClosed)
}

func TestRegisterBannedMember(t *testing.T) {
	f := newRegFixture(t)
	event := f.openEvent(10, true)
	banned := f.member(model.StatusMember)
	banned.BannedAt = &f.now
	f.events.EXPECT().FindForUpdate(mock.Anything, event.ID).Return(event, nil)
	f.members.EXPECT().Find(mock.Anything, f.org, f.user).Return(banned, nil)

	_, err := f.svc.Register(context.Background(), f.actor(), event.ID)

	requireCode(t, err, apperr.CodeBanned)
}

func TestRegisterWithIncompleteProfile(t *testing.T) {
	f := newRegFixture(t)
	event := f.openEvent(10, true)
	f.events.EXPECT().FindForUpdate(mock.Anything, event.ID).Return(event, nil)
	f.members.EXPECT().Find(mock.Anything, f.org, f.user).Return(nil, repository.ErrNotFound)
	f.users.EXPECT().IsComplete(mock.Anything, f.user).Return(false, nil)

	_, err := f.svc.Register(context.Background(), f.actor(), event.ID)

	requireCode(t, err, apperr.CodeProfileIncomplete)
}

func TestGuestCannotJoinMembersOnlyEvent(t *testing.T) {
	f := newRegFixture(t)
	event := f.openEvent(10, false)
	f.events.EXPECT().FindForUpdate(mock.Anything, event.ID).Return(event, nil)
	f.members.EXPECT().Find(mock.Anything, f.org, f.user).Return(nil, repository.ErrNotFound)
	f.users.EXPECT().IsComplete(mock.Anything, f.user).Return(true, nil)

	_, err := f.svc.Register(context.Background(), f.actor(), event.ID)

	requireCode(t, err, apperr.CodeMembersOnly)
}

func TestRegisterTakesFreeSpot(t *testing.T) {
	f := newRegFixture(t)
	event := f.openEvent(10, false)
	f.readyToPlace(event, f.member(model.StatusMember))
	f.regs.EXPECT().CountConfirmed(mock.Anything, event.ID).Return(9, nil)
	f.strikes.EXPECT().Restricted(mock.Anything, f.org, f.user).Return(false, nil)
	f.regs.EXPECT().Create(mock.Anything, mock.MatchedBy(func(r *model.Registration) bool {
		return r.Status == model.RegConfirmed && r.WaitlistPos == nil && !r.ManualOverride
	})).Return(nil)

	placement, err := f.svc.Register(context.Background(), f.actor(), event.ID)

	require.NoError(t, err)
	assert.Equal(t, model.RegConfirmed, placement.Status)
}

func TestRegisterGoesToWaitlistWhenFull(t *testing.T) {
	f := newRegFixture(t)
	event := f.openEvent(10, false)
	f.readyToPlace(event, f.member(model.StatusMember))
	f.regs.EXPECT().CountConfirmed(mock.Anything, event.ID).Return(10, nil)
	f.strikes.EXPECT().Restricted(mock.Anything, f.org, f.user).Return(false, nil)
	f.regs.EXPECT().NextWaitlistPos(mock.Anything, event.ID).Return(4, nil)
	f.regs.EXPECT().Create(mock.Anything, mock.MatchedBy(func(r *model.Registration) bool {
		return r.Status == model.RegWaitlist && r.WaitlistPos != nil && *r.WaitlistPos == 4
	})).Return(nil)

	placement, err := f.svc.Register(context.Background(), f.actor(), event.ID)

	require.NoError(t, err)
	assert.Equal(t, model.RegWaitlist, placement.Status)
	assert.Equal(t, 4, *placement.WaitlistPos)
}

func TestRestrictedByStrikesGetsOnlyWaitlist(t *testing.T) {
	f := newRegFixture(t)
	event := f.openEvent(10, false)
	f.readyToPlace(event, f.member(model.StatusMember))
	f.regs.EXPECT().CountConfirmed(mock.Anything, event.ID).Return(0, nil)
	f.strikes.EXPECT().Restricted(mock.Anything, f.org, f.user).Return(true, nil)
	f.regs.EXPECT().NextWaitlistPos(mock.Anything, event.ID).Return(1, nil)
	f.regs.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)

	placement, err := f.svc.Register(context.Background(), f.actor(), event.ID)

	require.NoError(t, err)
	assert.Equal(t, model.RegWaitlist, placement.Status, "свободные места не спасают от порога отметок")
}

func TestRegisterTwiceIsConflict(t *testing.T) {
	f := newRegFixture(t)
	event := f.openEvent(10, false)
	f.readyToPlace(event, f.member(model.StatusMember))
	f.regs.EXPECT().CountConfirmed(mock.Anything, event.ID).Return(1, nil)
	f.strikes.EXPECT().Restricted(mock.Anything, f.org, f.user).Return(false, nil)
	f.regs.EXPECT().Create(mock.Anything, mock.Anything).Return(repository.ErrDuplicate)

	_, err := f.svc.Register(context.Background(), f.actor(), event.ID)

	requireCode(t, err, apperr.CodeAlreadyRegistered)
}

// cancelFlow - отмена своей записи; возвращает сохранённую запись, чтобы
// проверить флаги поздней отмены.
func (f regFixture) cancelFlow(t *testing.T, event *model.Event, reg *model.Registration) *model.Registration {
	t.Helper()
	var saved *model.Registration
	f.events.EXPECT().FindForUpdate(mock.Anything, event.ID).Return(event, nil)
	f.regs.EXPECT().Active(mock.Anything, event.ID, f.user).Return(reg, nil)
	f.regs.EXPECT().Save(mock.Anything, mock.Anything).Run(func(_ context.Context, r *model.Registration) {
		copy := *r
		saved = &copy
	}).Return(nil).Once()
	// После рубежа очередь стоит - promote ничего не спрашивает. До рубежа
	// он смотрит места: здесь все заняты, поднимать некого.
	if !f.now.After(event.CancellationCutoff()) {
		f.regs.EXPECT().CountConfirmed(mock.Anything, event.ID).Return(event.Capacity, nil)
	}
	f.regs.EXPECT().Resequence(mock.Anything, event.ID).Return(nil)

	require.NoError(t, f.svc.Cancel(context.Background(), f.actor(), event.ID, nil))
	return saved
}

func TestCancelBeforeCutoffIsNotLate(t *testing.T) {
	f := newRegFixture(t)
	event := f.openEvent(10, true)
	reg := &model.Registration{ID: uuid.New(), EventID: event.ID, UserID: f.user, Status: model.RegConfirmed,
		CreatedAt: f.now.Add(-48 * time.Hour)}

	saved := f.cancelFlow(t, event, reg)

	assert.Equal(t, model.RegCancelled, saved.Status)
	assert.False(t, saved.WasLateCancel)
}

func TestCancelAfterCutoffIsLate(t *testing.T) {
	f := newRegFixture(t)
	event := f.openEvent(10, true)
	closed := f.now.Add(-time.Hour)
	event.RegistrationClosesAt = &closed
	reg := &model.Registration{ID: uuid.New(), EventID: event.ID, UserID: f.user, Status: model.RegConfirmed,
		CreatedAt: f.now.Add(-48 * time.Hour)}

	saved := f.cancelFlow(t, event, reg)

	assert.True(t, saved.WasLateCancel)
}

func TestCancelAfterCutoffIsNotLateIfPromotedAfterIt(t *testing.T) {
	f := newRegFixture(t)
	event := f.openEvent(10, true)
	closed := f.now.Add(-2 * time.Hour)
	event.RegistrationClosesAt = &closed
	promoted := f.now.Add(-time.Hour)
	reg := &model.Registration{ID: uuid.New(), EventID: event.ID, UserID: f.user, Status: model.RegConfirmed,
		CreatedAt: f.now.Add(-48 * time.Hour), PromotedAt: &promoted}

	saved := f.cancelFlow(t, event, reg)

	assert.False(t, saved.WasLateCancel, "поднятый из очереди после рубежа за отказ не наказывается")
}

func TestCancelPromotesFirstFromWaitlist(t *testing.T) {
	f := newRegFixture(t)
	event := f.openEvent(2, true)
	mine := &model.Registration{ID: uuid.New(), EventID: event.ID, UserID: f.user, Status: model.RegConfirmed,
		CreatedAt: f.now.Add(-48 * time.Hour)}
	pos := 1
	next := model.Registration{ID: uuid.New(), EventID: event.ID, UserID: uuid.New(), Status: model.RegWaitlist, WaitlistPos: &pos}

	f.events.EXPECT().FindForUpdate(mock.Anything, event.ID).Return(event, nil)
	f.regs.EXPECT().Active(mock.Anything, event.ID, f.user).Return(mine, nil)
	f.regs.EXPECT().Save(mock.Anything, mock.MatchedBy(func(r *model.Registration) bool {
		return r.UserID == f.user && r.Status == model.RegCancelled
	})).Return(nil)
	f.regs.EXPECT().CountConfirmed(mock.Anything, event.ID).Return(1, nil)
	f.regs.EXPECT().Waitlist(mock.Anything, event.ID).Return([]model.Registration{next}, nil)
	f.strikes.EXPECT().Restricted(mock.Anything, f.org, next.UserID).Return(false, nil)
	f.regs.EXPECT().Save(mock.Anything, mock.MatchedBy(func(r *model.Registration) bool {
		return r.UserID == next.UserID && r.Status == model.RegConfirmed && r.PromotedAt != nil && r.WaitlistPos == nil
	})).Return(nil)
	f.regs.EXPECT().Resequence(mock.Anything, event.ID).Return(nil)

	require.NoError(t, f.svc.Cancel(context.Background(), f.actor(), event.ID, nil))
}

func TestCancelOfLeaderRegistrationIsRejected(t *testing.T) {
	f := newRegFixture(t)
	event := f.openEvent(10, true)
	f.events.EXPECT().FindForUpdate(mock.Anything, event.ID).Return(event, nil)
	f.regs.EXPECT().Active(mock.Anything, event.ID, f.user).
		Return(&model.Registration{UserID: f.user, Status: model.RegConfirmed, AsLeader: true}, nil)

	err := f.svc.Cancel(context.Background(), f.actor(), event.ID, nil)

	requireCode(t, err, apperr.CodeLeaderRegistration)
}

func TestCancelSomeoneElseNeedsLeader(t *testing.T) {
	f := newRegFixture(t)
	event := f.openEvent(10, true)
	f.events.EXPECT().FindByID(mock.Anything, event.ID).Return(event, nil)
	f.members.EXPECT().Find(mock.Anything, f.org, f.user).Return(f.member(model.StatusMember), nil)
	f.events.EXPECT().IsLeader(mock.Anything, event.ID, f.user).Return(false, nil)
	other := uuid.New()

	err := f.svc.Cancel(context.Background(), f.actor(), event.ID, &other)

	requireCode(t, err, apperr.CodeForbidden)
}

func TestTakeFromWaitlistNeedsFreeSpot(t *testing.T) {
	f := newRegFixture(t)
	event := f.openEvent(5, true)
	event.LeaderID = f.user
	f.events.EXPECT().FindByID(mock.Anything, event.ID).Return(event, nil)
	f.events.EXPECT().FindForUpdate(mock.Anything, event.ID).Return(event, nil)
	f.regs.EXPECT().CountConfirmed(mock.Anything, event.ID).Return(5, nil)

	err := f.svc.TakeFromWaitlist(context.Background(), f.actor(), event.ID, uuid.New())

	requireCode(t, err, apperr.CodeNoFreeSpot)
}

func TestNoPromotionAfterCutoff(t *testing.T) {
	f := newRegFixture(t)
	event := f.openEvent(10, true)
	closed := f.now.Add(-time.Minute)
	event.RegistrationClosesAt = &closed

	promoted, err := f.svc.promote(context.Background(), event)

	require.NoError(t, err)
	assert.Nil(t, promoted, "после закрытия записи очередь стоит, лидер берёт из неё руками")
}
