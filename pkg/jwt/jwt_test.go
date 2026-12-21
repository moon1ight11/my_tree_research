package jwt

import (
	"my_tree_research/internal/config"
	"testing"
	"time"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestManager_GenerateParse(t *testing.T) {
	m, err := NewManager(config.JWTConfig{
		Secret:   "01234567890123456789012345678901", // 32 байта
		TTLHours: int(time.Hour),
	})
	require.NoError(t, err)

	uid := uuid.New()
	token, err := m.Generate(uid)
	require.NoError(t, err)

	parsed, err := m.Parse(token)
	require.NoError(t, err)
	assert.Equal(t, uid, parsed)
}

func TestManager_ParseExpired(t *testing.T) {
	m, err := NewManager(config.JWTConfig{
		Secret:   "01234567890123456789012345678901",
		TTLHours: int(5 * time.Millisecond), // короткий TTL
	})
	require.NoError(t, err)

	token, err := m.Generate(uuid.New())
	require.NoError(t, err)

	time.Sleep(20 * time.Millisecond) // ждём истечения

	_, err = m.Parse(token)
	assert.ErrorIs(t, err, ErrExpiredToken)
}

func TestManager_ParseInvalid(t *testing.T) {
	m, _ := NewManager(config.JWTConfig{
		Secret:   "01234567890123456789012345678901",
		TTLHours: int(time.Hour),
	})
	_, err := m.Parse("not-a-token")
	assert.ErrorIs(t, err, ErrInvalidToken)
}

func TestNewManager_Validation(t *testing.T) {
	_, err := NewManager(config.JWTConfig{
		Secret:   "short",
		TTLHours: int(time.Hour),
	})
	assert.Error(t, err) // секрет < 32

	_, err = NewManager(config.JWTConfig{
		Secret:   "01234567890123456789012345678901",
		TTLHours: 0,
	})
	assert.Error(t, err) // TTL <= 0

	_, err = NewManager(config.JWTConfig{
		Secret:   "01234567890123456789012345678901",
		TTLHours: int(time.Hour),
	})
	assert.NoError(t, err)
}

func TestManager_ParseWrongSecret(t *testing.T) {
	m1, _ := NewManager(config.JWTConfig{
		Secret:   "01234567890123456789012345678901",
		TTLHours: int(time.Hour),
	})
	m2, _ := NewManager(config.JWTConfig{
		Secret:   "different-secret-0123456789012345678",
		TTLHours: int(time.Hour),
	})

	token, _ := m1.Generate(uuid.New())
	_, err := m2.Parse(token)
	assert.ErrorIs(t, err, ErrInvalidToken)
}
