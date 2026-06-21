package util

import (
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestContainsXSS(t *testing.T) {
	assert.True(t, ContainsXSS("<p></p>"))
	assert.True(t, ContainsXSS("<script>alert(1)</script>"))
	assert.True(t, ContainsXSS("javascript:alert(1)"))
	assert.True(t, ContainsXSS(`<img onerror="alert(1)">`))
	assert.False(t, ContainsXSS("Alice Smith"))
	assert.False(t, ContainsXSS("O'Brien"))
}

func TestContainsSQLInjection(t *testing.T) {
	assert.True(t, containsClassicSQLInjection("' OR '1'='1"))
	assert.True(t, containsSQLKeywords("select * billing.user;"))
	assert.True(t, containsNameOnlySQLPatterns("select * billing.user;"))
	assert.False(t, containsNameOnlySQLPatterns("Alice Smith"))
	assert.False(t, containsSQLKeywords("Alice Smith"))
	assert.False(t, containsSQLKeywords("O'Brien"))
	assert.NoError(t, validateEmailSafe("alice@example.com"))
}

func TestValidatePasswordRejectsSQL(t *testing.T) {
	assert.Error(t, ValidatePassword("pass'; DROP TABLE users;--"))
	assert.NoError(t, ValidatePassword("password123"))
}

func TestValidateNameRejectsXSSAndSQL(t *testing.T) {
	assert.Error(t, ValidateName("<script>x</script>"))
	assert.Error(t, ValidateName("select * billing.user;"))
	assert.NoError(t, ValidateName("O'Brien"))
}

func TestValidateEmailRejectsSQL(t *testing.T) {
	assert.Error(t, ValidateEmail("admin'; DROP TABLE users;--@x.co"))
	assert.NoError(t, ValidateEmail("alice@example.com"))
}
