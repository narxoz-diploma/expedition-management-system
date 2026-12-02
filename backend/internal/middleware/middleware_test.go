package middleware

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/apperr"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/auth"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/dto"
)

func router(t *testing.T) (*gin.Engine, *auth.TokenManager) {
	t.Helper()
	gin.SetMode(gin.TestMode)
	log := logrus.New()
	log.SetOutput(io.Discard)
	tokens := auth.NewTokenManager("test-secret-that-is-long-enough-123456", time.Minute, time.Hour)

	r := gin.New()
	r.Use(RequestID(), Recovery(log), Errors(log))
	api := r.Group("/", Authenticate(tokens))
	api.GET("/public", func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"anonymous": Actor(c) == nil})
	})
	api.GET("/private", RequireAuth(), func(c *gin.Context) {
		c.JSON(http.StatusOK, gin.H{"user": Actor(c).UserID})
	})
	api.GET("/missing", func(c *gin.Context) {
		_ = c.Error(apperr.NotFound(apperr.CodeHikeNotFound, "Событие не найдено"))
	})
	api.GET("/broken", func(c *gin.Context) {
		_ = c.Error(errors.New("connection refused to 10.0.0.5:5432"))
	})
	api.GET("/panic", func(*gin.Context) { panic("boom") })
	return r, tokens
}

func call(r *gin.Engine, path, token string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(http.MethodGet, path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	return w
}

func errorBody(t *testing.T, w *httptest.ResponseRecorder) dto.ErrorBody {
	t.Helper()
	var body dto.ErrorResponse
	require.NoError(t, json.Unmarshal(w.Body.Bytes(), &body))
	return body.Error
}

func TestPublicRouteWorksAnonymously(t *testing.T) {
	r, _ := router(t)
	w := call(r, "/public", "")
	assert.Equal(t, http.StatusOK, w.Code)
	assert.JSONEq(t, `{"anonymous": true}`, w.Body.String())
	assert.NotEmpty(t, w.Header().Get(RequestIDHdr))
}

func TestPrivateRouteNeedsToken(t *testing.T) {
	r, _ := router(t)
	w := call(r, "/private", "")
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Equal(t, apperr.CodeNotAuthed, errorBody(t, w).Code)
}

func TestInvalidTokenIsRejectedEvenOnPublicRoute(t *testing.T) {
	r, _ := router(t)
	w := call(r, "/public", "not-a-token")
	assert.Equal(t, http.StatusUnauthorized, w.Code)
	assert.Equal(t, apperr.CodeInvalidToken, errorBody(t, w).Code)
}

func TestValidTokenSetsActor(t *testing.T) {
	r, tokens := router(t)
	id := uuid.New()
	token, _, err := tokens.IssueAccess(id, "user")
	require.NoError(t, err)

	w := call(r, "/private", token)
	assert.Equal(t, http.StatusOK, w.Code)
	assert.Contains(t, w.Body.String(), id.String())
}

func TestAppErrorKeepsStatusAndCode(t *testing.T) {
	r, _ := router(t)
	w := call(r, "/missing", "")
	assert.Equal(t, http.StatusNotFound, w.Code)
	body := errorBody(t, w)
	assert.Equal(t, apperr.CodeHikeNotFound, body.Code)
	assert.Equal(t, "Событие не найдено", body.Message)
}

func TestUnexpectedErrorDoesNotLeakDetails(t *testing.T) {
	r, _ := router(t)
	w := call(r, "/broken", "")
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Equal(t, apperr.CodeInternal, errorBody(t, w).Code)
	assert.NotContains(t, w.Body.String(), "10.0.0.5", "адрес базы не должен уйти клиенту")
}

func TestPanicBecomesInternalError(t *testing.T) {
	r, _ := router(t)
	w := call(r, "/panic", "")
	assert.Equal(t, http.StatusInternalServerError, w.Code)
	assert.Equal(t, apperr.CodeInternal, errorBody(t, w).Code)
	assert.NotContains(t, w.Body.String(), "boom")
}

func TestCORSAllowsOnlyListedOrigins(t *testing.T) {
	gin.SetMode(gin.TestMode)
	r := gin.New()
	r.Use(CORS([]string{"http://localhost:3000"}))
	r.GET("/x", func(c *gin.Context) { c.Status(http.StatusOK) })

	for origin, allowed := range map[string]bool{"http://localhost:3000": true, "https://evil.example": false} {
		req := httptest.NewRequest(http.MethodGet, "/x", nil)
		req.Header.Set("Origin", origin)
		w := httptest.NewRecorder()
		r.ServeHTTP(w, req)
		assert.Equal(t, allowed, w.Header().Get("Access-Control-Allow-Origin") == origin, origin)
	}
}
