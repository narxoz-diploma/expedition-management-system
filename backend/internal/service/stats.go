package service

import (
	"context"
	"time"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
)

// DashboardPeriods - за сколько месяцев можно смотреть статистику; 0 - за всё время.
var DashboardPeriods = map[int]bool{3: true, 6: true, 12: true, 0: true}

const defaultDashboardMonths = 12

type StatsService struct {
	stats StatsRepository
	now   func() time.Time
}

func NewStatsService(stats StatsRepository) *StatsService {
	return &StatsService{stats: stats, now: systemClock}
}

// Dashboard - статистика проведённых событий для лидеров и админов
// организации. Период считается целыми месяцами по поясу организации, чтобы
// столбики графика не начинались с половины месяца.
func (s *StatsService) Dashboard(ctx context.Context, access OrgAccess, months int) (*model.Dashboard, int, error) {
	if err := access.RequireStaff(); err != nil {
		return nil, 0, err
	}
	if !DashboardPeriods[months] {
		months = defaultDashboardMonths
	}
	loc := orgLocation(access.Org)
	now := s.now().In(loc)
	from := time.Unix(0, 0).UTC()
	if months > 0 {
		from = monthStart(now).AddDate(0, -(months - 1), 0)
	}

	dashboard, err := s.stats.Dashboard(ctx, access.Org.ID, from, now)
	if err != nil {
		return nil, 0, internal(err)
	}
	first := from
	if months == 0 && len(dashboard.Months) > 0 {
		if t, err := time.ParseInLocation("2006-01", dashboard.Months[0].Month, loc); err == nil {
			first = t
		}
	}
	if months > 0 || len(dashboard.Months) > 0 {
		dashboard.Months = fillMonths(dashboard.Months, first, now)
	}
	return dashboard, months, nil
}

// fillMonths добавляет месяцы без событий: на графике пустой месяц должен
// быть виден нулём, а не пропадать между соседями.
func fillMonths(rows []model.MonthStat, from, to time.Time) []model.MonthStat {
	byMonth := make(map[string]model.MonthStat, len(rows))
	for _, row := range rows {
		byMonth[row.Month] = row
	}
	var out []model.MonthStat
	for m := monthStart(from); !m.After(to); m = m.AddDate(0, 1, 0) {
		key := m.Format("2006-01")
		row, ok := byMonth[key]
		if !ok {
			row = model.MonthStat{Month: key}
		}
		out = append(out, row)
	}
	return out
}

func monthStart(t time.Time) time.Time {
	return time.Date(t.Year(), t.Month(), 1, 0, 0, 0, 0, t.Location())
}

func orgLocation(org *model.Organization) *time.Location {
	if org != nil {
		if loc, err := time.LoadLocation(org.Timezone); err == nil {
			return loc
		}
	}
	return time.UTC
}
