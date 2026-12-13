package model

import "time"

// Dashboard - статистика проведённых событий организации за период.
type Dashboard struct {
	Totals          DashboardTotals
	Outcomes        []OutcomeStat
	Months          []MonthStat
	Categories      []CategoryStat
	Routes          []RouteStat
	TopParticipants []PersonStat
	Leaders         []PersonStat
	Recent          []EventStat
}

type DashboardTotals struct {
	EventsHeld         int
	EventsCancelled    int
	Participations     int
	UniqueParticipants int
	NewMembers         int
	LateCancels        int
	DistanceKm         float64
	ElevationM         int
	PersonKm           float64
	FillPercent        int
}

type OutcomeStat struct {
	Result string
	Count  int
}

type MonthStat struct {
	Month        string
	Events       int
	Participants int
}

type CategoryStat struct {
	Category int
	Events   int
}

type RouteStat struct {
	Route        string
	Events       int
	Participants int
}

type PersonStat struct {
	FullName string
	Count    int
}

type EventStat struct {
	Title      string
	Slug       string
	StartsAt   time.Time
	Category   int
	Capacity   int
	Confirmed  int
	Completed  int
	NoShows    int
	TurnedBack int
}
