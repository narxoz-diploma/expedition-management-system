package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
)

type OrganizationDTO struct {
	ID             uuid.UUID `json:"id"`
	Slug           string    `json:"slug" example:"step-up"`
	Name           string    `json:"name" example:"Step Up"`
	Description    *string   `json:"description"`
	City           *string   `json:"city" example:"Алматы"`
	Address        *string   `json:"address" example:"Курмангазы 155а"`
	Timezone       string    `json:"timezone" example:"Asia/Almaty"`
	MembersCount   int       `json:"membersCount"`
	UpcomingEvents int       `json:"upcomingEvents"`
	CreatedAt      time.Time `json:"createdAt"`
}

func NewOrganization(o *model.Organization) OrganizationDTO {
	return OrganizationDTO{
		ID: o.ID, Slug: o.Slug, Name: o.Name, Description: o.Description, City: o.City, Address: o.Address,
		Timezone: o.Timezone, CreatedAt: o.CreatedAt,
	}
}

func NewOrganizations(views []model.OrganizationView) []OrganizationDTO {
	out := make([]OrganizationDTO, len(views))
	for i, v := range views {
		out[i] = NewOrganization(&v.Organization)
		out[i].MembersCount, out[i].UpcomingEvents = v.MembersCount, v.UpcomingEvents
	}
	return out
}

type OrganizationRequest struct {
	Name        string  `json:"name" example:"Tau Trek"`
	Slug        string  `json:"slug" example:"tau-trek"`
	Description *string `json:"description"`
	City        *string `json:"city" example:"Алматы"`
	Address     *string `json:"address" example:"Талалихина 8/2"`
}

type StatsDTO struct {
	HikesCompleted  int `json:"hikesCompleted"`
	MembersCount    int `json:"membersCount"`
	TotalElevationM int `json:"totalElevationM"`
	RoutesCount     int `json:"routesCount"`
}

type TeamMemberDTO struct {
	ID        uuid.UUID   `json:"id"`
	FullName  string      `json:"fullName"`
	AvatarURL *string     `json:"avatarUrl"`
	Bio       *string     `json:"bio"`
	ClubTitle *string     `json:"clubTitle"`
	Instagram *string     `json:"instagram"`
	Role      string      `json:"role"`
	TeamOrder *int        `json:"teamOrder"`
	EventIDs  []uuid.UUID `json:"eventIds"`
}

func NewTeamMember(m model.MemberView, eventIDs []uuid.UUID) TeamMemberDTO {
	if eventIDs == nil {
		eventIDs = []uuid.UUID{}
	}
	return TeamMemberDTO{
		ID: m.UserID, FullName: m.FullName, AvatarURL: MediaURL(m.AvatarKey), Bio: m.Bio,
		ClubTitle: m.ClubTitle, Instagram: m.Instagram, Role: m.Role, TeamOrder: m.TeamOrder, EventIDs: eventIDs,
	}
}

type StrikeSettingsDTO struct {
	LateCancelWeight     int        `json:"lateCancelWeight" example:"1"`
	NoShowWeight         int        `json:"noShowWeight" example:"2"`
	RestrictionThreshold int        `json:"restrictionThreshold" example:"2"`
	StrikeLifetimeHikes  int        `json:"strikeLifetimeHikes" example:"2"`
	Active               bool       `json:"active"`
	CountedFrom          *time.Time `json:"countedFrom"`
}

func NewStrikeSettings(s *model.OrganizationSettings) StrikeSettingsDTO {
	return StrikeSettingsDTO{
		LateCancelWeight: s.LateCancelWeight, NoShowWeight: s.NoShowWeight,
		RestrictionThreshold: s.RestrictionThreshold, StrikeLifetimeHikes: s.StrikeLifetimeHikes,
		Active: s.StrikesCountedFrom != nil, CountedFrom: s.StrikesCountedFrom,
	}
}

