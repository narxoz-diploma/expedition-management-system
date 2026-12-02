package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
)

type RegistrationRepository struct {
	db *gorm.DB
}

func NewRegistrationRepository(db *gorm.DB) *RegistrationRepository {
	return &RegistrationRepository{db: db}
}

func (r *RegistrationRepository) Create(ctx context.Context, reg *model.Registration) error {
	return translate(conn(ctx, r.db).Create(reg).Error)
}

// Active - действующая запись человека на событие (не отменённая).
func (r *RegistrationRepository) Active(ctx context.Context, eventID, userID uuid.UUID) (*model.Registration, error) {
	var reg model.Registration
	err := conn(ctx, r.db).First(&reg, "event_id = ? and user_id = ? and status <> ?",
		eventID, userID, model.RegCancelled).Error
	return &reg, translate(err)
}

func (r *RegistrationRepository) Save(ctx context.Context, reg *model.Registration) error {
	res := conn(ctx, r.db).Model(reg).Select("*").Omit("id", "event_id", "user_id", "created_at").Updates(reg)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *RegistrationRepository) CountConfirmed(ctx context.Context, eventID uuid.UUID) (int, error) {
	var n int64
	err := conn(ctx, r.db).Model(&model.Registration{}).
		Where("event_id = ? and status = ? and not as_leader", eventID, model.RegConfirmed).Count(&n).Error
	return int(n), err
}

func (r *RegistrationRepository) CountNonLeader(ctx context.Context, eventID uuid.UUID) (int64, error) {
	var n int64
	err := conn(ctx, r.db).Model(&model.Registration{}).
		Where("event_id = ? and not as_leader", eventID).Count(&n).Error
	return n, err
}

func (r *RegistrationRepository) NextWaitlistPos(ctx context.Context, eventID uuid.UUID) (int, error) {
	var pos int
	err := conn(ctx, r.db).Raw(
		"select coalesce(max(waitlist_pos), 0) + 1 from registrations where event_id = ? and status = ?",
		eventID, model.RegWaitlist).Scan(&pos).Error
	return pos, err
}

// Waitlist - очередь по порядку: позиция, потом время записи.
func (r *RegistrationRepository) Waitlist(ctx context.Context, eventID uuid.UUID) ([]model.Registration, error) {
	var regs []model.Registration
	err := conn(ctx, r.db).Where("event_id = ? and status = ?", eventID, model.RegWaitlist).
		Order("waitlist_pos asc nulls last, created_at asc").Find(&regs).Error
	return regs, err
}

// Resequence убирает дыры в позициях очереди после ухода из неё.
func (r *RegistrationRepository) Resequence(ctx context.Context, eventID uuid.UUID) error {
	return conn(ctx, r.db).Exec(`
		with ranked as (
		  select id, row_number() over (order by waitlist_pos nulls last, created_at) as rn
		    from registrations where event_id = ? and status = 'waitlist')
		update registrations r set waitlist_pos = ranked.rn
		  from ranked where r.id = ranked.id and r.waitlist_pos is distinct from ranked.rn`,
		eventID).Error
}

// FutureActive - будущие действующие записи человека, по желанию только в
// одной организации. Нужны бану и удалению аккаунта.
func (r *RegistrationRepository) FutureActive(ctx context.Context, userID uuid.UUID, orgID *uuid.UUID) ([]model.Registration, error) {
	q := conn(ctx, r.db).Table("registrations r").Joins("join events e on e.id = r.event_id").
		Where("r.user_id = ? and r.status <> ? and e.starts_at > now()", userID, model.RegCancelled)
	if orgID != nil {
		q = q.Where("e.organization_id = ?", *orgID)
	}
	var regs []model.Registration
	err := q.Select("r.*").Scan(&regs).Error
	return regs, err
}

// FutureWaitlistEvents - события организации, где человек стоит в очереди.
func (r *RegistrationRepository) FutureWaitlistEvents(ctx context.Context, userID, orgID uuid.UUID) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := conn(ctx, r.db).Table("registrations r").Joins("join events e on e.id = r.event_id").
		Where("r.user_id = ? and r.status = ? and e.starts_at > now() and e.organization_id = ?",
			userID, model.RegWaitlist, orgID).
		Pluck("r.event_id", &ids).Error
	return ids, err
}

