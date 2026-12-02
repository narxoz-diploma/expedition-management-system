package service

import (
	"bytes"
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/model"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/storage"
)

const (
	maxPhotoBytes  = 8 << 20
	maxAvatarBytes = 2 << 20
	maxWaiverBytes = 10 << 20
	heroPhotos     = 5
	galleryPhotos  = 12
)

// Тип файла определяется по содержимому, а не по имени и заголовку: и то и
// другое присылает клиент, и подделать их ничего не стоит.
var (
	imageTypes  = map[string]string{"image/jpeg": "jpg", "image/png": "png", "image/webp": "webp"}
	waiverTypes = map[string]string{"application/pdf": "pdf", "image/jpeg": "jpg", "image/png": "png"}
)

type Upload struct {
	Data []byte
	Name string
}

func sniff(data []byte, allowed map[string]string, maxBytes int) (string, string, error) {
	if len(data) == 0 {
		return "", "", apperr.BadRequest(apperr.CodeBadFile, "Файл пустой")
	}
	if len(data) > maxBytes {
		return "", "", apperr.BadRequest(apperr.CodeBadFile, fmt.Sprintf("Файл больше %d МБ", maxBytes>>20))
	}
	contentType := http.DetectContentType(data)
	ext, ok := allowed[contentType]
	if !ok {
		return "", "", apperr.BadRequest(apperr.CodeBadFile, "Такой тип файла не подходит")
	}
	return contentType, ext, nil
}

type FileService struct {
	events EventRepository
	orgs   OrganizationRepository
	users  UserRepository
	guard  *EventGuard
	files  FileStorage
	log    logrus.FieldLogger
}

func NewFileService(events EventRepository, orgs OrganizationRepository, users UserRepository,
	guard *EventGuard, files FileStorage, log logrus.FieldLogger) *FileService {
	return &FileService{events: events, orgs: orgs, users: users, guard: guard, files: files, log: log}
}

func (s *FileService) put(ctx context.Context, key string, data []byte, contentType string) error {
	if err := s.files.Put(ctx, key, bytes.NewReader(data), int64(len(data)), contentType); err != nil {
		return apperr.Internal(fmt.Errorf("upload %s: %w", key, err))
	}
	return nil
}

// removeQuietly - строка уже удалена, файл остался: это мусор в хранилище,
// а не повод сказать человеку «не получилось» про то, что получилось.
func (s *FileService) removeQuietly(ctx context.Context, keys ...string) {
	if err := s.files.Delete(ctx, keys...); err != nil {
		s.log.WithError(err).Warn("File left in storage")
	}
}

func (s *FileService) Open(ctx context.Context, key string) (*storage.Object, error) {
	obj, err := s.files.Get(ctx, key)
	if err == storage.ErrNotFound {
		return nil, apperr.NotFound(apperr.CodeFileNotFound, "Файл не найден")
	}
	if err != nil {
		return nil, apperr.Internal(err)
	}
	return obj, nil
}

func (s *FileService) Photos(ctx context.Context, actor *Actor, eventID uuid.UUID) ([]model.EventPhoto, error) {
	event, err := s.guard.Load(ctx, eventID)
	if err != nil {
		return nil, err
	}
	ok, err := s.guard.CanView(ctx, actor, event)
	if err != nil {
		return nil, err
	}
	if !ok {
		return nil, errEventNotFound()
	}
	photos, err := s.events.Photos(ctx, eventID)
	return photos, internal(err)
}

// AddPhoto - снимок и его превью. Уменьшает их браузер лидера, сервер
// только проверяет, что пришло изображение нужного размера.
func (s *FileService) AddPhoto(ctx context.Context, actor *Actor, eventID uuid.UUID, full, thumb Upload) (*model.EventPhoto, error) {
	if _, err := s.guard.RequireLeader(ctx, actor, eventID); err != nil {
		return nil, err
	}
	fullType, ext, err := sniff(full.Data, imageTypes, maxPhotoBytes)
	if err != nil {
		return nil, err
	}
	thumbType, thumbExt, err := sniff(thumb.Data, imageTypes, maxPhotoBytes)
	if err != nil {
		return nil, err
	}
	id := uuid.New()
	photo := &model.EventPhoto{
		EventID:    eventID,
		FileKey:    fmt.Sprintf("photos/%s/%s.%s", eventID, id, ext),
		ThumbKey:   fmt.Sprintf("photos/%s/%s-thumb.%s", eventID, id, thumbExt),
		UploadedBy: &actor.UserID,
	}
	if err := s.put(ctx, photo.FileKey, full.Data, fullType); err != nil {
		return nil, err
	}
	if err := s.put(ctx, photo.ThumbKey, thumb.Data, thumbType); err != nil {
		s.removeQuietly(ctx, photo.FileKey)
		return nil, err
	}
	order, err := s.events.NextPhotoOrder(ctx, eventID)
	if err == nil {
		photo.SortOrder = order
		err = s.events.CreatePhoto(ctx, photo)
	}
	if err != nil {
		s.removeQuietly(ctx, photo.FileKey, photo.ThumbKey)
		return nil, internal(err)
	}
	s.log.WithFields(logrus.Fields{"event_id": eventID, "photo_id": photo.ID}).Info("Photo uploaded")
	return photo, nil
}

