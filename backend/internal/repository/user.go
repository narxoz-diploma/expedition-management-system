package repository

import (
	"context"
	"errors"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
)

// ErrNotFound - строки нет. Отдельно от ошибки базы: вызывающий обязан
// различать «нет такого» и «база не ответила».
var ErrNotFound = errors.New("not found")

// ErrDuplicate - нарушен уникальный индекс.
var ErrDuplicate = errors.New("duplicate")

func translate(err error) error {
	switch {
	case err == nil:
		return nil
	case errors.Is(err, gorm.ErrRecordNotFound):
		return ErrNotFound
	case errors.Is(err, gorm.ErrDuplicatedKey):
		return ErrDuplicate
	default:
		return err
	}
}

type UserRepository struct {
	db *gorm.DB
}

func NewUserRepository(db *gorm.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) Create(ctx context.Context, user *model.User) error {
	return translate(conn(ctx, r.db).Create(user).Error)
}

func (r *UserRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.User, error) {
	var user model.User
	err := conn(ctx, r.db).First(&user, "id = ?", id).Error
	return &user, translate(err)
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*model.User, error) {
	var user model.User
	err := conn(ctx, r.db).First(&user, "lower(email) = lower(?)", email).Error
	return &user, translate(err)
}

// Update сохраняет поля профиля. Select("*") нужен, чтобы GORM записал и
// обнулённые поля: без него nil и пустые значения молча пропускаются.
func (r *UserRepository) Update(ctx context.Context, user *model.User) error {
	user.UpdatedAt = time.Now().UTC()
	res := conn(ctx, r.db).Model(user).Select("*").Omit("id", "created_at", "email", "password_hash", "platform_role").Updates(user)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *UserRepository) UpdatePassword(ctx context.Context, id uuid.UUID, hash string) error {
	return r.updateColumn(ctx, id, "password_hash", hash)
}

func (r *UserRepository) UpdatePlatformRole(ctx context.Context, id uuid.UUID, role string) error {
	return r.updateColumn(ctx, id, "platform_role", role)
}

func (r *UserRepository) UpdateAvatar(ctx context.Context, id uuid.UUID, key *string) error {
	return r.updateColumn(ctx, id, "avatar_key", key)
}

func (r *UserRepository) UpdateTeamCard(ctx context.Context, id uuid.UUID, bio, instagram *string) error {
	res := conn(ctx, r.db).Model(&model.User{}).Where("id = ?", id).
		Updates(map[string]any{"bio": bio, "instagram": instagram, "updated_at": time.Now().UTC()})
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *UserRepository) updateColumn(ctx context.Context, id uuid.UUID, column string, value any) error {
	res := conn(ctx, r.db).Model(&model.User{}).Where("id = ?", id).
		Updates(map[string]any{column: value, "updated_at": time.Now().UTC()})
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *UserRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := conn(ctx, r.db).Delete(&model.User{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *UserRepository) List(ctx context.Context, query string, limit, offset int) ([]model.UserListItem, int64, error) {
	base := conn(ctx, r.db).Table("users u")
	if query != "" {
		like := "%" + query + "%"
		base = base.Where("u.full_name ilike ? or u.email ilike ?", like, like)
	}
	base = base.Session(&gorm.Session{})
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.UserListItem
	err := base.Select(`u.id, u.email, u.full_name, u.platform_role, u.created_at,
		(select count(*) from organization_members m where m.user_id = u.id) as orgs`).
		Order("u.created_at desc").Limit(limit).Offset(offset).Scan(&items).Error
	return items, total, err
}

func (r *UserRepository) CountAdmins(ctx context.Context) (int64, error) {
	var n int64
	err := conn(ctx, r.db).Model(&model.User{}).Where("platform_role = ?", model.PlatformRoleAdmin).Count(&n).Error
	return n, err
}

func (r *UserRepository) Contacts(ctx context.Context, userID uuid.UUID) ([]model.EmergencyContact, error) {
	var contacts []model.EmergencyContact
	err := conn(ctx, r.db).Where("user_id = ?", userID).Order("created_at asc").Find(&contacts).Error
	return contacts, err
}

func (r *UserRepository) ContactsOf(ctx context.Context, userIDs []uuid.UUID) ([]model.EmergencyContact, error) {
	var contacts []model.EmergencyContact
	if len(userIDs) == 0 {
		return contacts, nil
	}
	err := conn(ctx, r.db).Where("user_id in ?", userIDs).Order("created_at asc").Find(&contacts).Error
	return contacts, err
}

// SaveContact обновляет контакт только своего человека: условие по user_id
// стоит в самом запросе, чужую строку так не задеть.
func (r *UserRepository) SaveContact(ctx context.Context, contact *model.EmergencyContact) error {
	if contact.ID == uuid.Nil {
		return translate(conn(ctx, r.db).Create(contact).Error)
	}
	res := conn(ctx, r.db).Model(&model.EmergencyContact{}).
		Where("id = ? and user_id = ?", contact.ID, contact.UserID).
		Updates(map[string]any{
			"full_name": contact.FullName,
			"phone":     contact.Phone,
			"relation":  contact.Relation,
			"is_parent": contact.IsParent,
		})
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// IsComplete - готов ли профиль к записи. Повторяет profile_is_complete():
// контакт со своим же номером не считается, с маршрута лидер позвонит тому,
// с кем беда.
func (r *UserRepository) IsComplete(ctx context.Context, userID uuid.UUID) (bool, error) {
	var ok bool
	err := conn(ctx, r.db).Raw(`
		select exists (
		  select 1 from users u
		   where u.id = ?
		     and u.phone is not null
		     and u.birth_date is not null
		     and u.consent_pd_at is not null
		     and u.fitness_level is not null
		     and exists (select 1 from emergency_contacts ec
		                  where ec.user_id = u.id and ec.phone is distinct from u.phone))`,
		userID).Scan(&ok).Error
	return ok, err
}

type TokenRepository struct {
	db *gorm.DB
}

func NewTokenRepository(db *gorm.DB) *TokenRepository {
	return &TokenRepository{db: db}
}

func (r *TokenRepository) Create(ctx context.Context, token *model.RefreshToken) error {
	return conn(ctx, r.db).Create(token).Error
}

// FindForUpdate блокирует строку: два параллельных обновления одним токеном
// не должны оба получить новую пару.
func (r *TokenRepository) FindForUpdate(ctx context.Context, hash string) (*model.RefreshToken, error) {
	var token model.RefreshToken
	err := conn(ctx, r.db).Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&token, "token_hash = ?", hash).Error
	return &token, translate(err)
}

func (r *TokenRepository) Revoke(ctx context.Context, id uuid.UUID) error {
	return conn(ctx, r.db).Model(&model.RefreshToken{}).
		Where("id = ? and revoked_at is null", id).
		Update("revoked_at", time.Now().UTC()).Error
}

func (r *TokenRepository) RevokeAll(ctx context.Context, userID uuid.UUID) error {
	return conn(ctx, r.db).Model(&model.RefreshToken{}).
		Where("user_id = ? and revoked_at is null", userID).
		Update("revoked_at", time.Now().UTC()).Error
}
