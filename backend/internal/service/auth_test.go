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
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/auth"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/repository"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/service/mocks"
)

type authFixture struct {
	users  *mocks.UserRepository
	tokens *mocks.TokenRepository
	svc    *AuthService
	now    time.Time
}

func newAuthFixture(t *testing.T) authFixture {
	f := authFixture{
		users:  mocks.NewUserRepository(t),
		tokens: mocks.NewTokenRepository(t),
		now:    time.Date(2026, 12, 1, 10, 0, 0, 0, time.UTC),
	}
	issuer := auth.NewTokenManager("test-secret-that-is-long-enough-123456", 15*time.Minute, time.Hour)
	f.svc = NewAuthService(f.users, f.tokens, issuer, fakeTx{}, silentLog())
	f.svc.now = fixedClock(f.now)
	return f
}

func TestRegisterValidatesInput(t *testing.T) {
	f := newAuthFixture(t)

	_, err := f.svc.Register(context.Background(), RegisterInput{Email: "not-an-email", Password: "short", FullName: "A"})

	requireCode(t, err, apperr.CodeValidation)
	appErr, _ := apperr.As(err)
	assert.Contains(t, appErr.Fields, "email")
	assert.Contains(t, appErr.Fields, "password")
	assert.Contains(t, appErr.Fields, "fullName")
}

func TestRegisterHashesPasswordAndIssuesTokens(t *testing.T) {
	f := newAuthFixture(t)
	f.users.EXPECT().Create(mock.Anything, mock.AnythingOfType("*model.User")).
		Run(func(_ context.Context, u *model.User) {
			u.ID = uuid.New()
			// Пароль в базу уходит только хешем.
			assert.NotEqual(t, "mountain-2026", u.PasswordHash)
			assert.True(t, auth.CheckPassword(u.PasswordHash, "mountain-2026"))
			assert.Equal(t, "aigerim@example.com", u.Email)
			assert.Equal(t, model.PlatformRoleUser, u.PlatformRole)
		}).Return(nil)
	f.tokens.EXPECT().Create(mock.Anything, mock.AnythingOfType("*model.RefreshToken")).Return(nil)

	tokens, err := f.svc.Register(context.Background(), RegisterInput{
		Email: "  Aigerim@Example.com ", Password: "mountain-2026", FullName: "Айгерим  Сапарова",
	})

	require.NoError(t, err)
	assert.NotEmpty(t, tokens.AccessToken)
	assert.NotEmpty(t, tokens.RefreshToken)
	assert.Equal(t, "Айгерим Сапарова", tokens.User.FullName)
}

func TestRegisterRejectsTakenEmail(t *testing.T) {
	f := newAuthFixture(t)
	f.users.EXPECT().Create(mock.Anything, mock.Anything).Return(repository.ErrDuplicate)

	_, err := f.svc.Register(context.Background(), RegisterInput{
		Email: "taken@example.com", Password: "mountain-2026", FullName: "Тимур Ахметов",
	})

	requireCode(t, err, apperr.CodeEmailTaken)
}

func TestLoginGivesSameAnswerForUnknownEmailAndWrongPassword(t *testing.T) {
	f := newAuthFixture(t)
	hash, _ := auth.HashPassword("right-password")
	f.users.EXPECT().FindByEmail(mock.Anything, "nobody@example.com").Return(nil, repository.ErrNotFound)
	f.users.EXPECT().FindByEmail(mock.Anything, "user@example.com").
		Return(&model.User{ID: uuid.New(), PasswordHash: hash}, nil)

	_, unknown := f.svc.Login(context.Background(), "nobody@example.com", "whatever")
	_, wrong := f.svc.Login(context.Background(), "user@example.com", "wrong-password")

	requireCode(t, unknown, apperr.CodeBadCredential)
	requireCode(t, wrong, apperr.CodeBadCredential)
}

func TestRefreshRotatesToken(t *testing.T) {
	f := newAuthFixture(t)
	userID := uuid.New()
	stored := &model.RefreshToken{ID: uuid.New(), UserID: userID, ExpiresAt: f.now.Add(time.Hour)}
	f.tokens.EXPECT().FindForUpdate(mock.Anything, auth.HashRefreshToken("old")).Return(stored, nil)
	f.tokens.EXPECT().Revoke(mock.Anything, stored.ID).Return(nil)
	f.users.EXPECT().FindByID(mock.Anything, userID).Return(&model.User{ID: userID}, nil)
	f.tokens.EXPECT().Create(mock.Anything, mock.Anything).Return(nil)

	tokens, err := f.svc.Refresh(context.Background(), "old")

	require.NoError(t, err)
	assert.NotEqual(t, "old", tokens.RefreshToken)
}

func TestRefreshWithRevokedTokenRevokesAllSessions(t *testing.T) {
	f := newAuthFixture(t)
	userID := uuid.New()
	revoked := f.now.Add(-time.Minute)
	f.tokens.EXPECT().FindForUpdate(mock.Anything, mock.Anything).
		Return(&model.RefreshToken{ID: uuid.New(), UserID: userID, RevokedAt: &revoked, ExpiresAt: f.now.Add(time.Hour)}, nil)
	f.tokens.EXPECT().RevokeAll(mock.Anything, userID).Return(nil)

	_, err := f.svc.Refresh(context.Background(), "stolen")

	requireCode(t, err, apperr.CodeInvalidToken)
}

func TestRefreshRejectsExpiredToken(t *testing.T) {
	f := newAuthFixture(t)
	f.tokens.EXPECT().FindForUpdate(mock.Anything, mock.Anything).
		Return(&model.RefreshToken{ID: uuid.New(), ExpiresAt: f.now.Add(-time.Second)}, nil)

	_, err := f.svc.Refresh(context.Background(), "expired")

	requireCode(t, err, apperr.CodeInvalidToken)
}

func TestChangePasswordChecksCurrentPassword(t *testing.T) {
	f := newAuthFixture(t)
	userID := uuid.New()
	hash, _ := auth.HashPassword("current-password")
	f.users.EXPECT().FindByID(mock.Anything, userID).Return(&model.User{ID: userID, PasswordHash: hash}, nil)

	err := f.svc.ChangePassword(context.Background(), &Actor{UserID: userID}, "wrong", "new-password-1")

	requireCode(t, err, apperr.CodeValidation)
}

func TestChangePasswordRevokesOtherSessions(t *testing.T) {
	f := newAuthFixture(t)
	userID := uuid.New()
	hash, _ := auth.HashPassword("current-password")
	f.users.EXPECT().FindByID(mock.Anything, userID).Return(&model.User{ID: userID, PasswordHash: hash}, nil)
	f.users.EXPECT().UpdatePassword(mock.Anything, userID, mock.AnythingOfType("string")).Return(nil)
	f.tokens.EXPECT().RevokeAll(mock.Anything, userID).Return(nil)

	err := f.svc.ChangePassword(context.Background(), &Actor{UserID: userID}, "current-password", "new-password-1")

	require.NoError(t, err)
}

func TestChangePasswordNeedsSignIn(t *testing.T) {
	f := newAuthFixture(t)
	requireCode(t, f.svc.ChangePassword(context.Background(), nil, "a", "b"), apperr.CodeNotAuthed)
}
