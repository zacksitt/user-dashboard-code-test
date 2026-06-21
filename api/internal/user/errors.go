package user

import "errors"

var (
	ErrUserNotFound = errors.New("user not found")
	ErrEmailExists  = errors.New("email already exists")
	ErrUserDeleted  = errors.New("user is deleted")
	ErrForbidden    = errors.New("forbidden")
)
