package application_test

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/application"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type authEnv struct {
	auth     *application.AuthService
	users    *application.UserService
	userRepo *memUsers
	sessions *memSessions
	clock    *mutableClock
}

func newAuthEnv(t *testing.T) authEnv {
	t.Helper()
	ur, sr, c := newMemUsers(), newMemSessions(), newClock()
	us := application.NewUserService(ur, sr, fakeHasher{}, c)
	if _, err := us.Create(context.Background(), application.CreateUserCommand{Username: "Admin", DisplayName: "Admin", Password: "secret-pass", Role: domain.RoleAdmin}); err != nil {
		t.Fatal(err)
	}
	return authEnv{application.NewAuthService(ur, sr, fakeHasher{}, &seqTokens{}, c), us, ur, sr, c}
}

func TestLoginAuthenticateLogout(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	token, user, err := e.auth.Login(ctx, " ADMIN ", "secret-pass")
	if err != nil || user.Username != "admin" || token == "" {
		t.Fatalf("login: %v", err)
	}
	if _, ok := e.sessions.m[token]; ok {
		t.Fatal("the raw token must never be stored")
	}
	if _, ok := e.sessions.m[application.HashToken(token)]; !ok {
		t.Fatal("the token hash must be stored")
	}
	if u, err := e.auth.Authenticate(ctx, token); err != nil || u.ID != user.ID {
		t.Fatalf("authenticate: %v", err)
	}
	if err := e.auth.Logout(ctx, token); err != nil {
		t.Fatal(err)
	}
	if _, err := e.auth.Authenticate(ctx, token); !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatal("session must stop working after logout")
	}
}

func TestLoginFailuresAreIndistinguishable(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	_, _, wrongPw := e.auth.Login(ctx, "admin", "nope")
	_, _, noUser := e.auth.Login(ctx, "ghost", "nope")
	if wrongPw == nil || noUser == nil || wrongPw.Error() != noUser.Error() || !errors.Is(wrongPw, domain.ErrUnauthenticated) {
		t.Fatalf("errors must be identical: %v / %v", wrongPw, noUser)
	}
	active := false
	if _, err := e.users.Create(ctx, application.CreateUserCommand{Username: "bob", DisplayName: "Bob", Password: "bob-secret", Role: domain.RoleCashier}); err != nil {
		t.Fatal(err)
	}
	bob, _ := e.userRepo.GetByUsername(ctx, "bob")
	if _, err := e.users.Update(ctx, 1, application.UpdateUserCommand{ID: bob.ID, Active: &active}); err != nil {
		t.Fatal(err)
	}
	if _, _, err := e.auth.Login(ctx, "bob", "bob-secret"); err == nil || err.Error() != wrongPw.Error() {
		t.Fatalf("inactive user must look like bad credentials: %v", err)
	}
}

func TestLoginThrottling(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	for i := 0; i < 5; i++ {
		if _, _, err := e.auth.Login(ctx, "admin", "bad"); !errors.Is(err, domain.ErrUnauthenticated) {
			t.Fatalf("attempt %d: %v", i, err)
		}
	}
	// locked: even the right password is refused
	if _, _, err := e.auth.Login(ctx, "admin", "secret-pass"); !errors.Is(err, domain.ErrTooManyAttempts) {
		t.Fatalf("expected throttle, got %v", err)
	}
	e.clock.Advance(61 * time.Second)
	if _, _, err := e.auth.Login(ctx, "admin", "secret-pass"); err != nil {
		t.Fatalf("lock must expire: %v", err)
	}
}

func TestSuccessfulLoginResetsFailureCounter(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	for round := 0; round < 3; round++ {
		for i := 0; i < 4; i++ {
			_, _, _ = e.auth.Login(ctx, "admin", "bad")
		}
		if _, _, err := e.auth.Login(ctx, "admin", "secret-pass"); err != nil {
			t.Fatalf("round %d: %v", round, err)
		}
	}
}

func TestSessionExpires(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	token, _, _ := e.auth.Login(ctx, "admin", "secret-pass")
	e.clock.Advance(application.SessionTTL - time.Minute)
	if _, err := e.auth.Authenticate(ctx, token); err != nil {
		t.Fatal("still valid")
	}
	e.clock.Advance(2 * time.Minute)
	if _, err := e.auth.Authenticate(ctx, token); !errors.Is(err, domain.ErrUnauthenticated) {
		t.Fatal("expired session must be rejected")
	}
}

