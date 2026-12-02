package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
)

type MemberRepository struct {
	db *gorm.DB
}

func NewMemberRepository(db *gorm.DB) *MemberRepository {
	return &MemberRepository{db: db}
}

func (r *MemberRepository) Find(ctx context.Context, orgID, userID uuid.UUID) (*model.OrganizationMember, error) {
	var member model.OrganizationMember
	err := conn(ctx, r.db).First(&member, "organization_id = ? and user_id = ?", orgID, userID).Error
	return &member, translate(err)
}

// Ensure заводит строку членства гостем, если её нет, и возвращает текущую.
// Гость в организации появляется, когда записывается на открытое событие
// или подаёт заявку, - так его видит лидер в справочнике.
func (r *MemberRepository) Ensure(ctx context.Context, orgID, userID uuid.UUID) (*model.OrganizationMember, error) {
	now := time.Now().UTC()
	row := model.OrganizationMember{
		OrganizationID: orgID, UserID: userID,
		Role: model.RoleParticipant, Status: model.StatusGuest,
		CreatedAt: now, UpdatedAt: now,
	}
	if err := conn(ctx, r.db).Clauses(clause.OnConflict{DoNothing: true}).Create(&row).Error; err != nil {
		return nil, err
	}
	var member model.OrganizationMember
	err := conn(ctx, r.db).Clauses(clause.Locking{Strength: "UPDATE"}).
		First(&member, "organization_id = ? and user_id = ?", orgID, userID).Error
	return &member, translate(err)
}

func (r *MemberRepository) Create(ctx context.Context, member *model.OrganizationMember) error {
	return translate(conn(ctx, r.db).Create(member).Error)
}

// Save пишет все поля строки. Условие по паре ключей стоит в запросе явно:
// изменённых строк ноль - значит человека в организации нет.
func (r *MemberRepository) Save(ctx context.Context, member *model.OrganizationMember) error {
	member.UpdatedAt = time.Now().UTC()
	res := conn(ctx, r.db).Model(&model.OrganizationMember{}).
		Where("organization_id = ? and user_id = ?", member.OrganizationID, member.UserID).
		Select("role", "status", "joined_at", "verified_by", "verification_method",
			"banned_at", "ban_reason", "club_title", "team_order", "chat_status",
			"chat_status_at", "updated_at").
		Updates(member)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MemberRepository) Delete(ctx context.Context, orgID, userID uuid.UUID) error {
	res := conn(ctx, r.db).Delete(&model.OrganizationMember{}, "organization_id = ? and user_id = ?", orgID, userID)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *MemberRepository) CountAdmins(ctx context.Context, orgID uuid.UUID) (int64, error) {
	var n int64
	err := conn(ctx, r.db).Model(&model.OrganizationMember{}).
		Where("organization_id = ? and role = ?", orgID, model.RoleAdmin).Count(&n).Error
	return n, err
}

func (r *MemberRepository) IsStaffAnywhere(ctx context.Context, userID uuid.UUID) (bool, error) {
	var n int64
	err := conn(ctx, r.db).Model(&model.OrganizationMember{}).
		Where("user_id = ? and role in ?", userID, []string{model.RoleLeader, model.RoleAdmin}).Count(&n).Error
	return n > 0, err
}

func (r *MemberRepository) members(ctx context.Context, orgID uuid.UUID) *gorm.DB {
	return conn(ctx, r.db).Table("organization_members m").
		Joins("join users u on u.id = m.user_id").
		Where("m.organization_id = ?", orgID).
		Select("m.*, u.full_name, u.phone, u.occupation, u.institution, u.study_year, u.avatar_key, u.bio, u.instagram")
}

// Staff - лидеры и админы организации: команда на сайте и список, из
// которого выбирают лидеров события.
func (r *MemberRepository) Staff(ctx context.Context, orgID uuid.UUID) ([]model.MemberView, error) {
	var rows []model.MemberView
	err := r.members(ctx, orgID).
		Where("m.role in ?", []string{model.RoleLeader, model.RoleAdmin}).
		Order("m.team_order asc nulls last, u.full_name asc").Scan(&rows).Error
	return rows, err
}

func (r *MemberRepository) ByStatus(ctx context.Context, orgID uuid.UUID, statuses []string) ([]model.MemberView, error) {
	var rows []model.MemberView
	err := r.members(ctx, orgID).Where("m.status in ?", statuses).
		Order("m.created_at asc").Scan(&rows).Error
	return rows, err
}

