package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
)

type OrganizationRepository struct {
	db *gorm.DB
}

func NewOrganizationRepository(db *gorm.DB) *OrganizationRepository {
	return &OrganizationRepository{db: db}
}

func (r *OrganizationRepository) Create(ctx context.Context, org *model.Organization) error {
	return translate(conn(ctx, r.db).Create(org).Error)
}

func (r *OrganizationRepository) FindBySlug(ctx context.Context, slug string) (*model.Organization, error) {
	var org model.Organization
	err := conn(ctx, r.db).First(&org, "slug = ?", slug).Error
	return &org, translate(err)
}

func (r *OrganizationRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Organization, error) {
	var org model.Organization
	err := conn(ctx, r.db).First(&org, "id = ?", id).Error
	return &org, translate(err)
}

func (r *OrganizationRepository) Update(ctx context.Context, org *model.Organization) error {
	org.UpdatedAt = time.Now().UTC()
	res := conn(ctx, r.db).Model(org).Select("name", "description", "city", "updated_at").Updates(org)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *OrganizationRepository) Delete(ctx context.Context, id uuid.UUID) error {
	res := conn(ctx, r.db).Delete(&model.Organization{}, "id = ?", id)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *OrganizationRepository) List(ctx context.Context, query string, limit, offset int) ([]model.OrganizationView, int64, error) {
	base := conn(ctx, r.db).Table("organizations o")
	if query != "" {
		like := "%" + query + "%"
		base = base.Where("o.name ilike ? or o.city ilike ? or o.description ilike ?", like, like, like)
	}
	base = base.Session(&gorm.Session{})
	var total int64
	if err := base.Count(&total).Error; err != nil {
		return nil, 0, err
	}
	var items []model.OrganizationView
	err := base.Select(`o.*,
		(select count(*) from organization_members m
		  where m.organization_id = o.id and m.status in ('member', 'alumni')) as members_count,
		(select count(*) from events e
		  where e.organization_id = o.id and e.status = 'published' and e.starts_at > now()) as upcoming_events`).
		Order("members_count desc, o.name asc").Limit(limit).Offset(offset).Scan(&items).Error
	return items, total, err
}

func (r *OrganizationRepository) ListForUser(ctx context.Context, userID uuid.UUID) ([]model.OrganizationView, error) {
	var items []model.OrganizationView
	err := conn(ctx, r.db).Table("organizations o").
		Joins("join organization_members m on m.organization_id = o.id and m.user_id = ?", userID).
		Select(`o.*,
		  (select count(*) from organization_members mm
		    where mm.organization_id = o.id and mm.status in ('member', 'alumni')) as members_count,
		  (select count(*) from events e
		    where e.organization_id = o.id and e.status = 'published' and e.starts_at > now()) as upcoming_events`).
		Order("o.name asc").Scan(&items).Error
	return items, err
}

func (r *OrganizationRepository) Stats(ctx context.Context, orgID uuid.UUID) (model.OrganizationStats, error) {
	var stats model.OrganizationStats
	err := conn(ctx, r.db).Raw(`
		with done as (
		  select * from events
		   where organization_id = ?
		     and (status = 'completed' or (status = 'published' and starts_at < now()))
		)
		select (select count(*) from done) as hikes_completed,
		       (select count(*) from organization_members
		         where organization_id = ? and status in ('member', 'alumni')) as members_count,
		       (select coalesce(sum(elevation_gain_m), 0) from done) as total_elevation_m,
		       (select count(distinct coalesce(route_name, title)) from done) as routes_count`,
		orgID, orgID).Scan(&stats).Error
	return stats, err
}

func (r *OrganizationRepository) CreateSettings(ctx context.Context, settings *model.OrganizationSettings) error {
	return conn(ctx, r.db).Create(settings).Error
}

func (r *OrganizationRepository) Settings(ctx context.Context, orgID uuid.UUID) (*model.OrganizationSettings, error) {
	var settings model.OrganizationSettings
	err := conn(ctx, r.db).First(&settings, "organization_id = ?", orgID).Error
	return &settings, translate(err)
}

