package domain

import "errors"

// Sentinel errors returned by the domain and application layers.
// Inbound adapters translate them into transport-specific responses.
var (
	ErrNotFound          = errors.New("resource not found")
	ErrValidation        = errors.New("validation error")
	ErrInsufficientStock = errors.New("insufficient stock")
	ErrConflict          = errors.New("resource already exists")
	ErrUnauthenticated   = errors.New("authentication required")
	ErrForbidden         = errors.New("you do not have permission to do this")
	// ErrPasswordChangeRequired is a kind of forbidden: the user must set a new password first.
	ErrPasswordChangeRequired error = &msgError{"you must change your password first", ErrForbidden}
	ErrTooManyAttempts              = errors.New("too many failed attempts, try again in a minute")
)

type msgError struct {
	msg  string
	base error
}

func (e *msgError) Error() string { return e.msg }
func (e *msgError) Unwrap() error { return e.base }

var (
	// ErrInvalidCredentials is returned for a wrong password, an unknown user
	// and an inactive user alike, so the API never reveals which usernames exist.
	ErrInvalidCredentials error = &msgError{"invalid username or password", ErrUnauthenticated}
	// ErrNothingToRefund is returned when every unit of an item was already refunded.
	ErrNothingToRefund error = &msgError{"nothing left to refund for this item", ErrConflict}
)

// ValidationError wraps a human readable message and matches ErrValidation.
type ValidationError struct{ Msg string }

func (e *ValidationError) Error() string { return e.Msg }
func (e *ValidationError) Unwrap() error { return ErrValidation }

func invalid(msg string) error { return &ValidationError{Msg: msg} }
