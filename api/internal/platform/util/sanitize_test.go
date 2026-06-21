package util

import (
	"strings"
	"testing"
	"unicode/utf8"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestSanitizeName(t *testing.T) {
	assert.Equal(t, "Alice Smith", SanitizeName("  Alice   Smith  "))
	assert.Equal(t, "Bob", SanitizeName("Bob\x00\x1F"))
}

func TestSanitizeEmail(t *testing.T) {
	assert.Equal(t, "alice@example.com", SanitizeEmail("  Alice@Example.COM "))
}

func TestPrepareName(t *testing.T) {
	name, err := PrepareName("  Alice   Smith  ")
	require.NoError(t, err)
	assert.Equal(t, "Alice Smith", name)

	_, err = PrepareName("   ")
	require.Error(t, err)
	assert.Equal(t, "name is required", err.Error())
}

func TestPrepareEmail(t *testing.T) {
	email, err := PrepareEmail("  Alice@Example.COM ")
	require.NoError(t, err)
	assert.Equal(t, "alice@example.com", email)

	_, err = PrepareEmail("not-an-email")
	require.Error(t, err)
	assert.Equal(t, "email must be a valid email address", err.Error())
}

func TestValidateName(t *testing.T) {
	assert.NoError(t, ValidateName("Alice"))
	assert.Error(t, ValidateName(""))
	assert.Error(t, ValidateName(SanitizeName("   ")))
	assert.Error(t, ValidateName("<script>alert(1)</script>"))
	assert.Error(t, ValidateName("' OR '1'='1"))
	assert.NoError(t, ValidateName("O'Brien"))

	longName := strings.Repeat("日", 101)
	assert.Equal(t, 101, utf8.RuneCountInString(longName))
	assert.Error(t, ValidateName(longName))
}

func TestValidateEmail(t *testing.T) {
	assert.NoError(t, ValidateEmail("a@b.co"))
	assert.Error(t, ValidateEmail(""))
	assert.Error(t, ValidateEmail("ab"))
	assert.Error(t, ValidateEmail("invalid"))
	assert.Error(t, ValidateEmail("a@@b.co"))
	assert.Error(t, ValidateEmail(strings.Repeat("a", 101)+"@b.co"))
}

func TestValidatePassword(t *testing.T) {
	assert.NoError(t, ValidatePassword("password123"))
	assert.Error(t, ValidatePassword(""))
	assert.Error(t, ValidatePassword("short"))
}

func TestValidateLoginPassword(t *testing.T) {
	assert.NoError(t, ValidateLoginPassword("x"))
	assert.Error(t, ValidateLoginPassword(""))
}
