package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
)

type EventDTO struct {
	ID                   uuid.UUID  `json:"id"`
	Slug                 string     `json:"slug" example:"kok-zhaylyau-2026-12-13"`
	OrganizationID       uuid.UUID  `json:"organizationId"`
	OrganizationSlug     string     `json:"organizationSlug" example:"step-up"`
	OrganizationName     string     `json:"organizationName" example:"Step Up"`
	Type                 string     `json:"type" example:"hike"`
	Title                string     `json:"title" example:"Кок-Жайляу"`
	RouteName            *string    `json:"routeName"`
	Summary              *string    `json:"summary"`
	Description          *string    `json:"description"`
	Category             int16      `json:"category" example:"2"`
	DistanceKm           *float64   `json:"distanceKm" example:"14.5"`
	ElevationGainM       *int       `json:"elevationGainM" example:"900"`
	DurationHours        *float64   `json:"durationHours" example:"7"`
	StartsAt             time.Time  `json:"startsAt"`
	RegistrationOpensAt  *time.Time `json:"registrationOpensAt"`
	RegistrationClosesAt *time.Time `json:"registrationClosesAt"`
	RouteLat             *float64   `json:"routeLat"`
	RouteLon             *float64   `json:"routeLon"`
	RouteAltitudeM       *int       `json:"routeAltitudeM"`
	Capacity             int        `json:"capacity" example:"25"`
	OpenToNewcomers      bool       `json:"openToNewcomers"`
	ConfirmedCount       int        `json:"confirmedCount"`
	WaitlistCount        int        `json:"waitlistCount"`
	LeaderCount          int        `json:"leaderCount"`
	CostAmount           *int       `json:"costAmount"`
	CostNote             *string    `json:"costNote"`
	CoverURL             *string    `json:"coverUrl"`
	CoverThumbURL        *string    `json:"coverThumbUrl"`
	Status               string     `json:"status" example:"published"`
	LeaderID             uuid.UUID  `json:"leaderId"`
	CancelledReason      *string    `json:"cancelledReason"`
}

func NewEvent(v model.EventView) EventDTO {
	e := v.Event
	return EventDTO{
		ID: e.ID, Slug: e.Slug, OrganizationID: e.OrganizationID,
		OrganizationSlug: v.OrganizationSlug, OrganizationName: v.OrganizationName,
		Type: e.Type, Title: e.Title, RouteName: e.RouteName, Summary: e.Summary, Description: e.Description,
		Category: e.Category, DistanceKm: e.DistanceKm, ElevationGainM: e.ElevationGainM,
		DurationHours: e.DurationHours, StartsAt: e.StartsAt,
		RegistrationOpensAt: e.RegistrationOpensAt, RegistrationClosesAt: e.RegistrationClosesAt,
		RouteLat: e.RouteLat, RouteLon: e.RouteLon, RouteAltitudeM: e.RouteAltitudeM,
		Capacity: e.Capacity, OpenToNewcomers: e.OpenToNewcomers,
		ConfirmedCount: v.ConfirmedCount, WaitlistCount: v.WaitlistCount, LeaderCount: v.LeaderCount,
		CostAmount: e.CostAmount, CostNote: e.CostNote,
		CoverURL: MediaURL(v.CoverKey), CoverThumbURL: MediaURL(v.CoverThumbKey),
		Status: e.Status, LeaderID: e.LeaderID, CancelledReason: e.CancelledReason,
	}
}

func NewEvents(views []model.EventView) []EventDTO {
	out := make([]EventDTO, len(views))
	for i, v := range views {
		out[i] = NewEvent(v)
	}
	return out
}

