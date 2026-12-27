package services

import "errors"

// ValidationError means the user sent bad input. The message is safe to
// show to the user, and the handler turns it into HTTP 400.
type ValidationError struct {
	Message string
}

func (e *ValidationError) Error() string { return e.Message }

func invalid(message string) error { return &ValidationError{Message: message} }

var (
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrEmailTaken         = errors.New("email is already registered")
	ErrServiceLimit       = errors.New("service limit reached")
)