func (r *MemberRepository) Directory(ctx context.Context, orgID uuid.UUID, limit int) ([]model.DirectoryRow, error) {
	var rows []model.DirectoryRow
	err := conn(ctx, r.db).Raw(`
		select u.id as user_id, u.full_name, m.status, m.role, u.occupation, u.institution, u.study_year, u.phone,
		       u.fitness_level, u.visited_places, m.chat_status, m.banned_at,
		       (select count(*) from attendance a join events e on e.id = a.event_id
		         where a.user_id = u.id and e.organization_id = m.organization_id
		           and a.result = 'no_show')::int as no_show_count,
		       (select count(*) from (
		          select a.event_id from attendance a join events e on e.id = a.event_id
		           where a.user_id = u.id and e.organization_id = m.organization_id
		             and a.result = 'completed'
		          union
		          select r.event_id from registrations r join events e on e.id = r.event_id
		           where r.user_id = u.id and e.organization_id = m.organization_id
		             and r.as_leader and r.status <> 'cancelled'
		             and e.status in ('published', 'completed') and e.starts_at < now()
		        ) done)::int as hikes_completed,
		       (select count(*) from registrations r join events e on e.id = r.event_id
		         where r.user_id = u.id and e.organization_id = m.organization_id
		           and r.as_leader and r.status <> 'cancelled'
		           and e.status in ('published', 'completed') and e.starts_at < now())::int as hikes_led,
		       (select max(e.starts_at) from registrations r join events e on e.id = r.event_id
		         where r.user_id = u.id and e.organization_id = m.organization_id
		           and r.status <> 'cancelled' and e.starts_at < now()) as last_hike_at
		  from organization_members m
		  join users u on u.id = m.user_id
		 where m.organization_id = ?
		 order by u.full_name asc
		 limit ?`, orgID, limit).Scan(&rows).Error
	return rows, err
}

// Stale - участники без записей больше года: им пора напомнить или удалить
// данные. Свежих, кто вступил меньше года назад, не трогаем.
func (r *MemberRepository) Stale(ctx context.Context, orgID uuid.UUID) ([]model.StaleRow, error) {
	var rows []model.StaleRow
	err := conn(ctx, r.db).Raw(`
		select u.id as user_id, u.full_name, m.status, m.created_at,
		       (select max(e.starts_at) from registrations r join events e on e.id = r.event_id
		         where r.user_id = u.id and e.organization_id = m.organization_id
		           and r.status <> 'cancelled') as last_hike_at,
		       exists (select 1 from emergency_contacts ec where ec.user_id = u.id) as has_emergency_contact
		  from organization_members m
		  join users u on u.id = m.user_id
		 where m.organization_id = ?
		   and m.role = 'participant'
		   and m.created_at < now() - interval '12 months'
		   and not exists (
		     select 1 from registrations r join events e on e.id = r.event_id
		      where r.user_id = u.id and e.organization_id = m.organization_id
		        and r.status <> 'cancelled' and e.starts_at > now() - interval '12 months')
		 order by last_hike_at asc nulls first`, orgID).Scan(&rows).Error
	return rows, err
}

// PromoteByPhones делает участниками всех, чей телефон есть в списке
// известных номеров организации: и гостей, и заявителей, и тех, кто на
// платформе есть, а в эту организацию ещё не заходил. Список номеров из
// группы - это и есть «эти люди у нас уже состоят».
func (r *MemberRepository) PromoteByPhones(ctx context.Context, orgID, verifiedBy uuid.UUID) (int64, error) {
	inserted := conn(ctx, r.db).Exec(`
		insert into organization_members (organization_id, user_id, role, status, joined_at,
		                                  verification_method, verified_by)
		select k.organization_id, u.id, 'participant', 'member', now(), 'phone_match', ?
		  from known_member_phones k
		  join users u on u.phone = k.phone
		 where k.organization_id = ?
		on conflict (organization_id, user_id) do nothing`, verifiedBy, orgID)
	if inserted.Error != nil {
		return 0, inserted.Error
	}
	updated := conn(ctx, r.db).Exec(`
		update organization_members m
		   set status = 'member',
		       joined_at = coalesce(m.joined_at, now()),
		       verification_method = coalesce(m.verification_method, 'phone_match'),
		       verified_by = coalesce(m.verified_by, ?),
		       updated_at = now()
		  from users u, known_member_phones k
		 where m.organization_id = ? and u.id = m.user_id
		   and k.organization_id = m.organization_id and k.phone = u.phone
		   and m.status in ('guest', 'pending')`, verifiedBy, orgID)
	return inserted.RowsAffected + updated.RowsAffected, updated.Error
}

// RevokeFirstHike возвращает в гости того, кто стал участником только по
// первому походу, если засчитанного похода в организации больше нет.
func (r *MemberRepository) RevokeFirstHike(ctx context.Context, orgID, userID uuid.UUID) error {
	return conn(ctx, r.db).Exec(`
		update organization_members m
		   set status = 'guest', joined_at = null, verification_method = null,
		       verified_by = null, updated_at = now()
		 where m.organization_id = ? and m.user_id = ?
		   and m.verification_method = 'first_hike'
		   and not exists (
		     select 1 from attendance a join events e on e.id = a.event_id
		      where a.user_id = m.user_id and e.organization_id = m.organization_id
		        and a.result = 'completed')`, orgID, userID).Error
}
