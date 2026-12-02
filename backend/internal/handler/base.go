// Package handler - HTTP-слой: разобрать запрос, позвать сервис, отдать
// JSON. Бизнес-правил и проверок прав здесь нет, они в сервисах.
package handler

import (
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/dto"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/middleware"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/service"
)

const (
	accessKey     = "org_access"
	maxUploadSize = 12 << 20
)

// fail отдаёт ошибку общему обработчику (middleware.Errors).
func fail(c *gin.Context, err error) {
	_ = c.Error(err)
	c.Abort()
}

func actor(c *gin.Context) *service.Actor { return middleware.Actor(c) }

func orgAccess(c *gin.Context) service.OrgAccess {
	access, _ := c.Get(accessKey)
	a, _ := access.(service.OrgAccess)
	return a
}

// OrgAccess находит организацию по :org и членство вошедшего в ней.
func OrgAccess(orgs *service.OrganizationService) gin.HandlerFunc {
	return func(c *gin.Context) {
		access, err := orgs.Access(c.Request.Context(), actor(c), c.Param("org"))
		if err != nil {
			fail(c, err)
			return
		}
		c.Set(accessKey, access)
		c.Next()
	}
}

func uuidParam(c *gin.Context, name string) (uuid.UUID, bool) {
	id, err := uuid.Parse(c.Param(name))
	if err != nil {
		fail(c, apperr.BadRequest(apperr.CodeBadRequest, "Неверный идентификатор: "+name))
		return uuid.Nil, false
	}
	return id, true
}

func bind(c *gin.Context, body any) bool {
	if err := c.ShouldBindJSON(body); err != nil {
		fail(c, apperr.BadRequest(apperr.CodeValidation, "Тело запроса не разобрано: проверьте поля и их типы"))
		return false
	}
	return true
}

func queryInt(c *gin.Context, name string, fallback int) int {
	if v, err := strconv.Atoi(c.Query(name)); err == nil {
		return v
	}
	return fallback
}

func queryIntPtr(c *gin.Context, name string) *int {
	if v, err := strconv.Atoi(c.Query(name)); err == nil {
		return &v
	}
	return nil
}

func ok(c *gin.Context) {
	c.JSON(http.StatusOK, dto.OKResponse{OK: true})
}

// formFile читает файл из multipart-формы целиком: размеры здесь небольшие,
// а тип проверяется по первым байтам содержимого.
func formFile(c *gin.Context, field string) (service.Upload, bool) {
	header, err := c.FormFile(field)
	if err != nil {
		fail(c, apperr.BadRequest(apperr.CodeBadFile, "Нет файла в поле "+field))
		return service.Upload{}, false
	}
	if header.Size > maxUploadSize {
		fail(c, apperr.BadRequest(apperr.CodeBadFile, "Файл слишком большой"))
		return service.Upload{}, false
	}
	file, err := header.Open()
	if err != nil {
		fail(c, apperr.Internal(err))
		return service.Upload{}, false
	}
	defer file.Close()
	data, err := io.ReadAll(io.LimitReader(file, maxUploadSize+1))
	if err != nil {
		fail(c, apperr.Internal(err))
		return service.Upload{}, false
	}
	return service.Upload{Data: data, Name: header.Filename}, true
}
