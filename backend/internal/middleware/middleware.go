// Package middleware - общий конвейер запроса: id запроса, журнал, перехват
// паники, ошибки в едином формате, проверка токена и CORS.
package middleware

import (
	"errors"
	"net/http"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/dto"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/service"
)

const (
	requestIDKey = "request_id"
	actorKey     = "actor"
	RequestIDHdr = "X-Request-ID"
)

func RequestID() gin.HandlerFunc {
	return func(c *gin.Context) {
		id := c.GetHeader(RequestIDHdr)
		if id == "" || len(id) > 64 {
			id = uuid.NewString()
		}
		c.Set(requestIDKey, id)
		c.Header(RequestIDHdr, id)
		c.Next()
	}
}

func RequestIDOf(c *gin.Context) string { return c.GetString(requestIDKey) }

// Logger пишет строку на каждый запрос. Тело и заголовки не пишутся: там
// токены, пароли и телефоны.
func Logger(log logrus.FieldLogger) gin.HandlerFunc {
	return func(c *gin.Context) {
		start := time.Now()
		c.Next()
		status := c.Writer.Status()
		entry := log.WithFields(logrus.Fields{
			"request_id": RequestIDOf(c),
			"method":     c.Request.Method,
			"path":       c.FullPath(),
			"status":     status,
			"duration":   time.Since(start).Milliseconds(),
		})
		switch {
		case status >= 500:
			entry.Error("Request failed")
		case c.Request.Method == http.MethodGet:
			entry.Debug("Request")
		default:
			entry.Info("Request")
		}
	}
}

// Recovery превращает панику в ответ 500 общего вида: стек уходит в лог,
// а не клиенту.
func Recovery(log logrus.FieldLogger) gin.HandlerFunc {
	return gin.CustomRecovery(func(c *gin.Context, recovered any) {
		log.WithFields(logrus.Fields{"request_id": RequestIDOf(c), "panic": recovered}).Error("Panic recovered")
		writeError(c, apperr.Internal(errors.New("panic")))
	})
}

// Errors - единая обработка ошибок. Хендлер кладёт ошибку в c.Error и
// выходит, ответ собирается здесь. Внутренние причины видит только лог.
func Errors(log logrus.FieldLogger) gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}
		err := c.Errors.Last().Err
		appErr, ok := apperr.As(err)
		if !ok {
			appErr = apperr.Internal(err)
		}
		entry := log.WithFields(logrus.Fields{"request_id": RequestIDOf(c), "code": appErr.Code})
		if appErr.Status >= 500 {
			entry.WithError(err).Error("Internal error")
		} else {
			entry.Debug(appErr.Message)
		}
		writeError(c, appErr)
	}
}

func writeError(c *gin.Context, err *apperr.Error) {
	c.AbortWithStatusJSON(err.Status, dto.ErrorResponse{Error: dto.ErrorBody{
		Code: err.Code, Message: err.Message, Fields: err.Fields,
	}})
}

type TokenParser interface {
	ParseAccess(raw string) (uuid.UUID, string, error)
}

// Authenticate читает токен, если он есть. Без токена запрос идёт дальше
// анонимом, с испорченным - отклоняется: фронт по 401 обновит токен, а
// молча считать такого человека гостем значило бы показать ему чужой экран.
func Authenticate(tokens TokenParser) gin.HandlerFunc {
	return func(c *gin.Context) {
		header := c.GetHeader("Authorization")
		if header == "" {
			c.Next()
			return
		}
		raw, found := strings.CutPrefix(header, "Bearer ")
		if !found {
			writeError(c, apperr.Unauthorized(apperr.CodeInvalidToken, "Неверный заголовок авторизации"))
			return
		}
		userID, role, err := tokens.ParseAccess(strings.TrimSpace(raw))
		if err != nil {
			writeError(c, apperr.Unauthorized(apperr.CodeInvalidToken, "Токен недействителен или истёк"))
			return
		}
		c.Set(actorKey, &service.Actor{UserID: userID, PlatformRole: role})
		c.Next()
	}
}

func RequireAuth() gin.HandlerFunc {
	return func(c *gin.Context) {
		if Actor(c) == nil {
			writeError(c, apperr.Unauthorized(apperr.CodeNotAuthed, "Нужно войти"))
			return
		}
		c.Next()
	}
}

func Actor(c *gin.Context) *service.Actor {
	actor, _ := c.Get(actorKey)
	a, _ := actor.(*service.Actor)
	return a
}

func CORS(origins []string) gin.HandlerFunc {
	allowed := map[string]bool{}
	for _, o := range origins {
		allowed[o] = true
	}
	return func(c *gin.Context) {
		origin := c.GetHeader("Origin")
		if allowed[origin] {
			h := c.Writer.Header()
			h.Set("Access-Control-Allow-Origin", origin)
			h.Set("Vary", "Origin")
			h.Set("Access-Control-Allow-Methods", "GET, POST, PUT, PATCH, DELETE, OPTIONS")
			h.Set("Access-Control-Allow-Headers", "Authorization, Content-Type, X-Request-ID")
			h.Set("Access-Control-Max-Age", "600")
		}
		if c.Request.Method == http.MethodOptions {
			c.AbortWithStatus(http.StatusNoContent)
			return
		}
		c.Next()
	}
}
