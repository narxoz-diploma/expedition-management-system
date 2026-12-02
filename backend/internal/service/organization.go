package service

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/textutil"
)

var orgSlugPattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]{1,48}[a-z0-9]$`)

// Адреса, которые нельзя занять: на них живут страницы самой платформы.
var reservedSlugs = map[string]bool{
	"admin": true, "api": true, "new": true, "orgs": true, "login": true, "media": true,
}

type OrganizationInput struct {
	Name        string
	Slug        string
	Description *string
	City        *string
	Address     *string
}

type StrikeSettingsInput struct {
	LateCancelWeight     int
	NoShowWeight         int
	RestrictionThreshold int
	StrikeLifetimeHikes  int
	Active               bool
}

type TeamMember struct {
	Member   model.MemberView
	EventIDs []uuid.UUID
}

type OrganizationService struct {
	orgs    OrganizationRepository
	members MemberRepository
	events  EventRepository
	gear    GearRepository
	tx      TxManager
	log     logrus.FieldLogger
	now     Clock
}

func NewOrganizationService(orgs OrganizationRepository, members MemberRepository, events EventRepository,
	gear GearRepository, tx TxManager, log logrus.FieldLogger) *OrganizationService {
	return &OrganizationService{orgs: orgs, members: members, events: events, gear: gear, tx: tx, log: log, now: systemClock}
}

// Access - организация по адресу и членство того, кто спрашивает. С этого
// начинается каждый запрос внутри организации.
func (s *OrganizationService) Access(ctx context.Context, actor *Actor, slug string) (OrgAccess, error) {
	org, err := s.orgs.FindBySlug(ctx, slug)
	if err != nil {
		return OrgAccess{}, notFoundOr(err, apperr.CodeOrgNotFound, "Организация не найдена")
	}
	access := OrgAccess{Org: org, Actor: actor}
	if actor == nil {
		return access, nil
	}
	member, err := s.members.Find(ctx, org.ID, actor.UserID)
	switch {
	case err == nil:
		access.Member = member
	case !isNotFound(err):
		return OrgAccess{}, internal(err)
	}
	return access, nil
}

func (s *OrganizationService) List(ctx context.Context, query string, limit, offset int) ([]model.OrganizationView, int64, error) {
	limit, offset = ClampPage(limit, offset, 20, 100)
	items, total, err := s.orgs.List(ctx, strings.TrimSpace(query), limit, offset)
	return items, total, internal(err)
}

func (s *OrganizationService) Mine(ctx context.Context, actor *Actor) ([]model.OrganizationView, error) {
	if err := requireActor(actor); err != nil {
		return nil, err
	}
	items, err := s.orgs.ListForUser(ctx, actor.UserID)
	return items, internal(err)
}

// Create - любой вошедший создаёт организацию и становится в ней админом.
// Всё одной транзакцией: организация без админа или без настроек не должна
// остаться ни на секунду.
func (s *OrganizationService) Create(ctx context.Context, actor *Actor, in OrganizationInput) (*model.Organization, error) {
	if err := requireActor(actor); err != nil {
		return nil, err
	}
	org, err := s.validate(in)
	if err != nil {
		return nil, err
	}
	if strings.TrimSpace(in.Slug) == "" {
		if org.Slug, err = s.freeSlug(ctx, org.Name); err != nil {
			return nil, err
		}
	}
	org.CreatedBy = &actor.UserID
	org.Timezone = "Asia/Almaty"

	err = s.tx.WithinTx(ctx, func(ctx context.Context) error {
		if err := s.orgs.Create(ctx, org); err != nil {
			if isDuplicate(err) {
				return apperr.Validation(map[string]string{"slug": "Этот адрес уже занят"})
			}
			return internal(err)
		}
		now := s.now()
		if err := s.orgs.CreateSettings(ctx, &model.OrganizationSettings{
			OrganizationID: org.ID, LateCancelWeight: 1, NoShowWeight: 2,
			RestrictionThreshold: 2, StrikeLifetimeHikes: 2, StrikesCountedFrom: &now,
		}); err != nil {
			return internal(err)
		}
		if err := s.members.Create(ctx, &model.OrganizationMember{
			OrganizationID: org.ID, UserID: actor.UserID,
			Role: model.RoleAdmin, Status: model.StatusMember,
			JoinedAt: &now, VerificationMethod: ptr(model.VerifyFounder),
			CreatedAt: now, UpdatedAt: now,
		}); err != nil {
			return internal(err)
		}
		return internal(s.gear.CopyTemplate(ctx, org.ID))
	})
	if err != nil {
		return nil, err
	}
	s.log.WithFields(logrus.Fields{"org_id": org.ID, "user_id": actor.UserID}).Info("Organization created")
	return org, nil
}

func (s *OrganizationService) Update(ctx context.Context, access OrgAccess, in OrganizationInput) (*model.Organization, error) {
	if err := access.RequireAdmin(); err != nil {
		return nil, err
	}
	in.Slug = access.Org.Slug
	updated, err := s.validate(in)
	if err != nil {
		return nil, err
	}
	org := *access.Org
	org.Name, org.Description, org.City, org.Address = updated.Name, updated.Description, updated.City, updated.Address
	if err := s.orgs.Update(ctx, &org); err != nil {
		return nil, notFoundOr(err, apperr.CodeOrgNotFound, "Организация не найдена")
	}
	s.log.WithField("org_id", org.ID).Info("Organization updated")
	return &org, nil
}

func (s *OrganizationService) Delete(ctx context.Context, access OrgAccess) error {
	if err := access.RequireAdmin(); err != nil {
		return err
	}
	if err := s.orgs.Delete(ctx, access.Org.ID); err != nil {
		return notFoundOr(err, apperr.CodeOrgNotFound, "Организация не найдена")
	}
	s.log.WithField("org_id", access.Org.ID).Info("Organization deleted")
	return nil
}

func (s *OrganizationService) Stats(ctx context.Context, access OrgAccess) (model.OrganizationStats, error) {
	stats, err := s.orgs.Stats(ctx, access.Org.ID)
	return stats, internal(err)
}

// Team - лидеры и админы с событиями, которые они ведут.
func (s *OrganizationService) Team(ctx context.Context, access OrgAccess) ([]TeamMember, error) {
	staff, err := s.members.Staff(ctx, access.Org.ID)
	if err != nil {
		return nil, internal(err)
	}
	ids := make([]uuid.UUID, len(staff))
	for i, m := range staff {
		ids[i] = m.UserID
	}
	byUser, err := s.events.LeaderEvents(ctx, access.Org.ID, ids)
	if err != nil {
		return nil, internal(err)
	}
	team := make([]TeamMember, len(staff))
	for i, m := range staff {
		team[i] = TeamMember{Member: m, EventIDs: byUser[m.UserID]}
	}
	return team, nil
}

func (s *OrganizationService) StrikeSettings(ctx context.Context, access OrgAccess) (*model.OrganizationSettings, error) {
	settings, err := s.orgs.Settings(ctx, access.Org.ID)
	return settings, notFoundOr(err, apperr.CodeOrgNotFound, "Организация не найдена")
}

func (s *OrganizationService) UpdateStrikeSettings(ctx context.Context, access OrgAccess, in StrikeSettingsInput) (*model.OrganizationSettings, error) {
	if err := access.RequireAdmin(); err != nil {
		return nil, err
	}
	fields := map[string]string{}
	if in.LateCancelWeight < 0 || in.LateCancelWeight > 10 {
		fields["lateCancelWeight"] = "От 0 до 10"
	}
	if in.NoShowWeight < 0 || in.NoShowWeight > 10 {
		fields["noShowWeight"] = "От 0 до 10"
	}
	if in.RestrictionThreshold < 1 || in.RestrictionThreshold > 20 {
		fields["restrictionThreshold"] = "От 1 до 20"
	}
	if in.StrikeLifetimeHikes < 0 || in.StrikeLifetimeHikes > 20 {
		fields["strikeLifetimeHikes"] = "От 0 до 20"
	}
	if len(fields) > 0 {
		return nil, apperr.Validation(fields)
	}
	settings, err := s.orgs.Settings(ctx, access.Org.ID)
	if err != nil {
		return nil, notFoundOr(err, apperr.CodeOrgNotFound, "Организация не найдена")
	}
	settings.LateCancelWeight = in.LateCancelWeight
	settings.NoShowWeight = in.NoShowWeight
	settings.RestrictionThreshold = in.RestrictionThreshold
	settings.StrikeLifetimeHikes = in.StrikeLifetimeHikes
	switch {
	case !in.Active:
		settings.StrikesCountedFrom = nil
	case settings.StrikesCountedFrom == nil:
		settings.StrikesCountedFrom = ptr(s.now())
	}
	if err := s.orgs.UpdateSettings(ctx, settings); err != nil {
		return nil, internal(err)
	}
	s.log.WithField("org_id", access.Org.ID).Info("Strike settings updated")
	return settings, nil
}

func (s *OrganizationService) validate(in OrganizationInput) (*model.Organization, error) {
	name := strings.Join(strings.Fields(in.Name), " ")
	slug := strings.ToLower(strings.TrimSpace(in.Slug))
	fields := map[string]string{}
	if n := utf8.RuneCountInString(name); n < 2 || n > 120 {
		fields["name"] = "Название от 2 до 120 символов"
	}
	// Пустой адрес страницы собирает Create, здесь проверяем только заданный
	// явно: через форму его больше не вводят, он остался для API.
	if slug != "" && (!orgSlugPattern.MatchString(slug) || reservedSlugs[slug]) {
		fields["slug"] = "Адрес страницы: латиница, цифры и дефис, от 3 до 50 символов"
	}
	address := trimmedOrNil(in.Address)
	if address != nil && utf8.RuneCountInString(*address) > 200 {
		fields["address"] = "Адрес не длиннее 200 символов"
	}
	description := trimmedOrNil(in.Description)
	if description != nil && utf8.RuneCountInString(*description) > 2000 {
		fields["description"] = "Описание не длиннее 2000 символов"
	}
	if len(fields) > 0 {
		return nil, apperr.Validation(fields)
	}
	return &model.Organization{
		Name: name, Slug: slug, Description: description, City: trimmedOrNil(in.City), Address: address,
		CreatedAt: time.Time{},
	}, nil
}

// freeSlug - адрес страницы из названия: транслит, а при занятом - номер
// через дефис. Название вроде «12» или из одних эмодзи даёт слишком короткий
// адрес, тогда он случайный.
func (s *OrganizationService) freeSlug(ctx context.Context, name string) (string, error) {
	base := textutil.Slugify(name, 46)
	if !orgSlugPattern.MatchString(base) || reservedSlugs[base] {
		base = "org-" + strings.ReplaceAll(uuid.NewString()[:8], "-", "")
	}
	for i := 1; i <= 20; i++ {
		candidate := base
		if i > 1 {
			candidate = fmt.Sprintf("%s-%d", base, i)
		}
		_, err := s.orgs.FindBySlug(ctx, candidate)
		if isNotFound(err) {
			return candidate, nil
		}
		if err != nil {
			return "", internal(err)
		}
	}
	return base + "-" + uuid.NewString()[:6], nil
}

func trimmedOrNil(s *string) *string {
	if s == nil {
		return nil
	}
	v := strings.TrimSpace(*s)
	if v == "" {
		return nil
	}
	return &v
}
