package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"
	"gorm.io/gorm/clause"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
)

type EventRepository struct {
	db *gorm.DB
}

func NewEventRepository(db *gorm.DB) *EventRepository {
	return &EventRepository{db: db}
}

func (r *EventRepository) Create(ctx context.Context, event *model.Event) error {
	return translate(conn(ctx, r.db).Create(event).Error)
}

func (r *EventRepository) FindByID(ctx context.Context, id uuid.UUID) (*model.Event, error) {
	var event model.Event
	err := conn(ctx, r.db).First(&event, "id = ?", id).Error
	return &event, translate(err)
}

// FindForUpdate блокирует строку события до конца транзакции. Это и есть
// защита от перебора мест: параллельные записи на одно событие встают в
// очередь на этой строке и считают свободные места по очереди.
func (r *EventRepository) FindForUpdate(ctx context.Context, id uuid.UUID) (*model.Event, error) {
	var event model.Event
	err := conn(ctx, r.db).Clauses(clause.Locking{Strength: "UPDATE"}).First(&event, "id = ?", id).Error
	return &event, translate(err)
}

func (r *EventRepository) SlugExists(ctx context.Context, slug string) (bool, error) {
	var n int64
	err := conn(ctx, r.db).Model(&model.Event{}).Where("slug = ?", slug).Count(&n).Error
	return n > 0, err
}

