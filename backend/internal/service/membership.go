package service

import (
	"context"
	"regexp"
	"strings"
	"time"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/textutil"
)

// Потолок справочника. Выборка с потолком обязана говорить, что упёрлась
// в него: иначе обрезанный список неотличим от полного.
const DirectoryLimit = 1000

var (
	memberStatuses = map[string]bool{
		model.StatusGuest: true, model.StatusPending: true, model.StatusMember: true, model.StatusAlumni: true,
	}
	memberRoles = map[string]bool{model.RoleParticipant: true, model.RoleLeader: true, model.RoleAdmin: true}

	phoneChunkSeparators = regexp.MustCompile(`[\n,;]+`)
	phoneCandidate       = regexp.MustCompile(`[+\d][\d\s()\-]{8,}`)
)

// FutureReleaser - снимает человека с будущих событий при бане.
type FutureReleaser interface {
	ReleaseFuture(ctx context.Context, userID uuid.UUID, orgID *uuid.UUID, includeLeader bool) (int, error)
}

type PhoneImport struct {
	Added      int64
	MatchedNow int64
	Rejected   []string
}

type MembershipService struct {
	orgs     OrganizationRepository
	members  MemberRepository
	releaser FutureReleaser
	tx       TxManager
	log      logrus.FieldLogger
	now      Clock
}

func NewMembershipService(orgs OrganizationRepository, members MemberRepository, releaser FutureReleaser,
	tx TxManager, log logrus.FieldLogger) *MembershipService {
	return &MembershipService{orgs: orgs, members: members, releaser: releaser, tx: tx, log: log, now: systemClock}
}

// Request - гость просит принять его в участники. Лидер видит заявку в
// списке и решает сам.
func (s *MembershipService) Request(ctx context.Context, access OrgAccess) (string, error) {
	if err := requireActor(access.Actor); err != nil {
		return "", err
	}
	var status string
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		member, err := s.members.Ensure(ctx, access.Org.ID, access.Actor.UserID)
		if err != nil {
			return internal(err)
		}
		if member.Status != model.StatusGuest {
			return apperr.Rule(apperr.CodeNothingToAsk, "Заявка уже подана или вы уже участник")
		}
		member.Status = model.StatusPending
		status = member.Status
		return internal(s.members.Save(ctx, member))
	})
	if err != nil {
		return "", err
	}
	s.log.WithFields(logrus.Fields{"org_id": access.Org.ID, "user_id": access.Actor.UserID}).Info("Membership requested")
	return status, nil
}

// RedeemCode - вступление по коду. Код с лимитом блокируется на время
// проверки: два человека не займут последнее использование одновременно.
func (s *MembershipService) RedeemCode(ctx context.Context, access OrgAccess, code string) (string, error) {
	if err := requireActor(access.Actor); err != nil {
		return "", err
	}
	code = strings.TrimSpace(code)
	if code == "" {
		return "", apperr.Validation(map[string]string{"code": "Введите код"})
	}
	var status string
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		invite, err := s.orgs.FindInviteCodeForUpdate(ctx, access.Org.ID, code)
		if err != nil {
			return notFoundOr(err, apperr.CodeInvalidCode, "Такого кода нет")
		}
		if invite.ExpiresAt != nil && s.now().After(*invite.ExpiresAt) {
			return apperr.Rule(apperr.CodeCodeExpired, "Срок действия кода истёк")
		}
		if invite.MaxUses != nil && invite.Uses >= *invite.MaxUses {
			return apperr.Rule(apperr.CodeCodeExhausted, "Код уже использован полностью")
		}
		member, err := s.members.Ensure(ctx, access.Org.ID, access.Actor.UserID)
		if err != nil {
			return internal(err)
		}
		status = member.Status
		if member.Status != model.StatusGuest && member.Status != model.StatusPending {
			return nil
		}
		now := s.now()
		member.Status = model.StatusMember
		member.JoinedAt = &now
		member.VerificationMethod = ptr(model.VerifyInviteCode)
		status = member.Status
		if err := s.members.Save(ctx, member); err != nil {
			return internal(err)
		}
		return internal(s.orgs.IncrementInviteUses(ctx, invite.ID))
	})
	if err != nil {
		return "", err
	}
	s.log.WithFields(logrus.Fields{"org_id": access.Org.ID, "user_id": access.Actor.UserID}).Info("Invite code redeemed")
	return status, nil
}

