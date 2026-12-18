package domain

import (
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

type Role string

const (
	RoleAdmin   Role = "admin"
	RoleCashier Role = "cashier"
)

func (r Role) Valid() bool { return r == RoleAdmin || r == RoleCashier }

const MinPasswordLength = 8

var usernamePattern = regexp.MustCompile(`^[a-z0-9._-]{3,32}$`)

// User is someone who can sign in. PasswordHash never leaves the backend.
type User struct {
	ID           int64
	Username     string
	DisplayName  string
	Role         Role
	Active       bool
	PasswordHash string
	CreatedAt    time.Time
	// MustChangePassword restricts the session to changing the password (FR-150).
	MustChangePassword bool
}

// Validate normalizes and checks the user's identity fields.
func (u *User) Validate() error {
	u.Username = strings.ToLower(strings.TrimSpace(u.Username))
	u.DisplayName = strings.TrimSpace(u.DisplayName)
	switch {
	case !usernamePattern.MatchString(u.Username):
		return invalid("username must have 3-32 characters: letters, digits, dot, underscore or hyphen")
	case u.DisplayName == "" || utf8.RuneCountInString(u.DisplayName) > 60:
		return invalid("display name is required (max 60 characters)")
	case !u.Role.Valid():
		return invalid("role must be admin or cashier")
	}
	return nil
}

func ValidatePassword(pw string) error {
	if utf8.RuneCountInString(pw) < MinPasswordLength {
		return invalid("password must have at least 8 characters")
	}
	if len(pw) > 72 { // bcrypt limit
		return invalid("password must have at most 72 bytes")
	}
	return nil
}

func (u User) IsAdmin() bool { return u.Role == RoleAdmin }

// Session is a server-side login. Only the hash of the token is stored.
type Session struct {
	TokenHash string
	UserID    int64
	ExpiresAt time.Time
	CreatedAt time.Time
}

func (s Session) Expired(now time.Time) bool { return !now.Before(s.ExpiresAt) }
