package util

import (
	"strings"
	"unicode/utf8"

	"github.com/go-playground/validator/v10"
)

var emailValidator = validator.New()

type ValidationError struct {
	Message string
}

func (e ValidationError) Error() string {
	return e.Message
}

func SanitizeName(s string) string {
	s = strings.TrimSpace(s)
	s = strings.Map(func(r rune) rune {
		if r < 32 || r == 127 {
			return -1
		}
		return r
	}, s)
	return strings.Join(strings.Fields(s), " ")
}

func SanitizeEmail(s string) string {
	return strings.ToLower(strings.TrimSpace(s))
}

func PrepareName(raw string) (string, error) {
	name := SanitizeName(raw)
	if err := ValidateName(name); err != nil {
		return "", err
	}
	return name, nil
}

func PrepareEmail(raw string) (string, error) {
	email := SanitizeEmail(raw)
	if err := ValidateEmail(email); err != nil {
		return "", err
	}
	return email, nil
}

func ValidateName(name string) error {
	if name == "" {
		return ValidationError{Message: "name is required"}
	}
	if err := validateSafeText(name, "name"); err != nil {
		return err
	}
	length := utf8.RuneCountInString(name)
	if length < 1 || length > 100 {
		return ValidationError{Message: "name must be between 1 and 100 characters"}
	}
	return nil
}

func ValidateEmail(email string) error {
	if email == "" {
		return ValidationError{Message: "email is required"}
	}
	if err := validateSafeText(email, "email"); err != nil {
		return err
	}
	length := len(email)
	if length < 3 || length > 100 {
		return ValidationError{Message: "email must be between 3 and 100 characters"}
	}
	if err := emailValidator.Var(email, "email"); err != nil {
		return ValidationError{Message: "email must be a valid email address"}
	}
	return nil
}

func ValidatePassword(password string) error {
	if password == "" {
		return ValidationError{Message: "password is required"}
	}
	if err := validateSafeText(password, "password"); err != nil {
		return err
	}
	if len(password) < 8 {
		return ValidationError{Message: "password must be at least 8 characters"}
	}
	return nil
}

func ValidateLoginPassword(password string) error {
	if password == "" {
		return ValidationError{Message: "password is required"}
	}
	return nil
}