type MemberDTO struct {
	UserID      uuid.UUID  `json:"id"`
	FullName    string     `json:"fullName"`
	Phone       *string    `json:"phone"`
	Occupation  *string    `json:"occupation"`
	Institution *string    `json:"institution"`
	StudyYear   *int16     `json:"studyYear"`
	Role        string     `json:"role"`
	Status      string     `json:"membershipStatus"`
	Banned      bool       `json:"banned"`
	CreatedAt   time.Time  `json:"createdAt"`
	JoinedAt    *time.Time `json:"joinedAt"`
}

func NewMembers(rows []model.MemberView) []MemberDTO {
	out := make([]MemberDTO, len(rows))
	for i, m := range rows {
		out[i] = MemberDTO{
			UserID: m.UserID, FullName: m.FullName, Phone: m.Phone, Occupation: m.Occupation, Institution: m.Institution, StudyYear: m.StudyYear,
			Role: m.Role, Status: m.Status, Banned: m.BannedAt != nil, CreatedAt: m.CreatedAt, JoinedAt: m.JoinedAt,
		}
	}
	return out
}

type DirectoryPersonDTO struct {
	ID             uuid.UUID  `json:"id"`
	FullName       string     `json:"fullName"`
	Role           string     `json:"role"`
	Status         string     `json:"membershipStatus"`
	Occupation     *string    `json:"occupation"`
	Institution    *string    `json:"institution"`
	StudyYear      *int16     `json:"studyYear"`
	Phone          *string    `json:"phone"`
	FitnessLevel   *int16     `json:"fitnessLevel"`
	VisitedPlaces  *string    `json:"visitedPlaces"`
	NoShowCount    int        `json:"noShowCount"`
	ChatStatus     *string    `json:"chatStatus"`
	HikesCompleted int        `json:"hikesCompleted"`
	HikesLed       int        `json:"hikesLed"`
	LastHikeAt     *time.Time `json:"lastHikeAt"`
	Banned         bool       `json:"banned"`
}

type DirectoryResponse struct {
	People    []DirectoryPersonDTO `json:"people"`
	Truncated bool                 `json:"truncated"`
}

func NewDirectory(rows []model.DirectoryRow, truncated bool) DirectoryResponse {
	people := make([]DirectoryPersonDTO, len(rows))
	for i, r := range rows {
		people[i] = DirectoryPersonDTO{
			ID: r.UserID, FullName: r.FullName, Role: r.Role, Status: r.Status, Occupation: r.Occupation, Institution: r.Institution, StudyYear: r.StudyYear,
			Phone: r.Phone, FitnessLevel: r.FitnessLevel, VisitedPlaces: r.VisitedPlaces,
			NoShowCount: r.NoShowCount, ChatStatus: r.ChatStatus, HikesCompleted: r.HikesCompleted,
			HikesLed: r.HikesLed, LastHikeAt: r.LastHikeAt, Banned: r.BannedAt != nil,
		}
	}
	return DirectoryResponse{People: people, Truncated: truncated}
}

type StaleDTO struct {
	ID                  uuid.UUID  `json:"id"`
	FullName            string     `json:"fullName"`
	MembershipStatus    string     `json:"membershipStatus"`
	CreatedAt           time.Time  `json:"createdAt"`
	LastHikeAt          *time.Time `json:"lastHikeAt"`
	HasEmergencyContact bool       `json:"hasEmergencyContact"`
}

func NewStale(rows []model.StaleRow) []StaleDTO {
	out := make([]StaleDTO, len(rows))
	for i, r := range rows {
		out[i] = StaleDTO{ID: r.UserID, FullName: r.FullName, MembershipStatus: r.Status, CreatedAt: r.CreatedAt,
			LastHikeAt: r.LastHikeAt, HasEmergencyContact: r.HasEmergencyContact}
	}
	return out
}

type StatusRequest struct {
	Status string `json:"status" binding:"required" example:"member"`
}