func TestChangePasswordEndsOtherSessions(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	t1, user, _ := e.auth.Login(ctx, "admin", "secret-pass")
	t2, _, _ := e.auth.Login(ctx, "admin", "secret-pass")
	if err := e.auth.ChangePassword(ctx, user.ID, t1, "wrong", "new-password"); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("wrong current password: %v", err)
	}
	if err := e.auth.ChangePassword(ctx, user.ID, t1, "secret-pass", "short"); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("weak password: %v", err)
	}
	if err := e.auth.ChangePassword(ctx, user.ID, t1, "secret-pass", "new-password"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.auth.Authenticate(ctx, t1); err != nil {
		t.Fatal("current session must survive")
	}
	if _, err := e.auth.Authenticate(ctx, t2); err == nil {
		t.Fatal("other sessions must end")
	}
	if _, _, err := e.auth.Login(ctx, "admin", "new-password"); err != nil {
		t.Fatal("new password must work")
	}
}

func TestUserManagementRules(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	cashier := domain.RoleCashier
	no := false

	// cannot demote or deactivate yourself
	if _, err := e.users.Update(ctx, 1, application.UpdateUserCommand{ID: 1, Role: &cashier}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("self demotion: %v", err)
	}
	if _, err := e.users.Update(ctx, 1, application.UpdateUserCommand{ID: 1, Active: &no}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("self deactivation: %v", err)
	}
	// a second admin may demote the first, but never the last admin
	if _, err := e.users.Create(ctx, application.CreateUserCommand{Username: "root2", DisplayName: "Two", Password: "password2", Role: domain.RoleAdmin}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.users.Update(ctx, 2, application.UpdateUserCommand{ID: 1, Role: &cashier}); err != nil {
		t.Fatalf("demote first admin: %v", err)
	}
	if _, err := e.users.Update(ctx, 1, application.UpdateUserCommand{ID: 2, Role: &cashier}); !errors.Is(err, domain.ErrValidation) {
		t.Fatalf("last admin must be protected: %v", err)
	}
	// duplicate username
	if _, err := e.users.Create(ctx, application.CreateUserCommand{Username: "ROOT2", DisplayName: "X", Password: "password2", Role: domain.RoleCashier}); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate: %v", err)
	}
}

func TestPasswordResetAndDeactivationEndSessions(t *testing.T) {
	e := newAuthEnv(t)
	ctx := context.Background()
	if _, err := e.users.Create(ctx, application.CreateUserCommand{Username: "ann", DisplayName: "Ann", Password: "ann-secret", Role: domain.RoleCashier}); err != nil {
		t.Fatal(err)
	}
	token, ann, _ := e.auth.Login(ctx, "ann", "ann-secret")
	pw := "brand-new-pw"
	if _, err := e.users.Update(ctx, 1, application.UpdateUserCommand{ID: ann.ID, NewPassword: &pw}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.auth.Authenticate(ctx, token); err == nil {
		t.Fatal("password reset must end the sessions")
	}
	token, _, err := e.auth.Login(ctx, "ann", pw)
	if err != nil {
		t.Fatal(err)
	}
	no := false
	if _, err := e.users.Update(ctx, 1, application.UpdateUserCommand{ID: ann.ID, Active: &no}); err != nil {
		t.Fatal(err)
	}
	if _, err := e.auth.Authenticate(ctx, token); err == nil {
		t.Fatal("deactivation must end the sessions")
	}
}

func TestBootstrap(t *testing.T) {
	ctx := context.Background()
	mk := func() *application.UserService {
		return application.NewUserService(newMemUsers(), newMemSessions(), fakeHasher{}, newClock())
	}
	res, err := mk().Bootstrap(ctx, application.BootstrapOptions{})
	if err != nil || !res.Created || res.Username != "admin" || len(res.GeneratedPassword) < 12 {
		t.Fatalf("random password: %+v %v", res, err)
	}
	res, _ = mk().Bootstrap(ctx, application.BootstrapOptions{Username: "boss", Password: "boss-password"})
	if res.Username != "boss" || res.GeneratedPassword != "" {
		t.Fatalf("from env: %+v", res)
	}
	svc := mk()
	if _, err := svc.Bootstrap(ctx, application.BootstrapOptions{Demo: true}); err != nil {
		t.Fatal(err)
	}
	if res, _ := svc.Bootstrap(ctx, application.BootstrapOptions{Demo: true}); res.Created {
		t.Fatal("must not bootstrap twice")
	}
}
