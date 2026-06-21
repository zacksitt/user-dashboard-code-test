package audit

import "errors"

var (
	ErrLogNotFound    = errors.New("log not found")
	ErrInvalidLogID   = errors.New("invalid log id")
)
