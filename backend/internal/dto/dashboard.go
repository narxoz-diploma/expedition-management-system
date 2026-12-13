package dto

import (
	"time"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
)

type DashboardTotalsDTO struct {
	EventsHeld         int     `json:"eventsHeld"`
	EventsCancelled    int     `json:"eventsCancelled"`
	Participations     int     `json:"participations"`
	UniqueParticipants int     `json:"uniqueParticipants"`
	NewMembers         int     `json:"newMembers"`
	LateCancels        int     `json:"lateCancels"`
	DistanceKm         float64 `json:"distanceKm"`
	ElevationM         int     `json:"elevationM"`
	PersonKm           float64 `json:"personKm"`
	FillPercent        int     `json:"fillPercent"`
}

type OutcomeDTO struct {
	Result string `json:"result" example:"completed"`
	Count  int    `json:"count"`
}

type MonthStatDTO struct {
	Month        string `json:"month" example:"2026-09"`
	Events       int    `json:"events"`
	Participants int    `json:"participants"`
}

type CategoryStatDTO struct {
	Category int `json:"category"`
	Events   int `json:"events"`
}

type RouteStatDTO struct {
	Route        string `json:"route"`
	Events       int    `json:"events"`
	Participants int    `json:"participants"`
}

type PersonStatDTO struct {
	FullName string `json:"fullName"`
	Count    int    `json:"count"`
}

type EventStatDTO struct {
	Title      string    `json:"title"`
	Slug       string    `json:"slug"`
	StartsAt   time.Time `json:"startsAt"`
	Category   int       `json:"category"`
	Capacity   int       `json:"capacity"`
	Confirmed  int       `json:"confirmed"`
	Completed  int       `json:"completed"`
	NoShows    int       `json:"noShows"`
	TurnedBack int       `json:"turnedBack"`
}

type DashboardDTO struct {
	Months          int                `json:"months" example:"12"`
	Totals          DashboardTotalsDTO `json:"totals"`
	Outcomes        []OutcomeDTO       `json:"outcomes"`
	ByMonth         []MonthStatDTO     `json:"byMonth"`
	Categories      []CategoryStatDTO  `json:"categories"`
	Routes          []RouteStatDTO     `json:"routes"`
	TopParticipants []PersonStatDTO    `json:"topParticipants"`
	Leaders         []PersonStatDTO    `json:"leaders"`
	Recent          []EventStatDTO     `json:"recent"`
}

func NewDashboard(d *model.Dashboard, months int) DashboardDTO {
	return DashboardDTO{
		Months:          months,
		Totals:          DashboardTotalsDTO(d.Totals),
		Outcomes:        convert(d.Outcomes, func(o model.OutcomeStat) OutcomeDTO { return OutcomeDTO(o) }),
		ByMonth:         convert(d.Months, func(m model.MonthStat) MonthStatDTO { return MonthStatDTO(m) }),
		Categories:      convert(d.Categories, func(c model.CategoryStat) CategoryStatDTO { return CategoryStatDTO(c) }),
		Routes:          convert(d.Routes, func(r model.RouteStat) RouteStatDTO { return RouteStatDTO(r) }),
		TopParticipants: convert(d.TopParticipants, func(p model.PersonStat) PersonStatDTO { return PersonStatDTO(p) }),
		Leaders:         convert(d.Leaders, func(p model.PersonStat) PersonStatDTO { return PersonStatDTO(p) }),
		Recent:          convert(d.Recent, func(e model.EventStat) EventStatDTO { return EventStatDTO(e) }),
	}
}

// convert отдаёт пустой массив, а не null: фронту не нужно проверять каждый список.
func convert[T, R any](items []T, f func(T) R) []R {
	out := make([]R, len(items))
	for i, item := range items {
		out[i] = f(item)
	}
	return out
}