func (r *RegistrationRepository) Mine(ctx context.Context, userID uuid.UUID) ([]model.MyEventRow, error) {
	var rows []model.MyEventRow
	err := conn(ctx, r.db).Model(&model.Registration{}).
		Where("user_id = ? and status <> ?", userID, model.RegCancelled).
		Select("status, waitlist_pos, event_id").Scan(&rows).Error
	return rows, err
}

func (r *RegistrationRepository) Roster(ctx context.Context, eventID uuid.UUID) ([]model.RosterRow, error) {
	var rows []model.RosterRow
	err := conn(ctx, r.db).Raw(`
		select r.*, u.full_name, u.phone, u.birth_date, u.occupation, u.institution, u.study_year, u.visited_places,
		       u.fitness_level, a.result as attendance,
		       (select count(*) from attendance a2 join events e2 on e2.id = a2.event_id
		         where a2.user_id = r.user_id and a2.result = 'no_show'
		           and e2.organization_id = e.organization_id)::int as no_show_count
		  from registrations r
		  join users u on u.id = r.user_id
		  join events e on e.id = r.event_id
		  left join attendance a on a.event_id = r.event_id and a.user_id = r.user_id
		 where r.event_id = ?
		 order by r.created_at asc`, eventID).Scan(&rows).Error
	return rows, err
}

func (r *RegistrationRepository) AttendanceRoster(ctx context.Context, eventID uuid.UUID) ([]model.AttendanceRow, error) {
	var rows []model.AttendanceRow
	err := conn(ctx, r.db).Raw(`
		select r.user_id, u.full_name, a.result
		  from registrations r
		  join users u on u.id = r.user_id
		  left join attendance a on a.event_id = r.event_id and a.user_id = r.user_id
		 where r.event_id = ? and r.status = 'confirmed' and not r.as_leader
		 order by r.created_at asc`, eventID).Scan(&rows).Error
	return rows, err
}

func (r *RegistrationRepository) Attendance(ctx context.Context, eventID, userID uuid.UUID) (*model.Attendance, error) {
	var a model.Attendance
	err := conn(ctx, r.db).First(&a, "event_id = ? and user_id = ?", eventID, userID).Error
	return &a, translate(err)
}

func (r *RegistrationRepository) UpsertAttendance(ctx context.Context, a *model.Attendance) error {
	a.MarkedAt = time.Now().UTC()
	return conn(ctx, r.db).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "event_id"}, {Name: "user_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"result", "marked_by", "marked_at"}),
	}).Create(a).Error
}

func (r *RegistrationRepository) DeleteAttendance(ctx context.Context, eventID, userID uuid.UUID) error {
	return conn(ctx, r.db).Delete(&model.Attendance{}, "event_id = ? and user_id = ?", eventID, userID).Error
}

func (r *RegistrationRepository) ArrivedUsers(ctx context.Context, eventID uuid.UUID) ([]uuid.UUID, error) {
	var ids []uuid.UUID
	err := conn(ctx, r.db).Model(&model.Attendance{}).
		Where("event_id = ? and result = ?", eventID, model.AttendanceArrived).Pluck("user_id", &ids).Error
	return ids, err
}

func (r *RegistrationRepository) AddExcuse(ctx context.Context, e *model.StrikeExcuse) error {
	e.ExcusedAt = time.Now().UTC()
	return conn(ctx, r.db).Clauses(clause.OnConflict{DoNothing: true}).Create(e).Error
}

func (r *RegistrationRepository) RemoveExcuse(ctx context.Context, eventID, userID uuid.UUID, kind string) error {
	return conn(ctx, r.db).Delete(&model.StrikeExcuse{}, "event_id = ? and user_id = ? and kind = ?",
		eventID, userID, kind).Error
}

func (r *RegistrationRepository) Excuses(ctx context.Context, eventID uuid.UUID) ([]model.StrikeExcuse, error) {
	var rows []model.StrikeExcuse
	err := conn(ctx, r.db).Where("event_id = ?", eventID).Find(&rows).Error
	return rows, err
}

