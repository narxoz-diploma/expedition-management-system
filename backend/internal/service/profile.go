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

const bioMaxLength = 300

var instagramHandle = regexp.MustCompile(`^[A-Za-z0-9._]{1,30}$`)

var occupations = map[string]bool{
	model.OccupationStudent: true, model.OccupationSchoolchild: true,
	model.OccupationWorking: true, model.OccupationOther: true,
}

// Год обучения есть только у учащихся: курс у студента, класс у школьника.
var maxStudyYear = map[string]int{model.OccupationStudent: 6, model.OccupationSchoolchild: 11}

// normalizeOccupation отбрасывает поля, которые к выбранному роду занятий не
// относятся: форма прячет их, но старое значение могло остаться, и курс у
// работающего человека был бы враньём в списке группы.
func normalizeOccupation(in ProfileInput) (occupation, institution *string, studyYear *int) {
	occupation = trimmedOrNil(in.Occupation)
	if occupation == nil {
		return nil, nil, nil
	}
	if *occupation != model.OccupationOther {
		institution = trimmedOrNil(in.Institution)
	}
	if _, ok := maxStudyYear[*occupation]; ok {
		studyYear = in.StudyYear
	}
	return occupation, institution, studyYear
}

type ProfileInput struct {
	FullName          string
	Phone             string
	BirthDate         *time.Time
	Occupation        *string
	Institution       *string
	StudyYear         *int
	VisitedPlaces     *string
	FitnessLevel      *int
	EmergencyName     string
	EmergencyPhone    string
	EmergencyRelation *string
	EmergencyIsParent bool
}

type Me struct {
	User     *model.User
	Contacts []model.EmergencyContact
	Member   *model.OrganizationMember
	Complete bool
}

type MyEvent struct {
	Status      string
	WaitlistPos *int
	Event       model.EventView
}

// PhoneMatcher - принять в участники тех организаций, которые знают номер.
type PhoneMatcher interface {
	MatchPhone(ctx context.Context, userID uuid.UUID, phone string) error
}

type ProfileService struct {
	users   UserRepository
	members MemberRepository
	events  EventRepository
	regs    RegistrationRepository
	matcher PhoneMatcher
	release FutureReleaser
	files   FileStorage
	tx      TxManager
	log     logrus.FieldLogger
	now     Clock
}

func NewProfileService(users UserRepository, members MemberRepository, events EventRepository,
	regs RegistrationRepository, matcher PhoneMatcher, release FutureReleaser, files FileStorage,
	tx TxManager, log logrus.FieldLogger) *ProfileService {
	return &ProfileService{users: users, members: members, events: events, regs: regs, matcher: matcher,
		release: release, files: files, tx: tx, log: log, now: systemClock}
}

// Me - профиль вошедшего и, если передана организация, его место в ней.
func (s *ProfileService) Me(ctx context.Context, actor *Actor, org *model.Organization) (*Me, error) {
	if err := requireActor(actor); err != nil {
		return nil, err
	}
	user, err := s.users.FindByID(ctx, actor.UserID)
	if err != nil {
		return nil, notFoundOr(err, apperr.CodeNotAuthed, "Пользователь не найден")
	}
	contacts, err := s.users.Contacts(ctx, actor.UserID)
	if err != nil {
		return nil, internal(err)
	}
	complete, err := s.users.IsComplete(ctx, actor.UserID)
	if err != nil {
		return nil, internal(err)
	}
	me := &Me{User: user, Contacts: contacts, Complete: complete}
	if org != nil {
		member, err := s.members.Find(ctx, org.ID, actor.UserID)
		switch {
		case err == nil:
			me.Member = member
		case !isNotFound(err):
			return nil, internal(err)
		}
	}
	return me, nil
}

