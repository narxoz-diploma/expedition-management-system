package service

import (
	"context"
	"net/mail"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/auth"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
)

const minPasswordLength = 8

type Tokens struct {
	AccessToken      string
	AccessExpiresAt  time.Time
	RefreshToken     string
	RefreshExpiresAt time.Time
	User             *model.User
}

type RegisterInput struct {
	Email    string
	Password string
	FullName string
}

type AuthService struct {
	users  UserRepository
	tokens TokenRepository
	issuer TokenIssuer
	tx     TxManager
	log    logrus.FieldLogger
	now    Clock
}

func NewAuthService(users UserRepository, tokens TokenRepository, issuer TokenIssuer, tx TxManager, log logrus.FieldLogger) *AuthService {
	return &AuthService{users: users, tokens: tokens, issuer: issuer, tx: tx, log: log, now: systemClock}
}

func (s *AuthService) Register(ctx context.Context, in RegisterInput) (*Tokens, error) {
	email := strings.ToLower(strings.TrimSpace(in.Email))
	name := strings.Join(strings.Fields(in.FullName), " ")

	fields := map[string]string{}
	if _, err := mail.ParseAddress(email); err != nil || !strings.Contains(email, "@") {
		fields["email"] = "Введите корректный email"
	}
	if n := utf8.RuneCountInString(name); n < 2 || n > 120 {
		fields["fullName"] = "Имя от 2 до 120 символов"
	}
	if msg := passwordProblem(in.Password); msg != "" {
		fields["password"] = msg
	}
	if len(fields) > 0 {
		return nil, apperr.Validation(fields)
	}

	hash, err := auth.HashPassword(in.Password)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	user := &model.User{
		Email:        email,
		PasswordHash: hash,
		PlatformRole: model.PlatformRoleUser,
		FullName:     name,
	}
	if err := s.users.Create(ctx, user); err != nil {
		if isDuplicate(err) {
			return nil, apperr.Conflict(apperr.CodeEmailTaken, "Этот email уже зарегистрирован")
		}
		return nil, internal(err)
	}

	s.log.WithField("user_id", user.ID).Info("User registered")
	return s.issue(ctx, user)
}

func (s *AuthService) Login(ctx context.Context, email, password string) (*Tokens, error) {
	user, err := s.users.FindByEmail(ctx, strings.TrimSpace(email))
	// Один ответ на «нет такого email» и «неверный пароль»: иначе по ответу
	// можно перебрать, кто зарегистрирован.
	if isNotFound(err) || (err == nil && !auth.CheckPassword(user.PasswordHash, password)) {
		return nil, apperr.Unauthorized(apperr.CodeBadCredential, "Неверный email или пароль")
	}
	if err != nil {
		return nil, internal(err)
	}
	s.log.WithField("user_id", user.ID).Info("User logged in")
	return s.issue(ctx, user)
}

// Refresh меняет refresh-токен на новую пару. Старый отзывается: повторное
// предъявление отозванного значит, что токен утёк, и тогда гаснут все сессии
// человека.
func (s *AuthService) Refresh(ctx context.Context, refreshToken string) (*Tokens, error) {
	var result *Tokens
	var reused uuid.UUID
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		stored, err := s.tokens.FindForUpdate(ctx, auth.HashRefreshToken(refreshToken))
		if isNotFound(err) {
			return apperr.Unauthorized(apperr.CodeInvalidToken, "Сессия истекла, войдите снова")
		}
		if err != nil {
			return internal(err)
		}
		if stored.RevokedAt != nil {
			reused = stored.UserID
			return apperr.Unauthorized(apperr.CodeInvalidToken, "Сессия истекла, войдите снова")
		}
		if !stored.ExpiresAt.After(s.now()) {
			return apperr.Unauthorized(apperr.CodeInvalidToken, "Сессия истекла, войдите снова")
		}
		if err := s.tokens.Revoke(ctx, stored.ID); err != nil {
			return internal(err)
		}
		user, err := s.users.FindByID(ctx, stored.UserID)
		if err != nil {
			return notFoundOr(err, apperr.CodeInvalidToken, "Сессия истекла, войдите снова")
		}
		result, err = s.issue(ctx, user)
		return err
	})
	if reused != uuid.Nil {
		s.log.WithField("user_id", reused).Warn("Revoked refresh token reused, revoking all sessions")
		if revokeErr := s.tokens.RevokeAll(ctx, reused); revokeErr != nil {
			s.log.WithError(revokeErr).Error("Failed to revoke sessions")
		}
	}
	return result, err
}

func (s *AuthService) Logout(ctx context.Context, refreshToken string) error {
	return s.tx.WithinTx(ctx, func(ctx context.Context) error {
		stored, err := s.tokens.FindForUpdate(ctx, auth.HashRefreshToken(refreshToken))
		if isNotFound(err) {
			return nil
		}
		if err != nil {
			return internal(err)
		}
		return internal(s.tokens.Revoke(ctx, stored.ID))
	})
}

func (s *AuthService) ChangePassword(ctx context.Context, actor *Actor, current, next string) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	user, err := s.users.FindByID(ctx, actor.UserID)
	if err != nil {
		return notFoundOr(err, apperr.CodeUserNotFound, "Пользователь не найден")
	}
	if !auth.CheckPassword(user.PasswordHash, current) {
		return apperr.Validation(map[string]string{"currentPassword": "Текущий пароль неверен"})
	}
	if msg := passwordProblem(next); msg != "" {
		return apperr.Validation(map[string]string{"newPassword": msg})
	}
	hash, err := auth.HashPassword(next)
	if err != nil {
		return apperr.Internal(err)
	}
	if err := s.users.UpdatePassword(ctx, user.ID, hash); err != nil {
		return internal(err)
	}
	// Смена пароля выкидывает все остальные сессии: ради этого её часто и меняют.
	if err := s.tokens.RevokeAll(ctx, user.ID); err != nil {
		return internal(err)
	}
	s.log.WithField("user_id", user.ID).Info("Password changed")
	return nil
}

func (s *AuthService) issue(ctx context.Context, user *model.User) (*Tokens, error) {
	access, accessExp, err := s.issuer.IssueAccess(user.ID, user.PlatformRole)
	if err != nil {
		return nil, apperr.Internal(err)
	}
	refresh, hash, refreshExp, err := s.issuer.NewRefreshToken()
	if err != nil {
		return nil, apperr.Internal(err)
	}
	if err := s.tokens.Create(ctx, &model.RefreshToken{
		UserID: user.ID, TokenHash: hash, ExpiresAt: refreshExp,
	}); err != nil {
		return nil, internal(err)
	}
	return &Tokens{
		AccessToken: access, AccessExpiresAt: accessExp,
		RefreshToken: refresh, RefreshExpiresAt: refreshExp,
		User: user,
	}, nil
}

func passwordProblem(password string) string {
	switch {
	case utf8.RuneCountInString(password) < minPasswordLength:
		return "Пароль не короче 8 символов"
	case len(password) > auth.MaxPasswordBytes:
		return "Пароль слишком длинный"
	case strings.TrimSpace(password) == "":
		return "Пароль не может состоять из пробелов"
	}
	return ""
}