type EventRequest struct {
	Title                string     `json:"title" example:"Кок-Жайляу"`
	Type                 string     `json:"type" example:"hike"`
	RouteName            *string    `json:"routeName"`
	Summary              *string    `json:"summary"`
	Description          *string    `json:"description"`
	Category             int        `json:"category" example:"2"`
	DistanceKm           *float64   `json:"distanceKm"`
	ElevationGainM       *int       `json:"elevationGainM"`
	DurationHours        *float64   `json:"durationHours"`
	StartsAt             time.Time  `json:"startsAt"`
	MeetingPoint         *string    `json:"meetingPoint"`
	MeetingPointURL      *string    `json:"meetingPointUrl"`
	RegistrationOpensAt  *time.Time `json:"registrationOpensAt"`
	RegistrationClosesAt *time.Time `json:"registrationClosesAt"`
	RouteLat             *float64   `json:"routeLat"`
	RouteLon             *float64   `json:"routeLon"`
	RouteAltitudeM       *int       `json:"routeAltitudeM"`
	Capacity             int        `json:"capacity" example:"25"`
	OpenToNewcomers      bool       `json:"openToNewcomers"`
	CostAmount           *int       `json:"costAmount"`
	CostNote             *string    `json:"costNote"`
}

type CreatedResponse struct {
	ID   uuid.UUID `json:"id"`
	Slug string    `json:"slug"`
}

type CancelEventRequest struct {
	Reason string `json:"reason"`
}

type MeetingPointDTO struct {
	Visible bool    `json:"visible"`
	Point   *string `json:"point"`
	URL     *string `json:"url"`
}

type RegistrationDTO struct {
	Status      string     `json:"status" example:"confirmed"`
	WaitlistPos *int       `json:"waitlistPos"`
	AsLeader    bool       `json:"asLeader"`
	SpotSince   *time.Time `json:"spotSince"`
}

func NewRegistration(r *model.Registration) *RegistrationDTO {
	if r == nil {
		return nil
	}
	since := r.CreatedAt
	if r.PromotedAt != nil {
		since = *r.PromotedAt
	}
	return &RegistrationDTO{Status: r.Status, WaitlistPos: r.WaitlistPos, AsLeader: r.AsLeader, SpotSince: &since}
}

type PlacementDTO struct {
	Status      string `json:"status" example:"waitlist"`
	WaitlistPos *int   `json:"waitlistPos" example:"3"`
}

type UserIDRequest struct {
	UserID uuid.UUID `json:"userId" binding:"required"`
}

type ChatStatusRequest struct {
	Status *string `json:"status" example:"added"`
}

type AttendanceRequest struct {
	Result string `json:"result" binding:"required" example:"completed"`
}

type CountResponse struct {
	Count int `json:"count"`
}

type ExcuseRequest struct {
	UserID  uuid.UUID `json:"userId" binding:"required"`
	Kind    string    `json:"kind" binding:"required" example:"no_show"`
	Excused bool      `json:"excused"`
}

type ExcuseDTO struct {
	UserID uuid.UUID `json:"userId"`
	Kind   string    `json:"kind"`
}

type LeaderDTO struct {
	ID          uuid.UUID `json:"id"`
	FullName    string    `json:"fullName"`
	Phone       *string   `json:"phone,omitempty"`
	AvatarURL   *string   `json:"avatarUrl"`
	Responsible bool      `json:"responsible"`
}

type RosterEntryDTO struct {
	UserID            uuid.UUID             `json:"userId"`
	FullName          string                `json:"fullName"`
	Phone             *string               `json:"phone"`
	BirthDate         *string               `json:"birthDate"`
	Occupation        *string               `json:"occupation"`
	Institution       *string               `json:"institution"`
	StudyYear         *int16                `json:"studyYear"`
	Status            string                `json:"status"`
	WaitlistPos       *int                  `json:"waitlistPos"`
	ManualOverride    bool                  `json:"manualOverride"`
	AsLeader          bool                  `json:"asLeader"`
	NoShowCount       int                   `json:"noShowCount"`
	FitnessLevel      *int16                `json:"fitnessLevel"`
	VisitedPlaces     *string               `json:"visitedPlaces"`
	CreatedAt         time.Time             `json:"createdAt"`
	PromotedAt        *time.Time            `json:"promotedAt"`
	CancelledAt       *time.Time            `json:"cancelledAt"`
	WasLateCancel     bool                  `json:"wasLateCancel"`
	CancelledByLeader bool                  `json:"cancelledByLeader"`
	ChatStatus        *string               `json:"chatStatus"`
	ChatStatusAt      *time.Time            `json:"chatStatusAt"`
	Attendance        *string               `json:"attendance"`
	EmergencyContacts []EmergencyContactDTO `json:"emergencyContacts"`
}

