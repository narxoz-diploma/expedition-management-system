package model

import (
	"time"

	"github.com/google/uuid"
)

// Read-модели: строки, собранные запросом из нескольких таблиц. Не таблицы,
// поэтому GORM их не создаёт и не пишет.

type EventView struct {
	Event
	OrganizationSlug string
	OrganizationName string
	ConfirmedCount   int
	WaitlistCount    int
	LeaderCount      int
	CoverKey         *string
	CoverThumbKey    *string
}

type EventFilter struct {
	OrganizationID *uuid.UUID
	IDs            []uuid.UUID
	Query          string
	Category       *int
	Type           string
	Scope          string // upcoming | past | all
	Statuses       []string
	Sort           string // date_asc | date_desc
	Limit          int
	Offset         int
}

type MemberView struct {
	OrganizationMember
	FullName    string
	Phone       *string
	Occupation  *string
	Institution *string
	StudyYear   *int16
	AvatarKey   *string
	Bio         *string
	Instagram   *string
}

type OrganizationView struct {
	Organization
	MembersCount   int
	UpcomingEvents int
}

type OrganizationStats struct {
	HikesCompleted  int
	MembersCount    int
	TotalElevationM int
	RoutesCount     int
}

type RosterRow struct {
	Registration
	FullName      string
	Phone         *string
	BirthDate     *time.Time
	Occupation    *string
	Institution   *string
	StudyYear     *int16
	VisitedPlaces *string
	FitnessLevel  *int16
	Attendance    *string
	NoShowCount   int
}

type AttendanceRow struct {
	UserID   uuid.UUID
	FullName string
	Result   *string
}

type StrikeRow struct {
	UserID      uuid.UUID
	EventID     uuid.UUID
	EventTitle  string
	EventSlug   string
	EventStarts time.Time
	Kind        string
	Weight      int
	Remaining   int
	Threshold   int
}

type DirectoryRow struct {
	UserID         uuid.UUID
	FullName       string
	Status         string
	Role           string
	Occupation     *string
	Institution    *string
	StudyYear      *int16
	Phone          *string
	FitnessLevel   *int16
	VisitedPlaces  *string
	NoShowCount    int
	ChatStatus     *string
	HikesCompleted int
	HikesLed       int
	LastHikeAt     *time.Time
	BannedAt       *time.Time
}

type StaleRow struct {
	UserID              uuid.UUID
	FullName            string
	Status              string
	CreatedAt           time.Time
	LastHikeAt          *time.Time
	HasEmergencyContact bool
}

type MyEventRow struct {
	Status      string
	WaitlistPos *int
	EventID     uuid.UUID
}

type UserListItem struct {
	ID           uuid.UUID
	Email        string
	FullName     string
	PlatformRole string
	CreatedAt    time.Time
	Orgs         int
}
