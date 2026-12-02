package handler

import (
	"errors"
	"io"
	"net/http"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/dto"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/service"
)

type AdminHandler struct {
	admin    *service.AdminService
	profiles *service.ProfileService
}

func NewAdminHandler(admin *service.AdminService, profiles *service.ProfileService) *AdminHandler {
	return &AdminHandler{admin: admin, profiles: profiles}
}

// Users godoc
// @Summary      Пользователи платформы
// @Description  Поиск по имени и email с пагинацией. Только админ платформы.
// @Tags         admin
// @Produce      json
// @Security     BearerAuth
// @Param        q       query     string  false  "Поиск"
// @Param        limit   query     int     false  "Сколько, до 100"  default(20)
// @Param        offset  query     int     false  "Смещение"         default(0)
// @Success      200     {object}  dto.AdminUserPage
// @Failure      403     {object}  dto.ErrorResponse
// @Router       /admin/users [get]
func (h *AdminHandler) Users(c *gin.Context) {
	limit, offset := service.ClampPage(queryInt(c, "limit", 20), queryInt(c, "offset", 0), 20, 100)
	items, total, err := h.admin.Users(c.Request.Context(), actor(c), c.Query("q"), limit, offset)
	if err != nil {
		fail(c, err)
		return
	}
	c.JSON(http.StatusOK, dto.AdminUserPage{Items: dto.NewAdminUsers(items), Total: total, Limit: limit, Offset: offset})
}

// SetRole godoc
// @Summary      Роль на платформе
// @Description  Последнего админа платформы понизить нельзя.
// @Tags         admin
// @Accept       json
// @Produce      json
// @Security     BearerAuth
// @Param        id    path      string                   true  "Пользователь"
// @Param        body  body      dto.PlatformRoleRequest  true  "user или admin"
// @Success      200   {object}  dto.OKResponse
// @Router       /admin/users/{id}/role [put]
func (h *AdminHandler) SetRole(c *gin.Context) {
	id, valid := uuidParam(c, "id")
	if !valid {
		return
	}
	var req dto.PlatformRoleRequest
	if !bind(c, &req) {
		return
	}
	if err := h.admin.SetPlatformRole(c.Request.Context(), actor(c), id, req.Role); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

// DeleteUser godoc
// @Summary      Удалить пользователя
// @Tags         admin
// @Produce      json
// @Security     BearerAuth
// @Param        id   path      string  true  "Пользователь"
// @Success      200  {object}  dto.OKResponse
// @Router       /admin/users/{id} [delete]
func (h *AdminHandler) DeleteUser(c *gin.Context) {
	id, valid := uuidParam(c, "id")
	if !valid {
		return
	}
	if err := h.profiles.DeleteAccount(c.Request.Context(), actor(c), id); err != nil {
		fail(c, err)
		return
	}
	ok(c)
}

type MediaHandler struct {
	files *service.FileService
}

func NewMediaHandler(files *service.FileService) *MediaHandler {
	return &MediaHandler{files: files}
}

var mediaPrefixes = []string{"photos/", "avatars/", "waivers/"}

// Get godoc
// @Summary      Файл
// @Description  Снимки, аватары и бланки. Ключ объекта приходит в полях url ответов API.
// @Tags         media
// @Produce      octet-stream
// @Param        key  path  string  true  "Ключ объекта"
// @Success      200
// @Failure      404  {object}  dto.ErrorResponse  "FILE_NOT_FOUND"
// @Router       /media/{key} [get]
func (h *MediaHandler) Get(c *gin.Context) {
	key := strings.TrimPrefix(c.Param("key"), "/")
	allowed := false
	for _, prefix := range mediaPrefixes {
		allowed = allowed || strings.HasPrefix(key, prefix)
	}
	if !allowed || strings.Contains(key, "..") {
		fail(c, apperr.NotFound(apperr.CodeFileNotFound, "Файл не найден"))
		return
	}
	obj, err := h.files.Open(c.Request.Context(), key)
	if err != nil {
		fail(c, err)
		return
	}
	defer obj.Body.Close()
	h2 := c.Writer.Header()
	h2.Set("Content-Type", obj.ContentType)
	h2.Set("Content-Length", strconv.FormatInt(obj.Size, 10))
	// Ключ уникален на каждую загрузку: замена файла даёт новый адрес,
	// поэтому кэшировать можно надолго.
	h2.Set("Cache-Control", "public, max-age=31536000, immutable")
	h2.Set("X-Content-Type-Options", "nosniff")
	c.Status(http.StatusOK)
	if _, err := io.Copy(c.Writer, obj.Body); err != nil && !errors.Is(err, io.ErrClosedPipe) {
		_ = c.Error(err)
	}
}
