package repository

import (
	"context"
	"time"

	"github.com/google/uuid"
	"gorm.io/gorm"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
)

type StatsRepository struct {
	db *gorm.DB
}

func NewStatsRepository(db *gorm.DB) *StatsRepository {
	return &StatsRepository{db: db}
}

// Проведённое событие - завершённое или опубликованное, чей выход уже прошёл:
// так же считает лендинг, а лидер не обязан закрывать каждое событие руками.
// Участник - подтверждённая запись не лидера.
const dashboardScope = `
with held as (
  select e.* from events e
   where e.organization_id = @org
     and (e.status = 'completed' or (e.status = 'published' and e.starts_at < @now))
     and e.starts_at >= @from
),
conf as (
  select r.* from registrations r join held e on e.id = r.event_id
   where r.status = 'confirmed' and not r.as_leader
)
`

func (r *StatsRepository) Dashboard(ctx context.Context, orgID uuid.UUID, from, now time.Time) (*model.Dashboard, error) {
	args := map[string]any{"org": orgID, "from": from, "now": now}
	db := conn(ctx, r.db)
	var d model.Dashboard

	queries := []struct {
		sql  string
		dest any
	}{
		{`select
		    (select count(*) from held) as events_held,
		    (select count(*) from events where organization_id = @org and status = 'cancelled'
		        and starts_at >= @from and starts_at < @now) as events_cancelled,
		    (select count(*) from conf) as participations,
		    (select count(distinct user_id) from conf) as unique_participants,
		    (select count(*) from organization_members where organization_id = @org
		        and status = 'member' and joined_at >= @from and joined_at < @now) as new_members,
		    (select count(*) from registrations r join held e on e.id = r.event_id
		      where r.status = 'cancelled' and r.was_late_cancel and not r.cancelled_by_leader) as late_cancels,
		    (select coalesce(sum(distance_km), 0) from held) as distance_km,
		    (select coalesce(sum(elevation_gain_m), 0) from held) as elevation_m,
		    (select coalesce(sum(e.distance_km), 0) from attendance a join held e on e.id = a.event_id
		      where a.result = 'completed') as person_km,
		    (select coalesce(round(avg(least(
		        (select count(*) from conf c where c.event_id = e.id)::numeric / e.capacity, 1)) * 100), 0)
		       from held e) as fill_percent`, &d.Totals},
		{`select coalesce(a.result, 'unmarked') as result, count(*) as count
		    from conf c left join attendance a on a.event_id = c.event_id and a.user_id = c.user_id
		   group by 1`, &d.Outcomes},
		{`select to_char(date_trunc('month', e.starts_at at time zone o.timezone), 'YYYY-MM') as month,
		         count(distinct e.id) as events, count(c.id) as participants
		    from held e join organizations o on o.id = e.organization_id
		    left join conf c on c.event_id = e.id
		   group by 1 order by 1`, &d.Months},
		{`select category, count(*) as events from held group by 1 order by 1`, &d.Categories},
		{`select coalesce(e.route_name, e.title) as route, count(distinct e.id) as events, count(c.id) as participants
		    from held e left join conf c on c.event_id = e.id
		   group by 1 order by 2 desc, 3 desc limit 6`, &d.Routes},
		{`select u.full_name, count(*) as count
		    from attendance a join held e on e.id = a.event_id join users u on u.id = a.user_id
		   where a.result = 'completed'
		   group by u.id, u.full_name order by 2 desc, 1 limit 8`, &d.TopParticipants},
		{`select u.full_name, count(*) as count
		    from event_leaders l join held e on e.id = l.event_id join users u on u.id = l.user_id
		   group by u.id, u.full_name order by 2 desc, 1 limit 8`, &d.Leaders},
		{`select e.title, e.slug, e.starts_at, e.category, e.capacity,
		         (select count(*) from conf c where c.event_id = e.id) as confirmed,
		         (select count(*) from attendance a where a.event_id = e.id and a.result = 'completed') as completed,
		         (select count(*) from attendance a where a.event_id = e.id and a.result = 'no_show') as no_shows,
		         (select count(*) from attendance a where a.event_id = e.id and a.result = 'turned_back') as turned_back
		    from held e order by e.starts_at desc limit 8`, &d.Recent},
	}
	for _, q := range queries {
		if err := db.Raw(dashboardScope+q.sql, args).Scan(q.dest).Error; err != nil {
			return nil, err
		}
	}
	return &d, nil
}
