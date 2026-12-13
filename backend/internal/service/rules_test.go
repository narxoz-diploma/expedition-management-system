package service

import (
	"context"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/repository"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/service/mocks"
)

func validEventInput(now time.Time) EventInput {
	return EventInput{Title: "Кок-Жайляу", Category: 2, Capacity: 20, StartsAt: now.Add(72 * time.Hour)}
}

func TestEventInputAcceptsMinimalEvent(t *testing.T) {
	event := &model.Event{}
	require.NoError(t, applyEventInput(event, validEventInput(time.Now())))
	assert.Equal(t, "hike", event.Type)
	assert.Equal(t, int16(2), event.Category)
}

func TestEventInputRejectsHalfRoutePoint(t *testing.T) {
	in := validEventInput(time.Now())
	lat := 43.1
	in.RouteLat = &lat

	err := applyEventInput(&model.Event{}, in)

	requireCode(t, err, apperr.CodeValidation)
	appErr, _ := apperr.As(err)
	assert.Contains(t, appErr.Fields, "routePoint", "одна координата без другой - это чужая точка")
}

func TestEventInputRejectsRegistrationClosingAfterStart(t *testing.T) {
	now := time.Now()
	in := validEventInput(now)
	closes := in.StartsAt.Add(time.Hour)
	in.RegistrationClosesAt = &closes

	err := applyEventInput(&model.Event{}, in)

	appErr, _ := apperr.As(err)
	require.NotNil(t, appErr)
	assert.Contains(t, appErr.Fields, "registrationClosesAt")
}

func TestEventInputRejectsBadValues(t *testing.T) {
	in := EventInput{Title: "ab", Category: 9, Capacity: 0, Type: "party"}
	url := "javascript:alert(1)"
	in.MeetingPointURL = &url

	err := applyEventInput(&model.Event{}, in)

	appErr, _ := apperr.As(err)
	require.NotNil(t, appErr)
	for _, field := range []string{"title", "category", "capacity", "type", "startsAt", "meetingPointUrl"} {
		assert.Contains(t, appErr.Fields, field)
	}
}

func TestCancellationCutoffFallsBackToDayBefore(t *testing.T) {
	start := time.Date(2026, 12, 12, 3, 0, 0, 0, time.UTC)
	event := model.Event{StartsAt: start}
	assert.Equal(t, start.Add(-24*time.Hour), event.CancellationCutoff())

	closes := start.Add(-2 * time.Hour)
	event.RegistrationClosesAt = &closes
	assert.Equal(t, closes, event.CancellationCutoff())
}

func TestSumStrikes(t *testing.T) {
	rows := []model.StrikeRow{{Weight: 1, Threshold: 2}, {Weight: 2, Threshold: 2}}
	assert.Equal(t, 3, SumStrikes(rows))
	assert.Equal(t, 2, thresholdOf(rows))
	assert.Equal(t, 0, thresholdOf(nil))
}

func TestStrikeRestriction(t *testing.T) {
	regs := mocks.NewRegistrationRepository(t)
	svc := NewStrikeService(regs, nil, nil, fakeTx{}, silentLog())
	org, user := uuid.New(), uuid.New()

	regs.EXPECT().StrikeRows(mock.Anything, org, []uuid.UUID{user}).
		Return([]model.StrikeRow{{Weight: 2, Threshold: 2}}, nil).Once()
	restricted, err := svc.Restricted(context.Background(), org, user)
	require.NoError(t, err)
	assert.True(t, restricted)

	regs.EXPECT().StrikeRows(mock.Anything, org, []uuid.UUID{user}).Return(nil, nil).Once()
	restricted, err = svc.Restricted(context.Background(), org, user)
	require.NoError(t, err)
	assert.False(t, restricted, "без отметок ограничения нет")
}

type attendanceFixture struct {
	events  *mocks.EventRepository
	regs    *mocks.RegistrationRepository
	members *mocks.MemberRepository
	svc     *AttendanceService
	now     time.Time
	event   *model.Event
	leader  *Actor
}

