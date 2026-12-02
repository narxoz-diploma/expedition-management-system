// Package model - сущности GORM. Повторяют таблицы из migrations один в один:
// схема меняется только миграцией, AutoMigrate здесь не используется.
package model

import (
	"time"

	"github.com/google/uuid"
)

const (
	OccupationStudent     = "student"
	OccupationSchoolchild = "schoolchild"
	OccupationWorking     = "working"
	OccupationOther       = "other"

	PlatformRoleUser  = "user"
	PlatformRoleAdmin = "admin"

	RoleParticipant = "participant"
	RoleLeader      = "leader"
	RoleAdmin       = "admin"

	StatusGuest   = "guest"
	StatusPending = "pending"
	StatusMember  = "member"

	VerifyInviteCode = "invite_code"
	VerifyPhoneMatch = "phone_match"
	VerifyFirstHike  = "first_hike"
	VerifyManual     = "manual"
	VerifyFounder    = "founder"

	EventDraft     = "draft"
	EventPublished = "published"
	EventCancelled = "cancelled"
	EventCompleted = "completed"

	RegConfirmed = "confirmed"
	RegWaitlist  = "waitlist"
	RegCancelled = "cancelled"

	AttendanceArrived    = "arrived"
	AttendanceCompleted  = "completed"
	AttendanceTurnedBack = "turned_back"
	AttendanceNoShow     = "no_show"

	StrikeLateCancel = "late_cancel"
	StrikeNoShow     = "no_show"

	ChatAdded   = "added"
	ChatInvited = "invited"

	GearOwn     = "own"
	GearWillGet = "will_get"
	GearNone    = "none"
)