func (r *OrganizationRepository) UpdateSettings(ctx context.Context, settings *model.OrganizationSettings) error {
	return conn(ctx, r.db).Model(settings).Select("*").Updates(settings).Error
}

func (r *OrganizationRepository) CreateInviteCode(ctx context.Context, code *model.InviteCode) error {
	return translate(conn(ctx, r.db).Create(code).Error)
}

func (r *OrganizationRepository) InviteCodes(ctx context.Context, orgID uuid.UUID) ([]model.InviteCode, error) {
	var codes []model.InviteCode
	err := conn(ctx, r.db).Where("organization_id = ?", orgID).Order("created_at desc").Find(&codes).Error
	return codes, err
}

func (r *OrganizationRepository) FindInviteCodeForUpdate(ctx context.Context, orgID uuid.UUID, code string) (*model.InviteCode, error) {
	var invite model.InviteCode
	err := conn(ctx, r.db).Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&invite, "organization_id = ? and lower(code) = lower(?)", orgID, code).Error
	return &invite, translate(err)
}

func (r *OrganizationRepository) IncrementInviteUses(ctx context.Context, id uuid.UUID) error {
	return conn(ctx, r.db).Model(&model.InviteCode{}).Where("id = ?", id).
		Update("uses", gorm.Expr("uses + 1")).Error
}

// AddKnownPhones добавляет номера, которых ещё нет, и возвращает, сколько
// добавилось на самом деле: повторная вставка того же списка - не ошибка.
func (r *OrganizationRepository) AddKnownPhones(ctx context.Context, orgID uuid.UUID, phones []string, note *string, addedBy uuid.UUID) (int64, error) {
	rows := make([]model.KnownMemberPhone, 0, len(phones))
	now := time.Now().UTC()
	for _, phone := range phones {
		rows = append(rows, model.KnownMemberPhone{
			OrganizationID: orgID, Phone: phone, Note: note, AddedBy: &addedBy, AddedAt: now,
		})
	}
	res := conn(ctx, r.db).Clauses(clause.OnConflict{DoNothing: true}).Create(&rows)
	return res.RowsAffected, res.Error
}

func (r *OrganizationRepository) KnownPhones(ctx context.Context, orgID uuid.UUID) ([]model.KnownMemberPhone, error) {
	var phones []model.KnownMemberPhone
	err := conn(ctx, r.db).Where("organization_id = ?", orgID).Order("added_at desc").Find(&phones).Error
	return phones, err
}

// OrgsKnowingPhone - организации, у которых этот номер в списке известных.
func (r *OrganizationRepository) OrgsKnowingPhone(ctx context.Context, phone string) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := conn(ctx, r.db).Model(&model.KnownMemberPhone{}).Where("phone = ?", phone).
		Pluck("organization_id", &ids).Error
	return ids, err
}

func (r *OrganizationRepository) MarkPhonesMatched(ctx context.Context, orgID uuid.UUID) error {
	return conn(ctx, r.db).Exec(`
		update known_member_phones k
		   set matched_user_id = u.id, matched_at = now()
		  from users u
		 where k.organization_id = ? and u.phone = k.phone and k.matched_user_id is null`,
		orgID).Error
}

func (r *OrganizationRepository) WaiverForms(ctx context.Context, orgID uuid.UUID) ([]model.WaiverForm, error) {
	var forms []model.WaiverForm
	err := conn(ctx, r.db).Where("organization_id = ?", orgID).Find(&forms).Error
	return forms, err
}

func (r *OrganizationRepository) SaveWaiverForm(ctx context.Context, form *model.WaiverForm) error {
	return conn(ctx, r.db).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "organization_id"}, {Name: "kind"}},
		DoUpdates: clause.AssignmentColumns([]string{"file_key", "uploaded_by", "updated_at"}),
	}).Create(form).Error
}

func (r *OrganizationRepository) DeleteWaiverForm(ctx context.Context, orgID uuid.UUID, kind string) error {
	return conn(ctx, r.db).Delete(&model.WaiverForm{}, "organization_id = ? and kind = ?", orgID, kind).Error
}