type RoleRequest struct {
	Role string `json:"role" binding:"required" example:"leader"`
}

type MemberTeamCardRequest struct {
	ClubTitle *string `json:"clubTitle"`
	TeamOrder *int    `json:"teamOrder"`
}

type BanRequest struct {
	Reason string `json:"reason"`
}

type CodeRequest struct {
	Code string `json:"code" binding:"required" example:"STEPUP-AUTUMN"`
}

type MembershipStatusResponse struct {
	Status string `json:"status" example:"member"`
}

type InviteCodeDTO struct {
	ID        uuid.UUID  `json:"id"`
	Code      string     `json:"code"`
	Label     *string    `json:"label"`
	ExpiresAt *time.Time `json:"expiresAt"`
	MaxUses   *int       `json:"maxUses"`
	Uses      int        `json:"uses"`
}

func NewInviteCodes(codes []model.InviteCode) []InviteCodeDTO {
	out := make([]InviteCodeDTO, len(codes))
	for i, c := range codes {
		out[i] = InviteCodeDTO{ID: c.ID, Code: c.Code, Label: c.Label, ExpiresAt: c.ExpiresAt, MaxUses: c.MaxUses, Uses: c.Uses}
	}
	return out
}

type InviteCodeRequest struct {
	Code      string     `json:"code" binding:"required" example:"STEPUP-AUTUMN"`
	Label     string     `json:"label" example:"Осенний набор"`
	ExpiresAt *time.Time `json:"expiresAt"`
	MaxUses   *int       `json:"maxUses"`
}

type KnownPhoneDTO struct {
	Phone   string    `json:"phone"`
	Note    *string   `json:"note"`
	Matched bool      `json:"matched"`
	AddedAt time.Time `json:"addedAt"`
}

func NewKnownPhones(rows []model.KnownMemberPhone) []KnownPhoneDTO {
	out := make([]KnownPhoneDTO, len(rows))
	for i, r := range rows {
		out[i] = KnownPhoneDTO{Phone: r.Phone, Note: r.Note, Matched: r.MatchedUserID != nil, AddedAt: r.AddedAt}
	}
	return out
}

type PhoneImportRequest struct {
	Phones string `json:"phones" binding:"required" example:"+7 701 234 56 78\n8 702 345 67 89"`
	Note   string `json:"note" example:"группа, осень 2026"`
}

type PhoneImportResponse struct {
	Added      int64    `json:"added"`
	MatchedNow int64    `json:"matchedNow"`
	Rejected   []string `json:"rejected"`
}

type WaiverFormDTO struct {
	Kind      string    `json:"kind" example:"adult"`
	URL       string    `json:"url"`
	UpdatedAt time.Time `json:"updatedAt"`
}

func NewWaiverForms(forms []model.WaiverForm) []WaiverFormDTO {
	out := make([]WaiverFormDTO, len(forms))
	for i, f := range forms {
		out[i] = WaiverFormDTO{Kind: f.Kind, URL: mediaURL(f.FileKey), UpdatedAt: f.UpdatedAt}
	}
	return out
}

type AdminUserDTO struct {
	ID            uuid.UUID `json:"id"`
	Email         string    `json:"email"`
	FullName      string    `json:"fullName"`
	PlatformRole  string    `json:"platformRole"`
	CreatedAt     time.Time `json:"createdAt"`
	Organizations int       `json:"organizations"`
}

func NewAdminUsers(items []model.UserListItem) []AdminUserDTO {
	out := make([]AdminUserDTO, len(items))
	for i, u := range items {
		out[i] = AdminUserDTO{ID: u.ID, Email: u.Email, FullName: u.FullName, PlatformRole: u.PlatformRole,
			CreatedAt: u.CreatedAt, Organizations: u.Orgs}
	}
	return out
}

type PlatformRoleRequest struct {
	Role string `json:"role" binding:"required" example:"admin"`
}