type User struct {
	ID            uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Email         string
	PasswordHash  string
	PlatformRole  string
	FullName      string
	Phone         *string
	BirthDate     *time.Time `gorm:"type:date"`
	Occupation    *string
	Institution   *string
	StudyYear     *int16
	AvatarKey     *string
	Bio           *string
	Instagram     *string
	VisitedPlaces *string
	FitnessLevel  *int16
	ConsentPDAt   *time.Time `gorm:"column:consent_pd_at"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
}

type RefreshToken struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID
	TokenHash string
	ExpiresAt time.Time
	RevokedAt *time.Time
	CreatedAt time.Time
}

type EmergencyContact struct {
	ID        uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	UserID    uuid.UUID
	FullName  string
	Phone     string
	Relation  *string
	IsParent  bool
	CreatedAt time.Time
}

type Organization struct {
	ID          uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	Slug        string
	Name        string
	Description *string
	City        *string
	Address     *string
	Timezone    string
	CreatedBy   *uuid.UUID
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type OrganizationSettings struct {
	OrganizationID       uuid.UUID `gorm:"type:uuid;primaryKey"`
	LateCancelWeight     int
	NoShowWeight         int
	RestrictionThreshold int
	StrikeLifetimeHikes  int
	StrikesCountedFrom   *time.Time
}

func (OrganizationSettings) TableName() string { return "organization_settings" }

type OrganizationMember struct {
	OrganizationID     uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID             uuid.UUID `gorm:"type:uuid;primaryKey"`
	Role               string
	Status             string
	JoinedAt           *time.Time
	VerifiedBy         *uuid.UUID
	VerificationMethod *string
	BannedAt           *time.Time
	BanReason          *string
	ClubTitle          *string
	TeamOrder          *int
	ChatStatus         *string
	ChatStatusAt       *time.Time
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (m *OrganizationMember) IsStaff() bool {
	return m != nil && (m.Role == RoleLeader || m.Role == RoleAdmin)
}

func (m *OrganizationMember) IsAdmin() bool {
	return m != nil && m.Role == RoleAdmin
}

type InviteCode struct {
	ID             uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrganizationID uuid.UUID
	Code           string
	Label          *string
	ExpiresAt      *time.Time
	MaxUses        *int
	Uses           int
	CreatedBy      *uuid.UUID
	CreatedAt      time.Time
}

type KnownMemberPhone struct {
	OrganizationID uuid.UUID `gorm:"type:uuid;primaryKey"`
	Phone          string    `gorm:"primaryKey"`
	Note           *string
	AddedBy        *uuid.UUID
	AddedAt        time.Time
	MatchedUserID  *uuid.UUID
	MatchedAt      *time.Time
}

type WaiverForm struct {
	OrganizationID uuid.UUID `gorm:"type:uuid;primaryKey"`
	Kind           string    `gorm:"primaryKey"`
	FileKey        string
	UploadedBy     *uuid.UUID
	UpdatedAt      time.Time
}

type GearItem struct {
	ID              uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrganizationID  *uuid.UUID
	Slug            string
	Name            string
	Category        *string
	MinHikeCategory int16
	SortOrder       int
}

type UserGear struct {
	UserID    uuid.UUID `gorm:"type:uuid;primaryKey"`
	GearID    uuid.UUID `gorm:"type:uuid;primaryKey"`
	Ownership string
	UpdatedAt time.Time
}

func (UserGear) TableName() string { return "user_gear" }

type Event struct {
	ID                   uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	OrganizationID       uuid.UUID
	Slug                 string
	Type                 string
	Title                string
	RouteName            *string
	Summary              *string
	Description          *string
	Category             int16
	DistanceKm           *float64
	ElevationGainM       *int
	DurationHours        *float64
	StartsAt             time.Time
	MeetingPoint         *string
	MeetingPointURL      *string `gorm:"column:meeting_point_url"`
	RegistrationOpensAt  *time.Time
	RegistrationClosesAt *time.Time
	RouteLat             *float64
	RouteLon             *float64
	RouteAltitudeM       *int
	Capacity             int
	OpenToNewcomers      bool
	CostAmount           *int
	CostNote             *string
	Status               string
	LeaderID             uuid.UUID
	CancelledReason      *string
	CreatedAt            time.Time
	UpdatedAt            time.Time
}

// CancellationCutoff - рубеж отмены. После него отмена считается поздней,
// а очередь перестаёт двигаться сама. Равен закрытию записи; если его нет -
// сутки до выхода (cancellation_cutoff в Step Up).
func (e *Event) CancellationCutoff() time.Time {
	if e.RegistrationClosesAt != nil {
		return *e.RegistrationClosesAt
	}
	return e.StartsAt.Add(-24 * time.Hour)
}

type EventLeader struct {
	EventID uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID  uuid.UUID `gorm:"type:uuid;primaryKey"`
	AddedBy *uuid.UUID
	AddedAt time.Time
}

type Registration struct {
	ID                uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EventID           uuid.UUID
	UserID            uuid.UUID
	Status            string
	WaitlistPos       *int
	ManualOverride    bool
	AsLeader          bool
	Note              *string
	CreatedAt         time.Time
	PromotedAt        *time.Time
	CancelledAt       *time.Time
	WasLateCancel     bool
	CancelledByLeader bool
	ChatStatus        *string
	ChatStatusAt      *time.Time
}

type Attendance struct {
	ID       uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EventID  uuid.UUID
	UserID   uuid.UUID
	Result   string
	MarkedBy *uuid.UUID
	MarkedAt time.Time
}

func (Attendance) TableName() string { return "attendance" }

type StrikeExcuse struct {
	EventID   uuid.UUID `gorm:"type:uuid;primaryKey"`
	UserID    uuid.UUID `gorm:"type:uuid;primaryKey"`
	Kind      string    `gorm:"primaryKey"`
	ExcusedBy *uuid.UUID
	ExcusedAt time.Time
}

type EventPhoto struct {
	ID         uuid.UUID `gorm:"type:uuid;primaryKey;default:gen_random_uuid()"`
	EventID    uuid.UUID
	FileKey    string
	ThumbKey   string
	SortOrder  int
	Featured   bool
	UploadedBy *uuid.UUID
	CreatedAt  time.Time
}
