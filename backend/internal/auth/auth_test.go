package auth

import (
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const secret = "test-secret-that-is-long-enough-123456"

func TestPasswordHashRoundTrip(t *testing.T) {
	hash, err := HashPassword("mountain-2026")
	require.NoError(t, err)
	assert.NotContains(t, hash, "mountain-2026")
	assert.True(t, CheckPassword(hash, "mountain-2026"))
	assert.False(t, CheckPassword(hash, "mountain-2027"))
}

func TestPasswordLongerThanBcryptLimitIsRejected(t *testing.T) {
	_, err := HashPassword(strings.Repeat("a", MaxPasswordBytes+1))
	assert.Error(t, err, "bcrypt молча обрезает хвост, такой пароль принимать нельзя")
}

func TestAccessTokenRoundTrip(t *testing.T) {
	m := NewTokenManager(secret, time.Minute, time.Hour)
	id := uuid.New()

	token, expires, err := m.IssueAccess(id, "admin")
	require.NoError(t, err)
	assert.WithinDuration(t, time.Now().Add(time.Minute), expires, 2*time.Second)

	gotID, role, err := m.ParseAccess(token)
	require.NoError(t, err)
	assert.Equal(t, id, gotID)
	assert.Equal(t, "admin", role)
}

func TestExpiredAccessTokenIsRejected(t *testing.T) {
	m := NewTokenManager(secret, time.Minute, time.Hour)
	m.now = func() time.Time { return time.Now().Add(-2 * time.Minute) }
	token, _, err := m.IssueAccess(uuid.New(), "user")
	require.NoError(t, err)

	m.now = time.Now
	_, _, err = m.ParseAccess(token)
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestForeignSignatureIsRejected(t *testing.T) {
	other := NewTokenManager("another-secret-that-is-long-enough-1", time.Minute, time.Hour)
	token, _, _ := other.IssueAccess(uuid.New(), "admin")

	_, _, err := NewTokenManager(secret, time.Minute, time.Hour).ParseAccess(token)
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestUnsignedTokenIsRejected(t *testing.T) {
	claims := Claims{PlatformRole: "admin", RegisteredClaims: jwt.RegisteredClaims{
		Subject: uuid.NewString(), Issuer: "expedition-api", ExpiresAt: jwt.NewNumericDate(time.Now().Add(time.Hour)),
	}}
	token, err := jwt.NewWithClaims(jwt.SigningMethodNone, claims).SignedString(jwt.UnsafeAllowNoneSignatureType)
	require.NoError(t, err)

	_, _, err = NewTokenManager(secret, time.Minute, time.Hour).ParseAccess(token)
	assert.ErrorIs(t, err, ErrInvalidToken, "токен без подписи с ролью admin не должен проходить")
}

func TestRefreshTokenIsStoredAsHash(t *testing.T) {
	m := NewTokenManager(secret, time.Minute, time.Hour)
	token, hash, expires, err := m.NewRefreshToken()
	require.NoError(t, err)
	assert.NotEqual(t, token, hash)
	assert.Equal(t, HashRefreshToken(token), hash)
	assert.True(t, expires.After(time.Now()))

	other, _, _, _ := m.NewRefreshToken()
	assert.NotEqual(t, token, other)
}
