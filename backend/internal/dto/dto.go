// Package dto - тела запросов и ответов API. Имена полей в camelCase и
// совпадают с типами фронта, чтобы маппинг там был тривиальным.
package dto

import (
	"time"

	"github.com/google/uuid"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
)

const dateLayout = "2006-01-02"

// MediaURL - адрес файла для браузера. Фронт проксирует /media на бэкэнд,
// поэтому адрес относительный и не зависит от того, где стоит хранилище.
func MediaURL(key *string) *string {
	if key == nil || *key == "" {
		return nil
	}
	url := "/media/" + *key
	return &url
}

func mediaURL(key string) string { return "/media/" + key }

type ErrorBody struct {
	Code    string            `json:"code" example:"HIKE_NOT_FOUND"`
	Message string            `json:"message" example:"Событие не найдено"`
	Fields  map[string]string `json:"fields,omitempty"`
}

type ErrorResponse struct {
	Error ErrorBody `json:"error"`
}

// Конкретные страницы для Swagger: генератор не разбирает обобщённые типы.
type OrganizationPage struct {
	Items  []OrganizationDTO `json:"items"`
	Total  int64             `json:"total"`
	Limit  int               `json:"limit"`
	Offset int               `json:"offset"`
}

type EventPage struct {
	Items  []EventDTO `json:"items"`
	Total  int64      `json:"total"`
	Limit  int        `json:"limit"`
	Offset int        `json:"offset"`
}

type AdminUserPage struct {
	Items  []AdminUserDTO `json:"items"`
	Total  int64          `json:"total"`
	Limit  int            `json:"limit"`
	Offset int            `json:"offset"`
}

type OKResponse struct {
	OK bool `json:"ok" example:"true"`
}

// ---------- auth ----------

type RegisterRequest struct {
	Email    string `json:"email" binding:"required" example:"aigerim@example.com"`
	Password string `json:"password" binding:"required" example:"mountain-2026"`
	FullName string `json:"fullName" binding:"required" example:"Айгерим Сапарова"`
}

type LoginRequest struct {
	Email    string `json:"email" binding:"required" example:"aigerim@example.com"`
	Password string `json:"password" binding:"required" example:"mountain-2026"`
}

type RefreshRequest struct {
	RefreshToken string `json:"refreshToken" binding:"required"`
}

type ChangePasswordRequest struct {
	CurrentPassword string `json:"currentPassword" binding:"required"`
	NewPassword     string `json:"newPassword" binding:"required"`
}

type TokensResponse struct {
	AccessToken      string    `json:"accessToken"`
	AccessExpiresAt  time.Time `json:"accessExpiresAt"`
	RefreshToken     string    `json:"refreshToken"`
	RefreshExpiresAt time.Time `json:"refreshExpiresAt"`
	User             UserBrief `json:"user"`
}

type UserBrief struct {
	ID           uuid.UUID `json:"id"`
	Email        string    `json:"email"`
	FullName     string    `json:"fullName"`
	PlatformRole string    `json:"platformRole" example:"user"`
}

func NewUserBrief(u *model.User) UserBrief {
	return UserBrief{ID: u.ID, Email: u.Email, FullName: u.FullName, PlatformRole: u.PlatformRole}
}

// ---------- me ----------

type EmergencyContactDTO struct {
	ID       uuid.UUID `json:"id"`
	FullName string    `json:"fullName"`
	Phone    string    `json:"phone"`
	Relation *string   `json:"relation"`
	IsParent bool      `json:"isParent"`
}

type MembershipDTO struct {
	OrganizationID uuid.UUID  `json:"organizationId"`
	Role           string     `json:"role" example:"participant"`
	Status         string     `json:"status" example:"member"`
	Banned         bool       `json:"banned"`
	JoinedAt       *time.Time `json:"joinedAt"`
	ClubTitle      *string    `json:"clubTitle"`
}

func NewMembership(m *model.OrganizationMember) *MembershipDTO {
	if m == nil {
		return nil
	}
	return &MembershipDTO{
		OrganizationID: m.OrganizationID, Role: m.Role, Status: m.Status,
		Banned: m.BannedAt != nil, JoinedAt: m.JoinedAt, ClubTitle: m.ClubTitle,
	}
}

