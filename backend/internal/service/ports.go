// Package service - бизнес-правила. Права проверяются здесь, а не в
// хендлерах: спрятанная кнопка или пропущенный middleware не защита.
//
// Интерфейсы репозиториев объявлены тут, у потребителя: сервис описывает,
// что ему нужно от хранилища, и в тестах вместо него подставляются моки.
package service

import (
	"context"
	"io"
	"time"

	"github.com/google/uuid"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/storage"
)

//go:generate go tool mockery

type TxManager interface {
	WithinTx(ctx context.Context, fn func(ctx context.Context) error) error
}

type UserRepository interface {
	Create(ctx context.Context, user *model.User) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.User, error)
	FindByEmail(ctx context.Context, email string) (*model.User, error)
	Update(ctx context.Context, user *model.User) error
	UpdatePassword(ctx context.Context, id uuid.UUID, hash string) error
	UpdatePlatformRole(ctx context.Context, id uuid.UUID, role string) error
	UpdateAvatar(ctx context.Context, id uuid.UUID, key *string) error
	UpdateTeamCard(ctx context.Context, id uuid.UUID, bio, instagram *string) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, query string, limit, offset int) ([]model.UserListItem, int64, error)
	CountAdmins(ctx context.Context) (int64, error)
	Contacts(ctx context.Context, userID uuid.UUID) ([]model.EmergencyContact, error)
	ContactsOf(ctx context.Context, userIDs []uuid.UUID) ([]model.EmergencyContact, error)
	SaveContact(ctx context.Context, contact *model.EmergencyContact) error
	IsComplete(ctx context.Context, userID uuid.UUID) (bool, error)
}

type TokenRepository interface {
	Create(ctx context.Context, token *model.RefreshToken) error
	FindForUpdate(ctx context.Context, hash string) (*model.RefreshToken, error)
	Revoke(ctx context.Context, id uuid.UUID) error
	RevokeAll(ctx context.Context, userID uuid.UUID) error
}

type OrganizationRepository interface {
	Create(ctx context.Context, org *model.Organization) error
	FindBySlug(ctx context.Context, slug string) (*model.Organization, error)
	FindByID(ctx context.Context, id uuid.UUID) (*model.Organization, error)
	Update(ctx context.Context, org *model.Organization) error
	Delete(ctx context.Context, id uuid.UUID) error
	List(ctx context.Context, query string, limit, offset int) ([]model.OrganizationView, int64, error)
	ListForUser(ctx context.Context, userID uuid.UUID) ([]model.OrganizationView, error)
	Stats(ctx context.Context, orgID uuid.UUID) (model.OrganizationStats, error)
	CreateSettings(ctx context.Context, settings *model.OrganizationSettings) error
	Settings(ctx context.Context, orgID uuid.UUID) (*model.OrganizationSettings, error)
	UpdateSettings(ctx context.Context, settings *model.OrganizationSettings) error
	CreateInviteCode(ctx context.Context, code *model.InviteCode) error
	InviteCodes(ctx context.Context, orgID uuid.UUID) ([]model.InviteCode, error)
	FindInviteCodeForUpdate(ctx context.Context, orgID uuid.UUID, code string) (*model.InviteCode, error)
	IncrementInviteUses(ctx context.Context, id uuid.UUID) error
	AddKnownPhones(ctx context.Context, orgID uuid.UUID, phones []string, note *string, addedBy uuid.UUID) (int64, error)
	KnownPhones(ctx context.Context, orgID uuid.UUID) ([]model.KnownMemberPhone, error)
	OrgsKnowingPhone(ctx context.Context, phone string) ([]uuid.UUID, error)
	MarkPhonesMatched(ctx context.Context, orgID uuid.UUID) error
	WaiverForms(ctx context.Context, orgID uuid.UUID) ([]model.WaiverForm, error)
	SaveWaiverForm(ctx context.Context, form *model.WaiverForm) error
	DeleteWaiverForm(ctx context.Context, orgID uuid.UUID, kind string) error
}

type MemberRepository interface {
	Find(ctx context.Context, orgID, userID uuid.UUID) (*model.OrganizationMember, error)
	Ensure(ctx context.Context, orgID, userID uuid.UUID) (*model.OrganizationMember, error)
	Create(ctx context.Context, member *model.OrganizationMember) error
	Save(ctx context.Context, member *model.OrganizationMember) error
	Delete(ctx context.Context, orgID, userID uuid.UUID) error
	CountAdmins(ctx context.Context, orgID uuid.UUID) (int64, error)
	IsStaffAnywhere(ctx context.Context, userID uuid.UUID) (bool, error)
	Staff(ctx context.Context, orgID uuid.UUID) ([]model.MemberView, error)
	ByStatus(ctx context.Context, orgID uuid.UUID, statuses []string) ([]model.MemberView, error)
	Directory(ctx context.Context, orgID uuid.UUID, limit int) ([]model.DirectoryRow, error)
	Stale(ctx context.Context, orgID uuid.UUID) ([]model.StaleRow, error)
	PromoteByPhones(ctx context.Context, orgID, verifiedBy uuid.UUID) (int64, error)
	RevokeFirstHike(ctx context.Context, orgID, userID uuid.UUID) error
}