func (s *MembershipService) Leave(ctx context.Context, access OrgAccess) error {
	if err := requireActor(access.Actor); err != nil {
		return err
	}
	if access.Member == nil {
		return apperr.NotFound(apperr.CodeNotMember, "Вы не состоите в организации")
	}
	return s.remove(ctx, access, access.Actor.UserID)
}

func (s *MembershipService) Remove(ctx context.Context, access OrgAccess, userID uuid.UUID) error {
	if err := access.RequireAdmin(); err != nil {
		return err
	}
	return s.remove(ctx, access, userID)
}

func (s *MembershipService) remove(ctx context.Context, access OrgAccess, userID uuid.UUID) error {
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		member, err := s.members.Find(ctx, access.Org.ID, userID)
		if err != nil {
			return notFoundOr(err, apperr.CodeNotMember, "Человек не состоит в организации")
		}
		if err := s.guardLastAdmin(ctx, member); err != nil {
			return err
		}
		return internal(s.members.Delete(ctx, access.Org.ID, userID))
	})
	if err != nil {
		return err
	}
	s.log.WithFields(logrus.Fields{"org_id": access.Org.ID, "user_id": userID}).Info("Member removed")
	return nil
}

// guardLastAdmin - организация без админа остаётся без хозяина: никто не
// сможет ни назначить лидеров, ни удалить её.
func (s *MembershipService) guardLastAdmin(ctx context.Context, member *model.OrganizationMember) error {
	if member.Role != model.RoleAdmin {
		return nil
	}
	admins, err := s.members.CountAdmins(ctx, member.OrganizationID)
	if err != nil {
		return internal(err)
	}
	if admins <= 1 {
		return apperr.Rule(apperr.CodeLastAdmin, "Нельзя оставить организацию без админа")
	}
	return nil
}

func (s *MembershipService) SetStatus(ctx context.Context, access OrgAccess, userID uuid.UUID, status string) error {
	if err := access.RequireStaff(); err != nil {
		return err
	}
	if !memberStatuses[status] {
		return apperr.BadRequest(apperr.CodeBadRequest, "Неизвестный статус")
	}
	return s.update(ctx, access, userID, "Membership status changed", func(m *model.OrganizationMember) error {
		m.Status = status
		if status == model.StatusMember {
			if m.JoinedAt == nil {
				m.JoinedAt = ptr(s.now())
			}
			if m.VerificationMethod == nil {
				m.VerificationMethod = ptr(model.VerifyManual)
			}
			if m.VerifiedBy == nil {
				m.VerifiedBy = &access.Actor.UserID
			}
		}
		return nil
	})
}

func (s *MembershipService) SetRole(ctx context.Context, access OrgAccess, userID uuid.UUID, role string) error {
	if err := access.RequireAdmin(); err != nil {
		return err
	}
	if !memberRoles[role] {
		return apperr.BadRequest(apperr.CodeBadRequest, "Неизвестная роль")
	}
	return s.update(ctx, access, userID, "Member role changed", func(m *model.OrganizationMember) error {
		if m.Role == model.RoleAdmin && role != model.RoleAdmin {
			if err := s.guardLastAdmin(ctx, m); err != nil {
				return err
			}
		}
		m.Role = role
		// Лидер - всегда участник: назначить роль гостю значит принять его.
		if role != model.RoleParticipant && m.Status != model.StatusMember {
			m.Status = model.StatusMember
			if m.JoinedAt == nil {
				m.JoinedAt = ptr(s.now())
			}
		}
		return nil
	})
}

func (s *MembershipService) SetTeamCard(ctx context.Context, access OrgAccess, userID uuid.UUID, title *string, order *int) error {
	if err := access.RequireAdmin(); err != nil {
		return err
	}
	return s.update(ctx, access, userID, "Team card changed", func(m *model.OrganizationMember) error {
		m.ClubTitle = trimmedOrNil(title)
		m.TeamOrder = order
		return nil
	})
}