func NewRosterEntry(r model.RosterRow, contacts []EmergencyContactDTO) RosterEntryDTO {
	return RosterEntryDTO{
		UserID: r.UserID, FullName: r.FullName, Phone: r.Phone, BirthDate: FormatDate(r.BirthDate),
		Occupation: r.Occupation, Institution: r.Institution, StudyYear: r.StudyYear, Status: r.Status, WaitlistPos: r.WaitlistPos,
		ManualOverride: r.ManualOverride, AsLeader: r.AsLeader, NoShowCount: r.NoShowCount,
		FitnessLevel: r.FitnessLevel, VisitedPlaces: r.VisitedPlaces, CreatedAt: r.CreatedAt,
		PromotedAt: r.PromotedAt, CancelledAt: r.CancelledAt, WasLateCancel: r.WasLateCancel,
		CancelledByLeader: r.CancelledByLeader, ChatStatus: r.ChatStatus, ChatStatusAt: r.ChatStatusAt,
		Attendance: r.Attendance, EmergencyContacts: contacts,
	}
}

type RosterResponse struct {
	Entries []RosterEntryDTO `json:"entries"`
	Gear    []GearMarkDTO    `json:"gear"`
}

type AttendanceEntryDTO struct {
	UserID   uuid.UUID `json:"userId"`
	FullName string    `json:"fullName"`
	Result   *string   `json:"result"`
}

type PhotoDTO struct {
	ID       uuid.UUID `json:"id"`
	EventID  uuid.UUID `json:"eventId"`
	URL      string    `json:"url"`
	ThumbURL string    `json:"thumbUrl"`
	Featured bool      `json:"featured"`
}

func NewPhotos(photos []model.EventPhoto) []PhotoDTO {
	out := make([]PhotoDTO, len(photos))
	for i, p := range photos {
		out[i] = PhotoDTO{ID: p.ID, EventID: p.EventID, URL: mediaURL(p.FileKey), ThumbURL: mediaURL(p.ThumbKey), Featured: p.Featured}
	}
	return out
}

type PhotoOrderRequest struct {
	IDs []uuid.UUID `json:"ids" binding:"required"`
}

type FeaturedRequest struct {
	Featured bool `json:"featured"`
}

type StrikeDTO struct {
	UserID       uuid.UUID `json:"userId"`
	HikeID       uuid.UUID `json:"hikeId"`
	HikeTitle    string    `json:"hikeTitle"`
	HikeSlug     string    `json:"hikeSlug"`
	HikeStartsAt time.Time `json:"hikeStartsAt"`
	Kind         string    `json:"kind" example:"no_show"`
	Weight       int       `json:"weight"`
	Remaining    int       `json:"remaining"`
	Threshold    int       `json:"threshold"`
}

func NewStrikes(rows []model.StrikeRow) []StrikeDTO {
	out := make([]StrikeDTO, len(rows))
	for i, r := range rows {
		out[i] = StrikeDTO{
			UserID: r.UserID, HikeID: r.EventID, HikeTitle: r.EventTitle, HikeSlug: r.EventSlug,
			HikeStartsAt: r.EventStarts, Kind: r.Kind, Weight: r.Weight, Remaining: r.Remaining, Threshold: r.Threshold,
		}
	}
	return out
}
