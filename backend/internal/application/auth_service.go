package application

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"strings"
	"sync"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

const (
	SessionTTL    = 12 * time.Hour
	maxFailures   = 5
	lockDuration  = time.Minute
	failureMemory = 15 * time.Minute
)

// HashToken is how session tokens are stored: only this digest is persisted.
func HashToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

type failState struct {
	count       int
	last        time.Time
	lockedUntil time.Time
}

type AuthService struct {
	users    UserRepository
	sessions SessionRepository
	hasher   PasswordHasher
	tokens   TokenGenerator
	clock    Clock

	mu        sync.Mutex
	fails     map[string]*failState
	dummyHash string // compared when the user does not exist, to keep timing similar
}

func NewAuthService(u UserRepository, s SessionRepository, h PasswordHasher, t TokenGenerator, c Clock) *AuthService {
	dummy, _ := h.Hash("pukio-timing-equalizer")
	return &AuthService{users: u, sessions: s, hasher: h, tokens: t, clock: c,
		fails: map[string]*failState{}, dummyHash: dummy}
}

func (s *AuthService) Login(ctx context.Context, username, password string) (string, domain.User, error) {
	username = strings.ToLower(strings.TrimSpace(username))
	now := s.clock.Now()
	if s.locked(username, now) {
		return "", domain.User{}, domain.ErrTooManyAttempts
	}

	user, err := s.users.GetByUsername(ctx, username)
	switch {
	case errors.Is(err, domain.ErrNotFound):
		_ = s.hasher.Compare(s.dummyHash, password)
		s.fail(username, now)
		return "", domain.User{}, domain.ErrInvalidCredentials
	case err != nil:
		return "", domain.User{}, err
	}
	if s.hasher.Compare(user.PasswordHash, password) != nil || !user.Active {
		s.fail(username, now)
		return "", domain.User{}, domain.ErrInvalidCredentials
	}

	s.mu.Lock()
	delete(s.fails, username)
	s.mu.Unlock()

	token, err := s.tokens.New()
	if err != nil {
		return "", domain.User{}, err
	}
	_ = s.sessions.DeleteExpired(ctx, now)
	err = s.sessions.Create(ctx, domain.Session{TokenHash: HashToken(token), UserID: user.ID,
		CreatedAt: now, ExpiresAt: now.Add(SessionTTL)})
	if err != nil {
		return "", domain.User{}, err
	}
	return token, user, nil
}

func (s *AuthService) Logout(ctx context.Context, token string) error {
	return s.sessions.DeleteByTokenHash(ctx, HashToken(token))
}

func (s *AuthService) Authenticate(ctx context.Context, token string) (domain.User, error) {
	if token == "" {
		return domain.User{}, domain.ErrUnauthenticated
	}
	hash := HashToken(token)
	sess, err := s.sessions.GetByTokenHash(ctx, hash)
	if errors.Is(err, domain.ErrNotFound) {
		return domain.User{}, domain.ErrUnauthenticated
	}
	if err != nil {
		return domain.User{}, err
	}
	if sess.Expired(s.clock.Now()) {
		_ = s.sessions.DeleteByTokenHash(ctx, hash)
		return domain.User{}, domain.ErrUnauthenticated
	}
	user, err := s.users.GetByID(ctx, sess.UserID)
	if err != nil || !user.Active {
		return domain.User{}, domain.ErrUnauthenticated
	}
	return user, nil
}

func (s *AuthService) ChangePassword(ctx context.Context, userID int64, currentToken, current, next string) error {
	user, err := s.users.GetByID(ctx, userID)
	if err != nil {
		return err
	}
	if s.hasher.Compare(user.PasswordHash, current) != nil {
		return &domain.ValidationError{Msg: "current password is incorrect"}
	}
	if err := domain.ValidatePassword(next); err != nil {
		return err
	}
	if s.hasher.Compare(user.PasswordHash, next) == nil {
		return &domain.ValidationError{Msg: "the new password must be different from the current one"}
	}
	user.MustChangePassword = false
	if user.PasswordHash, err = s.hasher.Hash(next); err != nil {
		return err
	}
	if err := s.users.Update(ctx, &user); err != nil {
		return err
	}
	return s.sessions.DeleteByUser(ctx, userID, HashToken(currentToken))
}

func (s *AuthService) locked(username string, now time.Time) bool {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.fails[username]
	return f != nil && now.Before(f.lockedUntil)
}

func (s *AuthService) fail(username string, now time.Time) {
	s.mu.Lock()
	defer s.mu.Unlock()
	f := s.fails[username]
	if f == nil || now.Sub(f.last) > failureMemory {
		f = &failState{}
		s.fails[username] = f
	}
	f.count++
	f.last = now
	if f.count >= maxFailures {
		f.lockedUntil = now.Add(lockDuration)
		f.count = 0
	}
}