func (s *FileService) photoForLeader(ctx context.Context, actor *Actor, photoID uuid.UUID) (*model.EventPhoto, error) {
	photo, err := s.events.FindPhoto(ctx, photoID)
	if err != nil {
		return nil, notFoundOr(err, apperr.CodePhotoNotFound, "Снимок не найден")
	}
	if _, err := s.guard.RequireLeader(ctx, actor, photo.EventID); err != nil {
		return nil, err
	}
	return photo, nil
}

func (s *FileService) DeletePhoto(ctx context.Context, actor *Actor, photoID uuid.UUID) error {
	photo, err := s.photoForLeader(ctx, actor, photoID)
	if err != nil {
		return err
	}
	if err := s.events.DeletePhoto(ctx, photoID); err != nil {
		return internal(err)
	}
	s.removeQuietly(ctx, photo.FileKey, photo.ThumbKey)
	s.log.WithField("photo_id", photoID).Info("Photo deleted")
	return nil
}

func (s *FileService) SetPhotoFeatured(ctx context.Context, actor *Actor, photoID uuid.UUID, featured bool) error {
	if _, err := s.photoForLeader(ctx, actor, photoID); err != nil {
		return err
	}
	if err := s.events.SetPhotoFeatured(ctx, photoID, featured); err != nil {
		return internal(err)
	}
	s.log.WithFields(logrus.Fields{"photo_id": photoID, "featured": featured}).Info("Photo featured changed")
	return nil
}

// ReorderPhotos - первый снимок и есть обложка, порядок задаёт лидер.
func (s *FileService) ReorderPhotos(ctx context.Context, actor *Actor, eventID uuid.UUID, ids []uuid.UUID) error {
	if _, err := s.guard.RequireLeader(ctx, actor, eventID); err != nil {
		return err
	}
	if err := s.events.SetPhotoOrder(ctx, eventID, ids); err != nil {
		return internal(err)
	}
	s.log.WithField("event_id", eventID).Info("Photos reordered")
	return nil
}

// HeroPhotos - отмеченные снимки для шапки главной. Если отмеченных нет,
// берём последний снимок, чтобы шапка не была пустой.
func (s *FileService) HeroPhotos(ctx context.Context, access OrgAccess) ([]model.EventPhoto, error) {
	photos, err := s.events.OrgPhotos(ctx, access.Org.ID, true, heroPhotos)
	if err != nil {
		return nil, internal(err)
	}
	if len(photos) > 0 {
		return photos, nil
	}
	photos, err = s.events.OrgPhotos(ctx, access.Org.ID, false, 1)
	return photos, internal(err)
}

func (s *FileService) RecentPhotos(ctx context.Context, access OrgAccess) ([]model.EventPhoto, error) {
	photos, err := s.events.OrgPhotos(ctx, access.Org.ID, false, galleryPhotos)
	return photos, internal(err)
}

func (s *FileService) SetAvatar(ctx context.Context, actor *Actor, file Upload) (string, error) {
	if err := requireActor(actor); err != nil {
		return "", err
	}
	contentType, ext, err := sniff(file.Data, imageTypes, maxAvatarBytes)
	if err != nil {
		return "", err
	}
	user, err := s.users.FindByID(ctx, actor.UserID)
	if err != nil {
		return "", notFoundOr(err, apperr.CodeUserNotFound, "Пользователь не найден")
	}
	key := fmt.Sprintf("avatars/%s/%s.%s", actor.UserID, uuid.New(), ext)
	if err := s.put(ctx, key, file.Data, contentType); err != nil {
		return "", err
	}
	if err := s.users.UpdateAvatar(ctx, actor.UserID, &key); err != nil {
		s.removeQuietly(ctx, key)
		return "", internal(err)
	}
	if user.AvatarKey != nil {
		s.removeQuietly(ctx, *user.AvatarKey)
	}
	s.log.WithField("user_id", actor.UserID).Info("Avatar updated")
	return key, nil
}