type EventRepository interface {
	Create(ctx context.Context, event *model.Event) error
	FindByID(ctx context.Context, id uuid.UUID) (*model.Event, error)
	FindForUpdate(ctx context.Context, id uuid.UUID) (*model.Event, error)
	SlugExists(ctx context.Context, slug string) (bool, error)
	Update(ctx context.Context, event *model.Event) error
	UpdateStatus(ctx context.Context, id uuid.UUID, status string, reason *string) error
	UpdateLeader(ctx context.Context, id, leaderID uuid.UUID) error
	CompleteIfStarted(ctx context.Context, id uuid.UUID) error
	Delete(ctx context.Context, id uuid.UUID) error
	View(ctx context.Context, id uuid.UUID) (*model.EventView, error)
	ViewBySlug(ctx context.Context, slug string) (*model.EventView, error)
	List(ctx context.Context, f model.EventFilter) ([]model.EventView, int64, error)
	LeadsFutureEvent(ctx context.Context, userID uuid.UUID) (bool, error)
	Leaders(ctx context.Context, eventID uuid.UUID) ([]model.MemberView, error)
	IsLeader(ctx context.Context, eventID, userID uuid.UUID) (bool, error)
	AddLeader(ctx context.Context, eventID, userID, addedBy uuid.UUID) (bool, error)
	RemoveLeader(ctx context.Context, eventID, userID uuid.UUID) (bool, error)
	LeaderEvents(ctx context.Context, orgID uuid.UUID, userIDs []uuid.UUID) (map[uuid.UUID][]uuid.UUID, error)
	Photos(ctx context.Context, eventID uuid.UUID) ([]model.EventPhoto, error)
	CountPhotos(ctx context.Context, eventID uuid.UUID) (int64, error)
	NextPhotoOrder(ctx context.Context, eventID uuid.UUID) (int, error)
	CreatePhoto(ctx context.Context, photo *model.EventPhoto) error
	FindPhoto(ctx context.Context, id uuid.UUID) (*model.EventPhoto, error)
	DeletePhoto(ctx context.Context, id uuid.UUID) error
	SetPhotoOrder(ctx context.Context, eventID uuid.UUID, ids []uuid.UUID) error
	SetPhotoFeatured(ctx context.Context, id uuid.UUID, featured bool) error
	OrgPhotos(ctx context.Context, orgID uuid.UUID, featuredOnly bool, limit int) ([]model.EventPhoto, error)
}

type RegistrationRepository interface {
	Create(ctx context.Context, reg *model.Registration) error
	Active(ctx context.Context, eventID, userID uuid.UUID) (*model.Registration, error)
	Save(ctx context.Context, reg *model.Registration) error
	CountConfirmed(ctx context.Context, eventID uuid.UUID) (int, error)
	CountNonLeader(ctx context.Context, eventID uuid.UUID) (int64, error)
	NextWaitlistPos(ctx context.Context, eventID uuid.UUID) (int, error)
	Waitlist(ctx context.Context, eventID uuid.UUID) ([]model.Registration, error)
	Resequence(ctx context.Context, eventID uuid.UUID) error
	FutureActive(ctx context.Context, userID uuid.UUID, orgID *uuid.UUID) ([]model.Registration, error)
	FutureWaitlistEvents(ctx context.Context, userID, orgID uuid.UUID) ([]uuid.UUID, error)
	Mine(ctx context.Context, userID uuid.UUID) ([]model.MyEventRow, error)
	Roster(ctx context.Context, eventID uuid.UUID) ([]model.RosterRow, error)
	AttendanceRoster(ctx context.Context, eventID uuid.UUID) ([]model.AttendanceRow, error)
	ChatRoster(ctx context.Context, eventID uuid.UUID) ([]model.RosterRow, error)
	SetChatStatus(ctx context.Context, eventID, userID uuid.UUID, status *string) error
	Attendance(ctx context.Context, eventID, userID uuid.UUID) (*model.Attendance, error)
	UpsertAttendance(ctx context.Context, a *model.Attendance) error
	DeleteAttendance(ctx context.Context, eventID, userID uuid.UUID) error
	ArrivedUsers(ctx context.Context, eventID uuid.UUID) ([]uuid.UUID, error)
	AddExcuse(ctx context.Context, e *model.StrikeExcuse) error
	RemoveExcuse(ctx context.Context, eventID, userID uuid.UUID, kind string) error
	Excuses(ctx context.Context, eventID uuid.UUID) ([]model.StrikeExcuse, error)
	StrikeRows(ctx context.Context, orgID uuid.UUID, userIDs []uuid.UUID) ([]model.StrikeRow, error)
}

type StatsRepository interface {
	Dashboard(ctx context.Context, orgID uuid.UUID, from, now time.Time) (*model.Dashboard, error)
}

type GearRepository interface {
	CopyTemplate(ctx context.Context, orgID uuid.UUID) error
	Items(ctx context.Context, orgID uuid.UUID) ([]model.GearItem, error)
	FindItem(ctx context.Context, id uuid.UUID) (*model.GearItem, error)
	Owned(ctx context.Context, userIDs []uuid.UUID) ([]model.UserGear, error)
	Set(ctx context.Context, g *model.UserGear) error
}

type FileStorage interface {
	Put(ctx context.Context, key string, body io.Reader, size int64, contentType string) error
	Get(ctx context.Context, key string) (*storage.Object, error)
	Delete(ctx context.Context, keys ...string) error
}

type TokenIssuer interface {
	IssueAccess(userID uuid.UUID, platformRole string) (string, time.Time, error)
	NewRefreshToken() (token, hash string, expires time.Time, err error)
}
