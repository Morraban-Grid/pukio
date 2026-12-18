package application

import (
	"context"
	"crypto/rand"
	"encoding/base64"

	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type UserService struct {
	users    UserRepository
	sessions SessionRepository
	hasher   PasswordHasher
	clock    Clock
}

func NewUserService(u UserRepository, s SessionRepository, h PasswordHasher, c Clock) *UserService {
	return &UserService{users: u, sessions: s, hasher: h, clock: c}
}

func (s *UserService) Create(ctx context.Context, cmd CreateUserCommand) (domain.User, error) {
	u := domain.User{Username: cmd.Username, DisplayName: cmd.DisplayName, Role: cmd.Role, Active: true, CreatedAt: s.clock.Now(), MustChangePassword: cmd.MustChangePassword}
	if err := u.Validate(); err != nil {
		return domain.User{}, err
	}
	if err := domain.ValidatePassword(cmd.Password); err != nil {
		return domain.User{}, err
	}
	var err error
	if u.PasswordHash, err = s.hasher.Hash(cmd.Password); err != nil {
		return domain.User{}, err
	}
	if err := s.users.Create(ctx, &u); err != nil {
		return domain.User{}, err
	}
	return u, nil
}

func (s *UserService) List(ctx context.Context) ([]domain.User, error) { return s.users.List(ctx) }

func (s *UserService) Update(ctx context.Context, actorID int64, cmd UpdateUserCommand) (domain.User, error) {
	u, err := s.users.GetByID(ctx, cmd.ID)
	if err != nil {
		return domain.User{}, err
	}
	wasActiveAdmin := u.Active && u.IsAdmin()
	endSessions := false

	if cmd.DisplayName != nil {
		u.DisplayName = *cmd.DisplayName
	}
	if cmd.Role != nil {
		u.Role = *cmd.Role
	}
	if cmd.Active != nil {
		endSessions = endSessions || (u.Active && !*cmd.Active)
		u.Active = *cmd.Active
	}
	if err := u.Validate(); err != nil {
		return domain.User{}, err
	}
	if cmd.ID == actorID && (!u.Active || !u.IsAdmin()) {
		return domain.User{}, &domain.ValidationError{Msg: "you cannot deactivate or demote yourself"}
	}
	if wasActiveAdmin && !(u.Active && u.IsAdmin()) {
		n, err := s.users.CountActiveAdmins(ctx)
		if err != nil {
			return domain.User{}, err
		}
		if n <= 1 {
			return domain.User{}, &domain.ValidationError{Msg: "at least one active admin is required"}
		}
	}
	if cmd.NewPassword != nil {
		if err := domain.ValidatePassword(*cmd.NewPassword); err != nil {
			return domain.User{}, err
		}
		if u.PasswordHash, err = s.hasher.Hash(*cmd.NewPassword); err != nil {
			return domain.User{}, err
		}
		u.MustChangePassword = true // an admin knows the password they set (FR-150)
		endSessions = true
	}
	if err := s.users.Update(ctx, &u); err != nil {
		return domain.User{}, err
	}
	if endSessions {
		if err := s.sessions.DeleteByUser(ctx, u.ID, ""); err != nil {
			return domain.User{}, err
		}
	}
	return u, nil
}

// Bootstrap creates the first users when the system has none.
func (s *UserService) Bootstrap(ctx context.Context, o BootstrapOptions) (BootstrapResult, error) {
	n, err := s.users.Count(ctx)
	if err != nil || n > 0 {
		return BootstrapResult{}, err
	}
	if o.Demo {
		if _, err := s.Create(ctx, CreateUserCommand{Username: "admin", DisplayName: "Demo Admin", Password: "admin123", Role: domain.RoleAdmin}); err != nil {
			return BootstrapResult{}, err
		}
		if _, err := s.Create(ctx, CreateUserCommand{Username: "cashier", DisplayName: "Demo Cashier", Password: "cashier123", Role: domain.RoleCashier}); err != nil {
			return BootstrapResult{}, err
		}
		return BootstrapResult{Created: true, Username: "admin"}, nil
	}
	username, password, generated := o.Username, o.Password, ""
	if username == "" {
		username = "admin"
	}
	if password == "" {
		raw := make([]byte, 12)
		if _, err := rand.Read(raw); err != nil {
			return BootstrapResult{}, err
		}
		password = base64.RawURLEncoding.EncodeToString(raw)
		generated = password
	}
	if _, err := s.Create(ctx, CreateUserCommand{Username: username, DisplayName: "Administrator", Password: password, Role: domain.RoleAdmin, MustChangePassword: true}); err != nil {
		return BootstrapResult{}, err
	}
	return BootstrapResult{Created: true, Username: username, GeneratedPassword: generated}, nil
}