func (s *FileService) WaiverForms(ctx context.Context, access OrgAccess) ([]model.WaiverForm, error) {
	forms, err := s.orgs.WaiverForms(ctx, access.Org.ID)
	return forms, internal(err)
}

func (s *FileService) WaiverForm(ctx context.Context, access OrgAccess, kind string) (*model.WaiverForm, error) {
	forms, err := s.WaiverForms(ctx, access)
	if err != nil {
		return nil, err
	}
	for i := range forms {
		if forms[i].Kind == kind {
			return &forms[i], nil
		}
	}
	return nil, apperr.NotFound(apperr.CodeFileNotFound, "Бланк ещё не загружен")
}

// SetWaiverForm - бланк расписки на всю организацию. Загружает любой лидер:
// бланк меняют раз в год, и упирать это в одного человека незачем.
func (s *FileService) SetWaiverForm(ctx context.Context, access OrgAccess, kind string, file Upload) (*model.WaiverForm, error) {
	if err := access.RequireStaff(); err != nil {
		return nil, err
	}
	if kind != "adult" && kind != "minor" {
		return nil, apperr.BadRequest(apperr.CodeBadRequest, "Вид бланка: adult или minor")
	}
	contentType, ext, err := waiverType(file)
	if err != nil {
		return nil, err
	}
	previous, err := s.WaiverForm(ctx, access, kind)
	if err != nil && !apperr.HasCode(err, apperr.CodeFileNotFound) {
		return nil, err
	}
	form := &model.WaiverForm{
		OrganizationID: access.Org.ID, Kind: kind,
		FileKey:    fmt.Sprintf("waivers/%s/%s-%s.%s", access.Org.ID, kind, uuid.New(), ext),
		UploadedBy: &access.Actor.UserID,
	}
	if err := s.put(ctx, form.FileKey, file.Data, contentType); err != nil {
		return nil, err
	}
	if err := s.orgs.SaveWaiverForm(ctx, form); err != nil {
		s.removeQuietly(ctx, form.FileKey)
		return nil, internal(err)
	}
	if previous != nil {
		s.removeQuietly(ctx, previous.FileKey)
	}
	s.log.WithFields(logrus.Fields{"org_id": access.Org.ID, "kind": kind}).Info("Waiver form uploaded")
	return form, nil
}

func (s *FileService) RemoveWaiverForm(ctx context.Context, access OrgAccess, kind string) error {
	if err := access.RequireStaff(); err != nil {
		return err
	}
	previous, err := s.WaiverForm(ctx, access, kind)
	if apperr.HasCode(err, apperr.CodeFileNotFound) {
		return nil
	}
	if err != nil {
		return err
	}
	if err := s.orgs.DeleteWaiverForm(ctx, access.Org.ID, kind); err != nil {
		return internal(err)
	}
	s.removeQuietly(ctx, previous.FileKey)
	s.log.WithFields(logrus.Fields{"org_id": access.Org.ID, "kind": kind}).Info("Waiver form removed")
	return nil
}

// waiverType - PDF и картинки узнаются по содержимому. Бланки в Word
// содержимое не выдаёт: docx - это zip, doc - контейнер OLE, и одной
// сигнатуры мало, поэтому для них сверяется ещё и расширение.
func waiverType(file Upload) (string, string, error) {
	contentType, ext, err := sniff(file.Data, waiverTypes, maxWaiverBytes)
	if err == nil || len(file.Data) == 0 || len(file.Data) > maxWaiverBytes {
		return contentType, ext, err
	}
	name := strings.ToLower(file.Name)
	switch {
	case strings.HasSuffix(name, ".docx") && bytes.HasPrefix(file.Data, []byte("PK\x03\x04")):
		return "application/vnd.openxmlformats-officedocument.wordprocessingml.document", "docx", nil
	case strings.HasSuffix(name, ".doc") && bytes.HasPrefix(file.Data, []byte{0xD0, 0xCF, 0x11, 0xE0}):
		return "application/msword", "doc", nil
	}
	return "", "", err
}