type MeResponse struct {
	ID                uuid.UUID             `json:"id"`
	Email             string                `json:"email"`
	FullName          string                `json:"fullName"`
	PlatformRole      string                `json:"platformRole"`
	AvatarURL         *string               `json:"avatarUrl"`
	Phone             *string               `json:"phone"`
	BirthDate         *string               `json:"birthDate" example:"2005-04-12"`
	Occupation        *string               `json:"occupation"`
	Institution       *string               `json:"institution"`
	StudyYear         *int16                `json:"studyYear"`
	VisitedPlaces     *string               `json:"visitedPlaces"`
	FitnessLevel      *int16                `json:"fitnessLevel"`
	ConsentAt         *time.Time            `json:"consentAt"`
	Bio               *string               `json:"bio"`
	Instagram         *string               `json:"instagram"`
	ProfileComplete   bool                  `json:"profileComplete"`
	EmergencyContacts []EmergencyContactDTO `json:"emergencyContacts"`
	Membership        *MembershipDTO        `json:"membership"`
}

func FormatDate(t *time.Time) *string {
	if t == nil {
		return nil
	}
	s := t.Format(dateLayout)
	return &s
}

func ParseDate(s *string) (*time.Time, bool) {
	if s == nil || *s == "" {
		return nil, true
	}
	t, err := time.Parse(dateLayout, *s)
	if err != nil {
		return nil, false
	}
	return &t, true
}

func NewMe(u *model.User, contacts []model.EmergencyContact, member *model.OrganizationMember, complete bool) MeResponse {
	out := MeResponse{
		ID: u.ID, Email: u.Email, FullName: u.FullName, PlatformRole: u.PlatformRole,
		AvatarURL: MediaURL(u.AvatarKey), Phone: u.Phone, BirthDate: FormatDate(u.BirthDate),
		Occupation: u.Occupation, Institution: u.Institution, StudyYear: u.StudyYear, VisitedPlaces: u.VisitedPlaces, FitnessLevel: u.FitnessLevel,
		ConsentAt: u.ConsentPDAt, Bio: u.Bio, Instagram: u.Instagram, ProfileComplete: complete,
		EmergencyContacts: make([]EmergencyContactDTO, len(contacts)),
		Membership:        NewMembership(member),
	}
	for i, c := range contacts {
		out.EmergencyContacts[i] = EmergencyContactDTO{
			ID: c.ID, FullName: c.FullName, Phone: c.Phone, Relation: c.Relation, IsParent: c.IsParent,
		}
	}
	return out
}

type ProfileRequest struct {
	FullName          string  `json:"fullName" example:"Айгерим Сапарова"`
	Phone             string  `json:"phone" example:"+7 701 234 56 78"`
	BirthDate         *string `json:"birthDate" example:"2005-04-12"`
	Occupation        *string `json:"occupation" example:"student" enums:"student,schoolchild,working,other"`
	Institution       *string `json:"institution" example:"Narxoz University"`
	StudyYear         *int    `json:"studyYear" example:"2"`
	VisitedPlaces     *string `json:"visitedPlaces"`
	FitnessLevel      *int    `json:"fitnessLevel" example:"2"`
	EmergencyName     string  `json:"emergencyName" example:"Гульнара Сапарова"`
	EmergencyPhone    string  `json:"emergencyPhone" example:"+7 702 345 67 89"`
	EmergencyRelation *string `json:"emergencyRelation" example:"мама"`
	EmergencyIsParent bool    `json:"emergencyIsParent"`
}

type TeamCardRequest struct {
	Bio       string `json:"bio"`
	Instagram string `json:"instagram"`
}

type AvatarResponse struct {
	AvatarURL string `json:"avatarUrl"`
}

type MyEventDTO struct {
	Status      string   `json:"status" example:"confirmed"`
	WaitlistPos *int     `json:"waitlistPos"`
	Hike        EventDTO `json:"hike"`
}

type GearItemDTO struct {
	ID              uuid.UUID `json:"id"`
	Slug            string    `json:"slug"`
	Name            string    `json:"name"`
	Category        *string   `json:"category"`
	MinHikeCategory int16     `json:"minHikeCategory"`
}

func NewGearItems(items []model.GearItem) []GearItemDTO {
	out := make([]GearItemDTO, len(items))
	for i, it := range items {
		out[i] = GearItemDTO{ID: it.ID, Slug: it.Slug, Name: it.Name, Category: it.Category, MinHikeCategory: it.MinHikeCategory}
	}
	return out
}

type GearMarkDTO struct {
	UserID    uuid.UUID `json:"userId"`
	GearID    uuid.UUID `json:"gearId"`
	Ownership string    `json:"ownership" example:"own"`
}

func NewGearMarks(rows []model.UserGear) []GearMarkDTO {
	out := make([]GearMarkDTO, len(rows))
	for i, r := range rows {
		out[i] = GearMarkDTO{UserID: r.UserID, GearID: r.GearID, Ownership: r.Ownership}
	}
	return out
}

type GearMarkRequest struct {
	Ownership string `json:"ownership" binding:"required" example:"own"`
}