func newAttendanceFixture(t *testing.T, startsIn time.Duration) attendanceFixture {
	f := attendanceFixture{
		events:  mocks.NewEventRepository(t),
		regs:    mocks.NewRegistrationRepository(t),
		members: mocks.NewMemberRepository(t),
		now:     time.Date(2026, 12, 1, 6, 0, 0, 0, time.UTC),
		leader:  &Actor{UserID: uuid.New()},
	}
	f.event = &model.Event{ID: uuid.New(), OrganizationID: uuid.New(), LeaderID: f.leader.UserID,
		Status: model.EventPublished, StartsAt: f.now.Add(startsIn)}
	f.svc = NewAttendanceService(f.events, f.regs, f.members, NewEventGuard(f.events, f.members), fakeTx{}, silentLog())
	f.svc.now = fixedClock(f.now)
	f.events.EXPECT().FindByID(mock.Anything, f.event.ID).Return(f.event, nil)
	return f
}

func TestAttendanceOpensTwoHoursBeforeStart(t *testing.T) {
	f := newAttendanceFixture(t, 3*time.Hour)

	err := f.svc.Mark(context.Background(), f.leader, f.event.ID, uuid.New(), model.AttendanceArrived)

	requireCode(t, err, apperr.CodeHikeNotStarted)
}

func TestFirstCompletedHikeMakesGuestAMember(t *testing.T) {
	f := newAttendanceFixture(t, -time.Hour)
	user := uuid.New()
	guest := &model.OrganizationMember{OrganizationID: f.event.OrganizationID, UserID: user, Status: model.StatusGuest}

	f.regs.EXPECT().Attendance(mock.Anything, f.event.ID, user).Return(nil, repository.ErrNotFound)
	f.regs.EXPECT().UpsertAttendance(mock.Anything, mock.Anything).Return(nil)
	f.members.EXPECT().Ensure(mock.Anything, f.event.OrganizationID, user).Return(guest, nil)
	f.members.EXPECT().Save(mock.Anything, mock.MatchedBy(func(m *model.OrganizationMember) bool {
		return m.Status == model.StatusMember && m.VerificationMethod != nil && *m.VerificationMethod == model.VerifyFirstHike
	})).Return(nil)
	f.events.EXPECT().CompleteIfStarted(mock.Anything, f.event.ID).Return(nil)

	err := f.svc.Mark(context.Background(), f.leader, f.event.ID, user, model.AttendanceCompleted)

	require.NoError(t, err)
}

func TestAttendanceRejectsUnknownResult(t *testing.T) {
	svc := NewAttendanceService(nil, nil, nil, nil, fakeTx{}, silentLog())
	err := svc.Mark(context.Background(), &Actor{UserID: uuid.New()}, uuid.New(), uuid.New(), "teleported")
	requireCode(t, err, apperr.CodeBadRequest)
}

func membershipFixture(t *testing.T) (*mocks.OrganizationRepository, *mocks.MemberRepository, *MembershipService, OrgAccess) {
	orgs := mocks.NewOrganizationRepository(t)
	members := mocks.NewMemberRepository(t)
	svc := NewMembershipService(orgs, members, nil, fakeTx{}, silentLog())
	admin := &Actor{UserID: uuid.New()}
	org := &model.Organization{ID: uuid.New(), Slug: "step-up"}
	access := OrgAccess{Org: org, Actor: admin, Member: &model.OrganizationMember{
		OrganizationID: org.ID, UserID: admin.UserID, Role: model.RoleAdmin, Status: model.StatusMember,
	}}
	return orgs, members, svc, access
}

func TestLastAdminCannotBeDemoted(t *testing.T) {
	_, members, svc, access := membershipFixture(t)
	members.EXPECT().Find(mock.Anything, access.Org.ID, access.Actor.UserID).Return(access.Member, nil)
	members.EXPECT().CountAdmins(mock.Anything, access.Org.ID).Return(1, nil)

	err := svc.SetRole(context.Background(), access, access.Actor.UserID, model.RoleParticipant)

	requireCode(t, err, apperr.CodeLastAdmin)
}

