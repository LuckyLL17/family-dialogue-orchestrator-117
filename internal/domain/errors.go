package domain

import "errors"

var (
	ErrNotFound  = errors.New("resource not found")
	ErrConflict  = errors.New("business conflict")
	ErrForbidden = errors.New("family access forbidden")
	ErrInvalid   = errors.New("invalid input")
	ErrCooldown  = errors.New("topic is in cooldown")
	ErrTaskRetry = errors.New("task scheduled for retry")
)
