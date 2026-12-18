package application_test

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/application"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

// ---- clock ----

type mutableClock struct{ now time.Time }

func (c *mutableClock) Now() time.Time          { return c.now }
func (c *mutableClock) Advance(d time.Duration) { c.now = c.now.Add(d) }

func newClock() *mutableClock {
	return &mutableClock{now: time.Date(2026, 1, 2, 10, 0, 0, 0, time.UTC)}
}

// ---- security ----

type fakeHasher struct{}

func (fakeHasher) Hash(p string) (string, error) { return "hash:" + p, nil }
func (fakeHasher) Compare(h, p string) error {
	if h != "hash:"+p {
		return errors.New("mismatch")
	}
	return nil
}

type seqTokens struct{ n int }

func (t *seqTokens) New() (string, error) {
	t.n++
	return "token-" + string(rune('a'+t.n)), nil
}

// ---- users and sessions ----

type memUsers struct {
	m    map[int64]domain.User
	next int64
}

func newMemUsers() *memUsers { return &memUsers{m: map[int64]domain.User{}} }

func (r *memUsers) Create(_ context.Context, u *domain.User) error {
	for _, x := range r.m {
		if x.Username == u.Username {
			return domain.ErrConflict
		}
	}
	r.next++
	u.ID = r.next
	r.m[u.ID] = *u
	return nil
}
func (r *memUsers) Update(_ context.Context, u *domain.User) error { r.m[u.ID] = *u; return nil }
func (r *memUsers) GetByID(_ context.Context, id int64) (domain.User, error) {
	u, ok := r.m[id]
	if !ok {
		return u, domain.ErrNotFound
	}
	return u, nil
}
func (r *memUsers) GetByUsername(_ context.Context, name string) (domain.User, error) {
	for _, u := range r.m {
		if u.Username == strings.ToLower(name) {
			return u, nil
		}
	}
	return domain.User{}, domain.ErrNotFound
}
func (r *memUsers) List(context.Context) ([]domain.User, error) { return nil, nil }
func (r *memUsers) Count(context.Context) (int, error)          { return len(r.m), nil }
func (r *memUsers) CountActiveAdmins(context.Context) (int, error) {
	n := 0
	for _, u := range r.m {
		if u.Active && u.IsAdmin() {
			n++
		}
	}
	return n, nil
}

type memSessions struct{ m map[string]domain.Session }

func newMemSessions() *memSessions { return &memSessions{m: map[string]domain.Session{}} }

func (r *memSessions) Create(_ context.Context, s domain.Session) error {
	r.m[s.TokenHash] = s
	return nil
}
func (r *memSessions) GetByTokenHash(_ context.Context, h string) (domain.Session, error) {
	s, ok := r.m[h]
	if !ok {
		return s, domain.ErrNotFound
	}
	return s, nil
}
func (r *memSessions) DeleteByTokenHash(_ context.Context, h string) error {
	delete(r.m, h)
	return nil
}
func (r *memSessions) DeleteByUser(_ context.Context, id int64, keep string) error {
	for h, s := range r.m {
		if s.UserID == id && h != keep {
			delete(r.m, h)
		}
	}
	return nil
}
func (r *memSessions) DeleteExpired(_ context.Context, now time.Time) error {
	for h, s := range r.m {
		if s.Expired(now) {
			delete(r.m, h)
		}
	}
	return nil
}

// ---- refunds ----

type memRefunds struct{ list []domain.Refund }

func (r *memRefunds) Save(_ context.Context, rf *domain.Refund) error {
	rf.ID = int64(len(r.list) + 1)
	r.list = append(r.list, *rf)
	return nil
}
func (r *memRefunds) ListBySale(_ context.Context, id int64) ([]domain.Refund, error) {
	var out []domain.Refund
	for _, x := range r.list {
		if x.SaleID == id {
			out = append(out, x)
		}
	}
	return out, nil
}
func (r *memRefunds) ListBySales(ctx context.Context, ids []int64) (map[int64][]domain.Refund, error) {
	out := map[int64][]domain.Refund{}
	for _, id := range ids {
		l, _ := r.ListBySale(ctx, id)
		if len(l) > 0 {
			out[id] = l
		}
	}
	return out, nil
}

var _ application.RefundRepository = (*memRefunds)(nil)