func TestOnlyAdminAssignsRoles(t *testing.T) {
	_, _, svc, access := membershipFixture(t)
	access.Member.Role = model.RoleLeader

	err := svc.SetRole(context.Background(), access, uuid.New(), model.RoleAdmin)

	requireCode(t, err, apperr.CodeForbidden)
}

func TestExpiredInviteCode(t *testing.T) {
	orgs, _, svc, access := membershipFixture(t)
	svc.now = fixedClock(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	expired := time.Date(2026, 11, 1, 0, 0, 0, 0, time.UTC)
	orgs.EXPECT().FindInviteCodeForUpdate(mock.Anything, access.Org.ID, "STEPUP").
		Return(&model.InviteCode{ID: uuid.New(), ExpiresAt: &expired}, nil)

	_, err := svc.RedeemCode(context.Background(), access, " STEPUP ")

	requireCode(t, err, apperr.CodeCodeExpired)
}

func TestPhoneImportReportsRejectedLines(t *testing.T) {
	orgs, members, svc, access := membershipFixture(t)
	orgs.EXPECT().AddKnownPhones(mock.Anything, access.Org.ID, []string{"+77012345678", "+79123456789"},
		mock.Anything, access.Actor.UserID).Return(2, nil)
	members.EXPECT().PromoteByPhones(mock.Anything, access.Org.ID, access.Actor.UserID).Return(1, nil)
	orgs.EXPECT().MarkPhonesMatched(mock.Anything, access.Org.ID).Return(nil)

	result, err := svc.ImportPhones(context.Background(), access,
		"Айгерим +7 701 234 56 78\nгородской 8 727 123 45 67, +7 912 345 67 89; +7 (701) 234-56-78", "осень")

	require.NoError(t, err)
	assert.Equal(t, int64(2), result.Added)
	assert.Equal(t, int64(1), result.MatchedNow)
	assert.Equal(t, []string{"городской 8 727 123 45 67"}, result.Rejected)
}

func TestOrganizationRejectsReservedSlug(t *testing.T) {
	svc := NewOrganizationService(nil, nil, nil, nil, fakeTx{}, silentLog())

	_, err := svc.Create(context.Background(), &Actor{UserID: uuid.New()}, OrganizationInput{Name: "Админка", Slug: "admin"})

	requireCode(t, err, apperr.CodeValidation)
}

func TestOrganizationCreateNeedsSignIn(t *testing.T) {
	svc := NewOrganizationService(nil, nil, nil, nil, fakeTx{}, silentLog())
	_, err := svc.Create(context.Background(), nil, OrganizationInput{Name: "Tau Trek"})
	requireCode(t, err, apperr.CodeNotAuthed)
}

func TestProfileRejectsOwnPhoneAsEmergencyContact(t *testing.T) {
	svc := NewProfileService(nil, nil, nil, nil, nil, nil, nil, fakeTx{}, silentLog())
	svc.now = fixedClock(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	birth := time.Date(2003, 5, 1, 0, 0, 0, 0, time.UTC)
	fitness := 2

	_, err := svc.SaveProfile(context.Background(), &Actor{UserID: uuid.New()}, ProfileInput{
		FullName: "Тимур Ахметов", Phone: "+7 701 555 00 03", BirthDate: &birth, FitnessLevel: &fitness,
		EmergencyName: "Гульнара Ахметова", EmergencyPhone: "8 701 555 00 03",
	})

	appErr, _ := apperr.As(err)
	require.NotNil(t, appErr)
	// Сверяем текст, а не только поле: та же ошибка стояла бы на поле и при
	// нераспознанном номере.
	assert.Contains(t, appErr.Fields["emergencyPhone"], "Это ваш номер")
}

func TestProfileRequiresParentForMinor(t *testing.T) {
	svc := NewProfileService(nil, nil, nil, nil, nil, nil, nil, fakeTx{}, silentLog())
	svc.now = fixedClock(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	birth := time.Date(2010, 5, 1, 0, 0, 0, 0, time.UTC)
	fitness := 1

	_, err := svc.SaveProfile(context.Background(), &Actor{UserID: uuid.New()}, ProfileInput{
		FullName: "Дана Ким", Phone: "+7 701 555 00 08", BirthDate: &birth, FitnessLevel: &fitness,
		EmergencyName: "Виктория Ким", EmergencyPhone: "+7 701 555 01 08", EmergencyIsParent: false,
	})

	appErr, _ := apperr.As(err)
	require.NotNil(t, appErr)
	assert.Contains(t, appErr.Fields, "emergencyIsParent")
}

func TestPlatformAdminOnly(t *testing.T) {
	svc := NewAdminService(nil, silentLog())
	_, _, err := svc.Users(context.Background(), &Actor{UserID: uuid.New(), PlatformRole: model.PlatformRoleUser}, "", 10, 0)
	requireCode(t, err, apperr.CodeForbidden)
}

func TestProfileLimitsStudyYearByOccupation(t *testing.T) {
	svc := NewProfileService(nil, nil, nil, nil, nil, nil, nil, fakeTx{}, silentLog())
	svc.now = fixedClock(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC))
	birth := time.Date(2003, 5, 1, 0, 0, 0, 0, time.UTC)
	fitness, year := 2, 7

	_, err := svc.SaveProfile(context.Background(), &Actor{UserID: uuid.New()}, ProfileInput{
		FullName: "Тимур Ахметов", Phone: "+7 701 555 00 03", BirthDate: &birth, FitnessLevel: &fitness,
		Occupation: ptr(model.OccupationStudent), StudyYear: &year,
		EmergencyName: "Гульнара Ахметова", EmergencyPhone: "+7 701 555 01 03",
	})

	appErr, _ := apperr.As(err)
	require.NotNil(t, appErr)
	assert.Equal(t, "От 1 до 6", appErr.Fields["studyYear"])
}

func TestOccupationDropsFieldsThatDoNotApply(t *testing.T) {
	year := 9
	school := "Школа №12"

	occupation, institution, studyYear := normalizeOccupation(ProfileInput{
		Occupation: ptr(model.OccupationWorking), Institution: &school, StudyYear: &year,
	})
	assert.Equal(t, model.OccupationWorking, *occupation)
	assert.Equal(t, school, *institution)
	assert.Nil(t, studyYear, "у работающего нет курса")

	_, institution, studyYear = normalizeOccupation(ProfileInput{
		Occupation: ptr(model.OccupationOther), Institution: &school, StudyYear: &year,
	})
	assert.Nil(t, institution)
	assert.Nil(t, studyYear)

	occupation, _, studyYear = normalizeOccupation(ProfileInput{StudyYear: &year})
	assert.Nil(t, occupation)
	assert.Nil(t, studyYear, "без рода занятий год обучения не к чему отнести")
}

func TestDashboardIsForStaffOnly(t *testing.T) {
	svc := NewStatsService(nil)
	access := OrgAccess{
		Org:    &model.Organization{ID: uuid.New(), Timezone: "Asia/Almaty"},
		Actor:  &Actor{UserID: uuid.New()},
		Member: &model.OrganizationMember{Role: model.RoleParticipant, Status: model.StatusMember},
	}
	_, _, err := svc.Dashboard(context.Background(), access, 12)
	requireCode(t, err, apperr.CodeForbidden)
}

func TestFillMonthsKeepsEmptyMonths(t *testing.T) {
	loc, _ := time.LoadLocation("Asia/Almaty")
	from := time.Date(2026, 9, 1, 0, 0, 0, 0, loc)
	to := time.Date(2026, 12, 13, 12, 0, 0, 0, loc)

	months := fillMonths([]model.MonthStat{{Month: "2026-10", Events: 2, Participants: 30}}, from, to)

	require.Len(t, months, 4)
	assert.Equal(t, "2026-09", months[0].Month)
	assert.Equal(t, 0, months[0].Events)
	assert.Equal(t, 2, months[1].Events)
	assert.Equal(t, "2026-12", months[3].Month)
}