func (s *MembershipService) SetChatStatus(ctx context.Context, access OrgAccess, userID uuid.UUID, status *string) error {
	if err := access.RequireStaff(); err != nil {
		return err
	}
	if status != nil && *status != model.ChatAdded && *status != model.ChatInvited {
		return apperr.BadRequest(apperr.CodeBadChatStatus, "Неизвестный статус чата")
	}
	return s.update(ctx, access, userID, "Club chat status changed", func(m *model.OrganizationMember) error {
		m.ChatStatus = status
		m.ChatStatusAt = nil
		if status != nil {
			m.ChatStatusAt = ptr(s.now())
		}
		return nil
	})
}

// Ban закрывает человеку запись и снимает его с будущих событий организации,
// освободившиеся места уходят очереди.
func (s *MembershipService) Ban(ctx context.Context, access OrgAccess, userID uuid.UUID, reason string) (int, error) {
	if err := access.RequireAdmin(); err != nil {
		return 0, err
	}
	if userID == access.Actor.UserID {
		return 0, apperr.Rule(apperr.CodeForbidden, "Нельзя заблокировать себя")
	}
	err := s.update(ctx, access, userID, "Member banned", func(m *model.OrganizationMember) error {
		if m.BannedAt == nil {
			m.BannedAt = ptr(s.now())
		}
		if r := trimmedOrNil(&reason); r != nil {
			m.BanReason = r
		}
		return nil
	})
	if err != nil {
		return 0, err
	}
	return s.releaser.ReleaseFuture(ctx, userID, &access.Org.ID, false)
}

func (s *MembershipService) Unban(ctx context.Context, access OrgAccess, userID uuid.UUID) error {
	if err := access.RequireAdmin(); err != nil {
		return err
	}
	return s.update(ctx, access, userID, "Member unbanned", func(m *model.OrganizationMember) error {
		m.BannedAt, m.BanReason = nil, nil
		return nil
	})
}

func (s *MembershipService) update(ctx context.Context, access OrgAccess, userID uuid.UUID, logMsg string,
	change func(m *model.OrganizationMember) error) error {
	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		member, err := s.members.Find(ctx, access.Org.ID, userID)
		if err != nil {
			return notFoundOr(err, apperr.CodeUserNotFound, "Человек не найден в организации")
		}
		if err := change(member); err != nil {
			return err
		}
		return internal(s.members.Save(ctx, member))
	})
	if err != nil {
		return err
	}
	s.log.WithFields(logrus.Fields{"org_id": access.Org.ID, "user_id": userID, "by": access.Actor.UserID}).Info(logMsg)
	return nil
}

func (s *MembershipService) Applicants(ctx context.Context, access OrgAccess) ([]model.MemberView, error) {
	if err := access.RequireStaff(); err != nil {
		return nil, err
	}
	rows, err := s.members.ByStatus(ctx, access.Org.ID, []string{model.StatusPending, model.StatusGuest})
	return rows, internal(err)
}

func (s *MembershipService) Directory(ctx context.Context, access OrgAccess) ([]model.DirectoryRow, bool, error) {
	if err := access.RequireStaff(); err != nil {
		return nil, false, err
	}
	rows, err := s.members.Directory(ctx, access.Org.ID, DirectoryLimit)
	return rows, len(rows) >= DirectoryLimit, internal(err)
}

func (s *MembershipService) Stale(ctx context.Context, access OrgAccess) ([]model.StaleRow, error) {
	if err := access.RequireAdmin(); err != nil {
		return nil, err
	}
	rows, err := s.members.Stale(ctx, access.Org.ID)
	return rows, internal(err)
}

func (s *MembershipService) Staff(ctx context.Context, access OrgAccess) ([]model.MemberView, error) {
	rows, err := s.members.Staff(ctx, access.Org.ID)
	return rows, internal(err)
}

func (s *MembershipService) InviteCodes(ctx context.Context, access OrgAccess) ([]model.InviteCode, error) {
	if err := access.RequireStaff(); err != nil {
		return nil, err
	}
	codes, err := s.orgs.InviteCodes(ctx, access.Org.ID)
	return codes, internal(err)
}