// SaveProfile сохраняет анкету и контакт на случай ЧП одним действием, как
// их заполняют в одной форме. Согласие на обработку данных ставится первым
// сохранением: форма без галочки не отправляется.
func (s *ProfileService) SaveProfile(ctx context.Context, actor *Actor, in ProfileInput) (*model.User, error) {
	if err := requireActor(actor); err != nil {
		return nil, err
	}
	fields := map[string]string{}
	name := strings.Join(strings.Fields(in.FullName), " ")
	if n := utf8.RuneCountInString(name); n < 2 || n > 120 || !strings.Contains(name, " ") {
		fields["fullName"] = "Имя и фамилия через пробел"
	}
	phone := textutil.NormalizePhone(in.Phone)
	if phone == "" {
		fields["phone"] = "Телефон в международном формате, например +7 701 234 56 78"
	}
	if in.BirthDate == nil {
		fields["birthDate"] = "Укажите дату рождения"
	} else if age := yearsBetween(*in.BirthDate, s.now()); age < 10 || age > 100 {
		fields["birthDate"] = "Проверьте дату рождения"
	}
	occupation, institution, studyYear := normalizeOccupation(in)
	if occupation != nil && !occupations[*occupation] {
		fields["occupation"] = "Выберите, чем вы заняты"
	}
	if institution != nil && utf8.RuneCountInString(*institution) > 120 {
		fields["institution"] = "Не длиннее 120 символов"
	}
	if studyYear != nil {
		if maxYear := maxStudyYear[*occupation]; *studyYear < 1 || *studyYear > maxYear {
			fields["studyYear"] = fmt.Sprintf("От 1 до %d", maxYear)
		}
	}
	if in.FitnessLevel == nil || *in.FitnessLevel < 1 || *in.FitnessLevel > 3 {
		fields["fitnessLevel"] = "Выберите физическую форму"
	}
	emergencyName := strings.Join(strings.Fields(in.EmergencyName), " ")
	if utf8.RuneCountInString(emergencyName) < 2 {
		fields["emergencyName"] = "Имя близкого человека"
	}
	emergencyPhone := textutil.NormalizePhone(in.EmergencyPhone)
	switch {
	case emergencyPhone == "":
		fields["emergencyPhone"] = "Телефон в международном формате"
	case emergencyPhone == phone:
		fields["emergencyPhone"] = "Это ваш номер. Нужен номер другого человека, ему позвонят, если что-то случится с вами"
	}
	// Несовершеннолетнему на маршруте нужен контакт родителя: расписку за него
	// подписывает родитель, ему и звонят.
	if in.BirthDate != nil && yearsBetween(*in.BirthDate, s.now()) < 18 && !in.EmergencyIsParent {
		fields["emergencyIsParent"] = "До 18 лет контактом указывается родитель"
	}
	if len(fields) > 0 {
		return nil, apperr.Validation(fields)
	}

	var user *model.User
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		var err error
		user, err = s.users.FindByID(ctx, actor.UserID)
		if err != nil {
			return notFoundOr(err, apperr.CodeUserNotFound, "Пользователь не найден")
		}
		phoneChanged := user.Phone == nil || *user.Phone != phone
		user.FullName = name
		user.Phone = &phone
		user.BirthDate = in.BirthDate
		user.Occupation = occupation
		user.Institution = institution
		user.StudyYear = toInt16(studyYear)
		user.VisitedPlaces = trimmedOrNil(in.VisitedPlaces)
		user.FitnessLevel = toInt16(in.FitnessLevel)
		if user.ConsentPDAt == nil {
			user.ConsentPDAt = ptr(s.now())
		}
		if err := s.users.Update(ctx, user); err != nil {
			if isDuplicate(err) {
				return apperr.Validation(map[string]string{"phone": "Этот номер уже указан в другом профиле"})
			}
			return internal(err)
		}

		contacts, err := s.users.Contacts(ctx, user.ID)
		if err != nil {
			return internal(err)
		}
		contact := &model.EmergencyContact{
			UserID: user.ID, FullName: emergencyName, Phone: emergencyPhone,
			Relation: trimmedOrNil(in.EmergencyRelation), IsParent: in.EmergencyIsParent,
		}
		if len(contacts) > 0 {
			contact.ID = contacts[0].ID
		}
		if err := s.users.SaveContact(ctx, contact); err != nil {
			return internal(err)
		}
		if phoneChanged {
			return s.matcher.MatchPhone(ctx, user.ID, phone)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	s.log.WithField("user_id", actor.UserID).Info("Profile updated")
	return user, nil
}

func (s *ProfileService) SaveTeamCard(ctx context.Context, actor *Actor, bio, instagram string) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	staff, err := s.members.IsStaffAnywhere(ctx, actor.UserID)
	if err != nil {
		return internal(err)
	}
	if !staff {
		return forbidden("Карточка в команде есть только у лидеров")
	}
	bio = strings.TrimSpace(bio)
	if utf8.RuneCountInString(bio) > bioMaxLength {
		return apperr.Validation(map[string]string{"bio": "Не длиннее 300 символов"})
	}
	handle := normalizeInstagram(instagram)
	if handle != "" && !instagramHandle.MatchString(handle) {
		return apperr.Validation(map[string]string{"instagram": "Ник Instagram: латиница, цифры, точка и подчёркивание"})
	}
	if err := s.users.UpdateTeamCard(ctx, actor.UserID, emptyToNil(bio), emptyToNil(handle)); err != nil {
		return internal(err)
	}
	s.log.WithField("user_id", actor.UserID).Info("Team card updated")
	return nil
}

