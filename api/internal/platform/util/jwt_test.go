package util

import (
	"testing"

	"github.com/google/uuid"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestJWTManager(t *testing.T) {
	mgr := NewJWTManager("test-secret-key", 24)
	userID := uuid.New()

	token, err := mgr.Generate(userID, "test@example.com", "ADMIN")
	require.NoError(t, err)
	require.NotEmpty(t, token)

	claims, err := mgr.Validate(token)
	require.NoError(t, err)
	assert.Equal(t, userID.String(), claims.Subject)
	assert.Equal(t, "test@example.com", claims.Email)
	assert.Equal(t, "ADMIN", claims.Role)

	_, err = mgr.Validate("invalid.token.here")
	assert.Error(t, err)
}