func (s *MembershipService) CreateInviteCode(ctx context.Context, access OrgAccess, code, label string, expiresAt *time.Time, maxUses *int) (*model.InviteCode, error) {
	if err := access.RequireStaff(); err != nil {
		return nil, err
	}
	code = strings.TrimSpace(code)
	fields := map[string]string{}
	if len([]rune(code)) < 4 || len([]rune(code)) > 40 {
		fields["code"] = "Код от 4 до 40 символов: короче подобрать слишком легко"
	}
	if maxUses != nil && *maxUses < 1 {
		fields["maxUses"] = "Не меньше одного использования"
	}
	if len(fields) > 0 {
		return nil, apperr.Validation(fields)
	}
	invite := &model.InviteCode{
		OrganizationID: access.Org.ID, Code: code, Label: trimmedOrNil(&label),
		ExpiresAt: expiresAt, MaxUses: maxUses, CreatedBy: &access.Actor.UserID,
	}
	if err := s.orgs.CreateInviteCode(ctx, invite); err != nil {
		if isDuplicate(err) {
			return nil, apperr.Conflict(apperr.CodeCodeTaken, "Такой код уже есть")
		}
		return nil, internal(err)
	}
	s.log.WithField("org_id", access.Org.ID).Info("Invite code created")
	return invite, nil
}

func (s *MembershipService) KnownPhones(ctx context.Context, access OrgAccess) ([]model.KnownMemberPhone, error) {
	if err := access.RequireStaff(); err != nil {
		return nil, err
	}
	phones, err := s.orgs.KnownPhones(ctx, access.Org.ID)
	return phones, internal(err)
}

// ImportPhones разбирает список номеров, вставленный из группы мессенджера,
// и принимает в участники тех, чьи номера уже есть в профилях. Нераспознанные
// строки возвращаются, чтобы лидер увидел, что не прошло.
func (s *MembershipService) ImportPhones(ctx context.Context, access OrgAccess, raw, note string) (*PhoneImport, error) {
	if err := access.RequireStaff(); err != nil {
		return nil, err
	}
	result := &PhoneImport{}
	var phones []string
	seen := map[string]bool{}
	for _, chunk := range phoneChunkSeparators.Split(raw, -1) {
		chunk = strings.TrimSpace(chunk)
		if chunk == "" {
			continue
		}
		candidate := chunk
		if found := phoneCandidate.FindString(chunk); found != "" {
			candidate = found
		}
		phone := textutil.NormalizePhone(candidate)
		if phone == "" {
			rejected := []rune(chunk)
			if len(rejected) > 40 {
				rejected = rejected[:40]
			}
			result.Rejected = append(result.Rejected, string(rejected))
			continue
		}
		if !seen[phone] {
			seen[phone] = true
			phones = append(phones, phone)
		}
	}
	if len(phones) == 0 {
		return result, apperr.Validation(map[string]string{"phones": "Не нашли ни одного номера"})
	}

	err := s.tx.WithinTx(ctx, func(ctx context.Context) error {
		added, err := s.orgs.AddKnownPhones(ctx, access.Org.ID, phones, trimmedOrNil(&note), access.Actor.UserID)
		if err != nil {
			return internal(err)
		}
		result.Added = added
		matched, err := s.members.PromoteByPhones(ctx, access.Org.ID, access.Actor.UserID)
		if err != nil {
			return internal(err)
		}
		result.MatchedNow = matched
		return internal(s.orgs.MarkPhonesMatched(ctx, access.Org.ID))
	})
	if err != nil {
		return nil, err
	}
	s.log.WithFields(logrus.Fields{"org_id": access.Org.ID, "added": result.Added, "matched": result.MatchedNow}).
		Info("Known phones imported")
	return result, nil
}

// MatchPhone - человек вписал телефон, а организация знает этот номер:
// гость становится участником без ручного подтверждения.
func (s *MembershipService) MatchPhone(ctx context.Context, userID uuid.UUID, phone string) error {
	orgIDs, err := s.orgs.OrgsKnowingPhone(ctx, phone)
	if err != nil {
		return internal(err)
	}
	for _, orgID := range orgIDs {
		member, err := s.members.Ensure(ctx, orgID, userID)
		if err != nil {
			return internal(err)
		}
		if member.Status == model.StatusGuest || member.Status == model.StatusPending {
			member.Status = model.StatusMember
			if member.JoinedAt == nil {
				member.JoinedAt = ptr(s.now())
			}
			if member.VerificationMethod == nil {
				member.VerificationMethod = ptr(model.VerifyPhoneMatch)
			}
			if err := s.members.Save(ctx, member); err != nil {
				return internal(err)
			}
		}
		if err := s.orgs.MarkPhonesMatched(ctx, orgID); err != nil {
			return internal(err)
		}
	}
	return nil
}
