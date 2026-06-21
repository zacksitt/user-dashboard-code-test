package util

import (
	"regexp"
	"strings"
)

var (
	xssPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)<\s*/?\s*script`),
		regexp.MustCompile(`(?i)javascript\s*:`),
		regexp.MustCompile(`(?i)on\w+\s*=`),
		regexp.MustCompile(`(?i)<\s*iframe`),
		regexp.MustCompile(`(?i)data\s*:\s*text/html`),
		regexp.MustCompile(`[<>]`),
	}

	sqlKeywordPattern = regexp.MustCompile(`(?i)\b(select|insert|update|delete|drop|truncate|union|alter|create|exec|execute|from|where|join|into|grant|revoke)\b`)
	sqlClassicPatterns = []*regexp.Regexp{
		regexp.MustCompile(`(?i)('\s*or\s*'|"\s*or\s*"|'\s*or\s*1\s*=\s*1|"\s*or\s*"1"\s*=\s*"1)`),
		regexp.MustCompile(`(?i)\bor\b\s+\d+\s*=\s*\d+`),
		regexp.MustCompile(`(?i);\s*(drop|delete|truncate|update|insert|select|union)\b`),
		regexp.MustCompile(`(?i)union\s+(all\s+)?select`),
		regexp.MustCompile(`(?i)--\s`),
		regexp.MustCompile(`(?i)/\*`),
		regexp.MustCompile(`(?i)\bxp_\w+`),
	}

	// Name fields: also block SQL wildcards, terminators, schema.table notation.
	nameOnlySQLPatterns = []*regexp.Regexp{
		regexp.MustCompile(`\*`),
		regexp.MustCompile(`;`),
		regexp.MustCompile(`\b\w+\.\w+\b`),
	}
)

func ContainsXSS(input string) bool {
	for _, pattern := range xssPatterns {
		if pattern.MatchString(input) {
			return true
		}
	}
	return false
}

func containsSQLKeywords(input string) bool {
	return sqlKeywordPattern.MatchString(strings.ToLower(input))
}

func containsClassicSQLInjection(input string) bool {
	lower := strings.ToLower(input)
	for _, pattern := range sqlClassicPatterns {
		if pattern.MatchString(lower) {
			return true
		}
	}
	return false
}

func containsNameOnlySQLPatterns(input string) bool {
	lower := strings.ToLower(input)
	for _, pattern := range nameOnlySQLPatterns {
		if pattern.MatchString(lower) {
			return true
		}
	}
	return false
}

func validateNameSafe(value string) error {
	if ContainsXSS(value) || containsSQLKeywords(value) || containsClassicSQLInjection(value) || containsNameOnlySQLPatterns(value) {
		return fieldInvalidError("name")
	}
	return nil
}

func validateEmailSafe(value string) error {
	if ContainsXSS(value) || containsSQLKeywords(value) || containsClassicSQLInjection(value) {
		return fieldInvalidError("email")
	}
	return nil
}

func validatePasswordSafe(value string) error {
	if ContainsXSS(value) || containsSQLKeywords(value) || containsClassicSQLInjection(value) {
		return fieldInvalidError("password")
	}
	return nil
}

func validateSafeText(value, field string) error {
	switch field {
	case "name":
		return validateNameSafe(value)
	case "email":
		return validateEmailSafe(value)
	case "password":
		return validatePasswordSafe(value)
	default:
		if ContainsXSS(value) || containsSQLKeywords(value) || containsClassicSQLInjection(value) {
			return fieldInvalidError(field)
		}
	}
	return nil
}

func fieldInvalidError(field string) ValidationError {
	switch field {
	case "name":
		return ValidationError{Message: "name contains invalid characters"}
	case "email":
		return ValidationError{Message: "email contains invalid characters"}
	case "password":
		return ValidationError{Message: "password contains invalid characters"}
	default:
		return ValidationError{Message: "validation failed"}
	}
}