func (r *EventRepository) Update(ctx context.Context, event *model.Event) error {
	event.UpdatedAt = time.Now().UTC()
	res := conn(ctx, r.db).Model(event).Select("*").
		Omit("id", "organization_id", "slug", "status", "leader_id", "created_at", "cancelled_reason").
		Updates(event)
	if res.Error != nil {
		return translate(res.Error)
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

func (r *EventRepository) UpdateStatus(ctx context.Context, id uuid.UUID, status string, reason *string) error {
	values := map[string]any{"status": status, "updated_at": time.Now().UTC()}
	if status == model.EventCancelled {
		values["cancelled_reason"] = reason
	}
	return r.updateValues(ctx, id, values)
}

func (r *EventRepository) UpdateLeader(ctx context.Context, id, leaderID uuid.UUID) error {
	return r.updateValues(ctx, id, map[string]any{"leader_id": leaderID, "updated_at": time.Now().UTC()})
}

func (r *EventRepository) updateValues(ctx context.Context, id uuid.UUID, values map[string]any) error {
	res := conn(ctx, r.db).Model(&model.Event{}).Where("id = ?", id).Updates(values)
	if res.Error != nil {
		return res.Error
	}
	if res.RowsAffected == 0 {
		return ErrNotFound
	}
	return nil
}

// CompleteIfStarted закрывает событие, когда лидер отметил дошедших. Только
// опубликованное и уже начавшееся: отметка заранее события не закрывает.
func (r *EventRepository) CompleteIfStarted(ctx context.Context, id uuid.UUID) error {
	return conn(ctx, r.db).Model(&model.Event{}).
		Where("id = ? and status = ? and starts_at <= now()", id, model.EventPublished).
		Updates(map[string]any{"status": model.EventCompleted, "updated_at": time.Now().UTC()}).Error
}

func (r *EventRepository) Delete(ctx context.Context, id uuid.UUID) error {
	return conn(ctx, r.db).Delete(&model.Event{}, "id = ?", id).Error
}

const eventViewSelect = `e.*, o.slug as organization_slug, o.name as organization_name,
	coalesce(c.confirmed, 0) as confirmed_count,
	coalesce(c.waiting, 0) as waitlist_count,
	coalesce(c.leaders, 0) as leader_count,
	cover.file_key as cover_key, cover.thumb_key as cover_thumb_key`

func (r *EventRepository) views(ctx context.Context) *gorm.DB {
	return conn(ctx, r.db).Table("events e").
		Joins("join organizations o on o.id = e.organization_id").
		Joins(`left join lateral (
			select count(*) filter (where status = 'confirmed' and not as_leader) as confirmed,
			       count(*) filter (where status = 'waitlist' and not as_leader) as waiting,
			       count(*) filter (where status = 'confirmed' and as_leader) as leaders
			  from registrations where event_id = e.id) c on true`).
		Joins(`left join lateral (
			select file_key, thumb_key from event_photos p
			 where p.event_id = e.id order by p.sort_order, p.created_at limit 1) cover on true`)
}

func (r *EventRepository) View(ctx context.Context, id uuid.UUID) (*model.EventView, error) {
	var view model.EventView
	res := r.views(ctx).Select(eventViewSelect).Where("e.id = ?", id).Limit(1).Scan(&view)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return &view, nil
}

func (r *EventRepository) ViewBySlug(ctx context.Context, slug string) (*model.EventView, error) {
	var view model.EventView
	res := r.views(ctx).Select(eventViewSelect).Where("e.slug = ?", slug).Limit(1).Scan(&view)
	if res.Error != nil {
		return nil, res.Error
	}
	if res.RowsAffected == 0 {
		return nil, ErrNotFound
	}
	return &view, nil
}

func (r *EventRepository) List(ctx context.Context, f model.EventFilter) ([]model.EventView, int64, error) {
	q := r.views(ctx)
	if f.OrganizationID != nil {
		q = q.Where("e.organization_id = ?", *f.OrganizationID)
	}
	if f.IDs != nil {
		q = q.Where("e.id in ?", f.IDs)
	}
	if len(f.Statuses) > 0 {
		q = q.Where("e.status in ?", f.Statuses)
	}
	switch f.Scope {
	case "upcoming":
		q = q.Where("e.starts_at >= now()")
	case "past":
		q = q.Where("e.starts_at < now()")
	}
	if f.Query != "" {
		like := "%" + f.Query + "%"
		q = q.Where("(e.title ilike ? or e.route_name ilike ? or e.summary ilike ? or o.name ilike ?)",
			like, like, like, like)
	}
	if f.Category != nil {
		q = q.Where("e.category = ?", *f.Category)
	}
	if f.Type != "" {
		q = q.Where("e.type = ?", f.Type)
	}

	// Session делает цепочку переиспользуемой: без неё Count оставил бы
	// свой select в запросе, и выборка ниже вернула бы одно число.
	q = q.Session(&gorm.Session{})
	var total int64
	if err := q.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	order := "e.starts_at asc"
	if f.Sort == "date_desc" {
		order = "e.starts_at desc"
	}
	var views []model.EventView
	err := q.Select(eventViewSelect).Order(order).Limit(f.Limit).Offset(f.Offset).Scan(&views).Error
	return views, total, err
}

// LeadsFutureEvent - отвечает ли человек за будущее неотменённое событие.
// Такого нельзя удалить: группа останется без ответственного.
func (r *EventRepository) LeadsFutureEvent(ctx context.Context, userID uuid.UUID) (bool, error) {
	var n int64
	err := conn(ctx, r.db).Model(&model.Event{}).
		Where("leader_id = ? and starts_at > now() and status <> ?", userID, model.EventCancelled).
		Count(&n).Error
	return n > 0, err
}

func (r *EventRepository) Leaders(ctx context.Context, eventID uuid.UUID) ([]model.MemberView, error) {
	var rows []model.MemberView
	err := conn(ctx, r.db).Table("event_leaders l").
		Joins("join users u on u.id = l.user_id").
		Where("l.event_id = ?", eventID).
		Select("l.user_id, u.full_name, u.phone, u.avatar_key").
		Order("u.full_name asc").Scan(&rows).Error
	return rows, err
}

func (r *EventRepository) IsLeader(ctx context.Context, eventID, userID uuid.UUID) (bool, error) {
	var n int64
	err := conn(ctx, r.db).Model(&model.EventLeader{}).
		Where("event_id = ? and user_id = ?", eventID, userID).Count(&n).Error
	return n > 0, err
}

func (r *EventRepository) AddLeader(ctx context.Context, eventID, userID, addedBy uuid.UUID) (bool, error) {
	res := conn(ctx, r.db).Clauses(clause.OnConflict{DoNothing: true}).Create(&model.EventLeader{
		EventID: eventID, UserID: userID, AddedBy: &addedBy, AddedAt: time.Now().UTC(),
	})
	return res.RowsAffected > 0, res.Error
}

func (r *EventRepository) RemoveLeader(ctx context.Context, eventID, userID uuid.UUID) (bool, error) {
	res := conn(ctx, r.db).Delete(&model.EventLeader{}, "event_id = ? and user_id = ?", eventID, userID)
	return res.RowsAffected > 0, res.Error
}

// LeaderEvents - какие события ведут эти люди: из этого собирается
// карточка лидера на странице команды.
func (r *EventRepository) LeaderEvents(ctx context.Context, orgID uuid.UUID, userIDs []uuid.UUID) (map[uuid.UUID][]uuid.UUID, error) {
	out := map[uuid.UUID][]uuid.UUID{}
	if len(userIDs) == 0 {
		return out, nil
	}
	var rows []model.EventLeader
	err := conn(ctx, r.db).Table("event_leaders l").
		Joins("join events e on e.id = l.event_id").
		Where("e.organization_id = ? and l.user_id in ?", orgID, userIDs).
		Select("l.event_id, l.user_id").Scan(&rows).Error
	for _, row := range rows {
		out[row.UserID] = append(out[row.UserID], row.EventID)
	}
	return out, err
}

func (r *EventRepository) Photos(ctx context.Context, eventID uuid.UUID) ([]model.EventPhoto, error) {
	var photos []model.EventPhoto
	err := conn(ctx, r.db).Where("event_id = ?", eventID).Order("sort_order asc, created_at asc").Find(&photos).Error
	return photos, err
}

func (r *EventRepository) CountPhotos(ctx context.Context, eventID uuid.UUID) (int64, error) {
	var n int64
	err := conn(ctx, r.db).Model(&model.EventPhoto{}).Where("event_id = ?", eventID).Count(&n).Error
	return n, err
}

func (r *EventRepository) NextPhotoOrder(ctx context.Context, eventID uuid.UUID) (int, error) {
	var next int
	err := conn(ctx, r.db).Raw("select coalesce(max(sort_order), -1) + 1 from event_photos where event_id = ?", eventID).
		Scan(&next).Error
	return next, err
}

func (r *EventRepository) CreatePhoto(ctx context.Context, photo *model.EventPhoto) error {
	return conn(ctx, r.db).Create(photo).Error
}

func (r *EventRepository) FindPhoto(ctx context.Context, id uuid.UUID) (*model.EventPhoto, error) {
	var photo model.EventPhoto
	err := conn(ctx, r.db).First(&photo, "id = ?", id).Error
	return &photo, translate(err)
}

func (r *EventRepository) DeletePhoto(ctx context.Context, id uuid.UUID) error {
	return conn(ctx, r.db).Delete(&model.EventPhoto{}, "id = ?", id).Error
}

func (r *EventRepository) SetPhotoOrder(ctx context.Context, eventID uuid.UUID, ids []uuid.UUID) error {
	for i, id := range ids {
		err := conn(ctx, r.db).Model(&model.EventPhoto{}).
			Where("id = ? and event_id = ?", id, eventID).Update("sort_order", i).Error
		if err != nil {
			return err
		}
	}
	return nil
}

func (r *EventRepository) SetPhotoFeatured(ctx context.Context, id uuid.UUID, featured bool) error {
	return conn(ctx, r.db).Model(&model.EventPhoto{}).Where("id = ?", id).Update("featured", featured).Error
}

// OrgPhotos - снимки прошедших событий организации, свежие первыми.
// featuredOnly - для шапки главной, иначе - для галереи.
func (r *EventRepository) OrgPhotos(ctx context.Context, orgID uuid.UUID, featuredOnly bool, limit int) ([]model.EventPhoto, error) {
	q := conn(ctx, r.db).Table("event_photos p").
		Joins("join events e on e.id = p.event_id").
		Where("e.organization_id = ? and e.status in ? and e.starts_at < now()",
			orgID, []string{model.EventPublished, model.EventCompleted})
	if featuredOnly {
		q = q.Where("p.featured")
	}
	var photos []model.EventPhoto
	err := q.Select("p.*").Order("p.created_at desc").Limit(limit).Scan(&photos).Error
	return photos, err
}