// StrikeRows - действующие отметки в организации. Перенос strike_rows():
// отметка - пара «событие, человек, вид», вес берётся из настроек, а живёт
// она столько состоявшихся событий организации, сколько сказано в настройках.
// userIDs == nil - по всей организации.
func (r *RegistrationRepository) StrikeRows(ctx context.Context, orgID uuid.UUID, userIDs []uuid.UUID) ([]model.StrikeRow, error) {
	var rows []model.StrikeRow
	filterAll := userIDs == nil
	if userIDs == nil {
		userIDs = []uuid.UUID{uuid.Nil}
	}
	err := conn(ctx, r.db).Raw(`
		with s as (select * from organization_settings where organization_id = @org),
		offenses as (
		  select distinct r.user_id, r.event_id, 'late_cancel'::text as kind
		    from registrations r join events e on e.id = r.event_id
		   where e.organization_id = @org and r.status = 'cancelled'
		     and r.was_late_cancel and not r.cancelled_by_leader and e.status <> 'cancelled'
		  union
		  select a.user_id, a.event_id, 'no_show'::text
		    from attendance a join events e on e.id = a.event_id
		   where e.organization_id = @org and a.result = 'no_show' and e.status <> 'cancelled'
		),
		counted as (
		  select o.user_id, o.event_id, o.kind,
		         coalesce(e.route_name, e.title) as event_title,
		         e.slug as event_slug,
		         e.starts_at as event_starts,
		         case o.kind when 'late_cancel' then s.late_cancel_weight else s.no_show_weight end as weight,
		         s.strike_lifetime_hikes - (
		           select count(*)::int from events later
		            where later.organization_id = @org
		              and later.status in ('published', 'completed')
		              and later.starts_at > e.starts_at and later.starts_at <= now()) as remaining,
		         s.restriction_threshold as threshold
		    from offenses o
		    join events e on e.id = o.event_id
		   cross join s
		   where s.strikes_counted_from is not null
		     and e.starts_at >= s.strikes_counted_from
		     and (@all or o.user_id in @users)
		     and not exists (select 1 from strike_excuses x
		                      where x.event_id = o.event_id and x.user_id = o.user_id and x.kind = o.kind))
		select * from counted where remaining > 0 and weight > 0 order by event_starts desc`,
		map[string]any{"org": orgID, "all": filterAll, "users": userIDs}).Scan(&rows).Error
	return rows, err
}

func (r *RegistrationRepository) ChatRoster(ctx context.Context, eventID uuid.UUID) ([]model.RosterRow, error) {
	var rows []model.RosterRow
	err := conn(ctx, r.db).Raw(`
		select r.*, u.full_name, u.phone
		  from registrations r join users u on u.id = r.user_id
		 where r.event_id = ?`, eventID).Scan(&rows).Error
	return rows, err
}

func (r *RegistrationRepository) SetChatStatus(ctx context.Context, eventID, userID uuid.UUID, status *string) error {
	var at *time.Time
	if status != nil {
		now := time.Now().UTC()
		at = &now
	}
	res := conn(ctx, r.db).Model(&model.Registration{}).Where("event_id = ? and user_id = ?", eventID, userID).
		Updates(map[string]any{"chat_status": status, "chat_status_at": at})
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

type GearRepository struct {
	db *gorm.DB
}

func NewGearRepository(db *gorm.DB) *GearRepository {
	return &GearRepository{db: db}
}

// CopyTemplate даёт новой организации свой список снаряжения из шаблона.
func (r *GearRepository) CopyTemplate(ctx context.Context, orgID uuid.UUID) error {
	return conn(ctx, r.db).Exec(`
		insert into gear_items (organization_id, slug, name, category, min_hike_category, sort_order)
		select ?, slug, name, category, min_hike_category, sort_order
		  from gear_items where organization_id is null`, orgID).Error
}

func (r *GearRepository) Items(ctx context.Context, orgID uuid.UUID) ([]model.GearItem, error) {
	var items []model.GearItem
	err := conn(ctx, r.db).Where("organization_id = ?", orgID).Order("sort_order asc").Find(&items).Error
	return items, err
}

func (r *GearRepository) FindItem(ctx context.Context, id uuid.UUID) (*model.GearItem, error) {
	var item model.GearItem
	err := conn(ctx, r.db).First(&item, "id = ?", id).Error
	return &item, translate(err)
}

func (r *GearRepository) Owned(ctx context.Context, userIDs []uuid.UUID) ([]model.UserGear, error) {
	var rows []model.UserGear
	if len(userIDs) == 0 {
		return rows, nil
	}
	err := conn(ctx, r.db).Where("user_id in ?", userIDs).Find(&rows).Error
	return rows, err
}

func (r *GearRepository) Set(ctx context.Context, g *model.UserGear) error {
	g.UpdatedAt = time.Now().UTC()
	return conn(ctx, r.db).Clauses(clause.OnConflict{
		Columns:   []clause.Column{{Name: "user_id"}, {Name: "gear_id"}},
		DoUpdates: clause.AssignmentColumns([]string{"ownership", "updated_at"}),
	}).Create(g).Error
}
