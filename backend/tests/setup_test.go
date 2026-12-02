//go:build integration

// Интеграционные и API-тесты: настоящий Postgres в Docker (testcontainers),
// схема из migrations, HTTP через тот же роутер, что в бою. Запуск:
//
//	go test -tags integration -count=1 ./tests/...
package tests

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"os"
	"sync"
	"testing"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/sirupsen/logrus"
	"github.com/stretchr/testify/require"
	"github.com/testcontainers/testcontainers-go"
	tcpostgres "github.com/testcontainers/testcontainers-go/modules/postgres"
	"github.com/testcontainers/testcontainers-go/wait"
	"gorm.io/gorm"

	"github.com/narxoz-diploma/expedition-management-system/backend/internal/app"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/auth"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/database"
	"github.com/narxoz-diploma/expedition-management-system/backend/internal/storage"
	"github.com/narxoz-diploma/expedition-management-system/backend/migrations"
)

var (
	server *httptest.Server
	db     *gorm.DB
)

func TestMain(m *testing.M) {
	os.Exit(run(m))
}

func run(m *testing.M) int {
	ctx := context.Background()
	container, err := tcpostgres.Run(ctx, "postgres:17-alpine",
		tcpostgres.WithDatabase("expedition"),
		tcpostgres.WithUsername("expedition"),
		tcpostgres.WithPassword("expedition"),
		testcontainers.WithWaitStrategy(
			wait.ForLog("database system is ready to accept connections").WithOccurrence(2).WithStartupTimeout(60*time.Second)),
	)
	if err != nil {
		fmt.Println("не удалось поднять Postgres:", err)
		return 1
	}
	defer func() { _ = container.Terminate(ctx) }()

	dsn, err := container.ConnectionString(ctx, "sslmode=disable")
	if err != nil {
		fmt.Println(err)
		return 1
	}
	if db, err = database.Open(dsn); err != nil {
		fmt.Println(err)
		return 1
	}
	if err := database.Migrate(db, migrations.FS); err != nil {
		fmt.Println(err)
		return 1
	}

	gin.SetMode(gin.TestMode)
	log := logrus.New()
	log.SetOutput(io.Discard)
	server = httptest.NewServer(app.NewRouter(app.Options{
		DB:     db,
		Files:  newMemoryStorage(),
		Tokens: auth.NewTokenManager("integration-secret-long-enough-0123456789", 15*time.Minute, time.Hour),
		Log:    log,
	}))
	defer server.Close()

	return m.Run()
}

// memoryStorage - хранилище файлов в памяти. MinIO здесь не проверяется:
// тесты про правила и базу, а не про S3.
type memoryStorage struct {
	mu    sync.Mutex
	files map[string][]byte
	types map[string]string
}

func newMemoryStorage() *memoryStorage {
	return &memoryStorage{files: map[string][]byte{}, types: map[string]string{}}
}

func (s *memoryStorage) Put(_ context.Context, key string, body io.Reader, _ int64, contentType string) error {
	data, err := io.ReadAll(body)
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.files[key], s.types[key] = data, contentType
	return nil
}

func (s *memoryStorage) Get(_ context.Context, key string) (*storage.Object, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	data, ok := s.files[key]
	if !ok {
		return nil, storage.ErrNotFound
	}
	return &storage.Object{Body: io.NopCloser(bytes.NewReader(data)), Size: int64(len(data)), ContentType: s.types[key]}, nil
}

func (s *memoryStorage) Delete(_ context.Context, keys ...string) error {
	s.mu.Lock()
	defer s.mu.Unlock()
	for _, key := range keys {
		delete(s.files, key)
	}
	return nil
}

// client - HTTP-клиент одного пользователя с его токеном.
type client struct {
	t     *testing.T
	token string
}

type response struct {
	Status int
	Body   []byte
}

func (r response) decode(t *testing.T, into any) {
	t.Helper()
	require.NoError(t, json.Unmarshal(r.Body, into), string(r.Body))
}

func (r response) code(t *testing.T) string {
	t.Helper()
	var body struct {
		Error struct{ Code string } `json:"error"`
	}
	r.decode(t, &body)
	return body.Error.Code
}

func (c *client) do(method, path string, body any) response {
	c.t.Helper()
	var reader io.Reader
	if body != nil {
		data, err := json.Marshal(body)
		require.NoError(c.t, err)
		reader = bytes.NewReader(data)
	}
	req, err := http.NewRequest(method, server.URL+"/api/v1"+path, reader)
	require.NoError(c.t, err)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	res, err := http.DefaultClient.Do(req)
	require.NoError(c.t, err)
	defer res.Body.Close()
	data, err := io.ReadAll(res.Body)
	require.NoError(c.t, err)
	return response{Status: res.StatusCode, Body: data}
}

type tokens struct {
	AccessToken  string `json:"accessToken"`
	RefreshToken string `json:"refreshToken"`
	User         struct {
		ID string `json:"id"`
	} `json:"user"`
}

var userCounter struct {
	sync.Mutex
	n int
}

// signUp регистрирует нового пользователя с уникальной почтой и телефоном.
func signUp(t *testing.T, name string) (*client, tokens) {
	t.Helper()
	userCounter.Lock()
	userCounter.n++
	n := userCounter.n
	userCounter.Unlock()

	anon := &client{t: t}
	res := anon.do(http.MethodPost, "/auth/register", map[string]string{
		"email": fmt.Sprintf("user%d-%d@example.com", n, time.Now().UnixNano()), "password": "mountain-2026", "fullName": name,
	})
	require.Equal(t, http.StatusCreated, res.Status, string(res.Body))
	var tk tokens
	res.decode(t, &tk)
	return &client{t: t, token: tk.AccessToken}, tk
}

// completeProfile заполняет анкету: без неё запись на событие закрыта.
func completeProfile(t *testing.T, c *client, n int) {
	t.Helper()
	res := c.do(http.MethodPut, "/me/profile", map[string]any{
		"fullName": "Участник Тестовый", "phone": fmt.Sprintf("+7701%07d", n), "birthDate": "2000-01-15",
		"fitnessLevel": 2, "emergencyName": "Близкий Человек", "emergencyPhone": fmt.Sprintf("+7702%07d", n),
		"emergencyIsParent": false,
	})
	require.Equal(t, http.StatusOK, res.Status, string(res.Body))
}

type created struct {
	ID   string `json:"id"`
	Slug string `json:"slug"`
}

// newOrgWithEvent - админ, его организация и опубликованное событие.
func newOrgWithEvent(t *testing.T, capacity int, newcomers bool) (*client, created, created) {
	t.Helper()
	admin, _ := signUp(t, "Админ Организации")
	var org created
	res := admin.do(http.MethodPost, "/orgs", map[string]any{"name": fmt.Sprintf("Клуб %d", time.Now().UnixNano())})
	require.Equal(t, http.StatusCreated, res.Status, string(res.Body))
	res.decode(t, &org)

	var event created
	res = admin.do(http.MethodPost, "/orgs/"+org.Slug+"/events", map[string]any{
		"title": "Кок-Жайляу", "category": 2, "capacity": capacity, "openToNewcomers": newcomers,
		"startsAt": time.Now().Add(7 * 24 * time.Hour).UTC().Format(time.RFC3339),
	})
	require.Equal(t, http.StatusCreated, res.Status, string(res.Body))
	res.decode(t, &event)

	res = admin.do(http.MethodPost, "/events/"+event.ID+"/publish", nil)
	require.Equal(t, http.StatusOK, res.Status, string(res.Body))
	return admin, org, event
}
