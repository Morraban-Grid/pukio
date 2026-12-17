package domain

import "errors"

// Sentinel errors returned by the domain and application layers.
// Inbound adapters translate them into transport-specific responses.
var (
	ErrNotFound          = errors.New("resource not found")
	ErrValidation        = errors.New("validation error")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrConflict          = errors.New("resource already exists")
)

// ValidationError wraps a human readable message and matches ErrValidation.
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }
func (e *ValidationError) Unwrap() error { return ErrValidation }

func invalid(msg string) error { return &ValidationError{Msg: msg} }