func (s *ProfileService) MyEvents(ctx context.Context, actor *Actor) ([]MyEvent, error) {
	if err := requireActor(actor); err != nil {
		return nil, err
	}
	rows, err := s.regs.Mine(ctx, actor.UserID)
	if err != nil {
		return nil, internal(err)
	}
	if len(rows) == 0 {
		return []MyEvent{}, nil
	}
	ids := make([]uuid.UUID, len(rows))
	for i, r := range rows {
		ids[i] = r.EventID
	}
	views, _, err := s.events.List(ctx, model.EventFilter{IDs: ids, Limit: len(ids)})
	if err != nil {
		return nil, internal(err)
	}
	byID := make(map[uuid.UUID]model.EventView, len(views))
	for _, v := range views {
		byID[v.ID] = v
	}
	out := make([]MyEvent, 0, len(rows))
	for _, r := range rows {
		if view, ok := byID[r.EventID]; ok && view.Status != model.EventDraft {
			out = append(out, MyEvent{Status: r.Status, WaitlistPos: r.WaitlistPos, Event: view})
		}
	}
	return out, nil
}

// DeleteAccount стирает человека, а не обезличивает: история группы не
// настолько ценна, чтобы спорить с тем, кто просит себя удалить. Своё
// удаляет кто угодно, чужое - только админ платформы.
func (s *ProfileService) DeleteAccount(ctx context.Context, actor *Actor, target uuid.UUID) error {
	if err := requireActor(actor); err != nil {
		return err
	}
	if target != actor.UserID && !actor.IsPlatformAdmin() {
		return forbidden("Удалять чужие данные может только админ платформы")
	}
	user, err := s.users.FindByID(ctx, target)
	if err != nil {
		return notFoundOr(err, apperr.CodeUserNotFound, "Пользователь не найден")
	}
	leads, err := s.events.LeadsFutureEvent(ctx, target)
	if err != nil {
		return internal(err)
	}
	if leads {
		return apperr.Rule(apperr.CodeLeadsFutureHike, "Сначала передайте будущее событие другому лидеру")
	}
	if _, err := s.release.ReleaseFuture(ctx, target, nil, true); err != nil {
		return err
	}
	if err := s.users.Delete(ctx, target); err != nil {
		return notFoundOr(err, apperr.CodeUserNotFound, "Пользователь не найден")
	}
	if user.AvatarKey != nil {
		if err := s.files.Delete(ctx, *user.AvatarKey); err != nil {
			s.log.WithError(err).Warn("Avatar file left in storage after account deletion")
		}
	}
	s.log.WithFields(logrus.Fields{"user_id": target, "by": actor.UserID}).Info("Account deleted")
	return nil
}

func normalizeInstagram(raw string) string {
	handle := strings.TrimSpace(raw)
	for _, prefix := range []string{"https://", "http://"} {
		handle = strings.TrimPrefix(handle, prefix)
	}
	handle = strings.TrimPrefix(handle, "www.")
	handle = strings.TrimPrefix(handle, "instagram.com/")
	handle = strings.TrimPrefix(handle, "@")
	if i := strings.IndexAny(handle, "/?#"); i >= 0 {
		handle = handle[:i]
	}
	return handle
}

func yearsBetween(from, to time.Time) int {
	years := to.Year() - from.Year()
	if to.YearDay() < from.YearDay() {
		years--
	}
	return years
}

func toInt16(v *int) *int16 {
	if v == nil {
		return nil
	}
	n := int16(*v)
	return &n
}

func emptyToNil(s string) *string {
	if s == "" {
		return nil
	}
	return &s
}
