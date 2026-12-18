package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"time"

	"github.com/Morraban-Grid/pukio/backend/internal/application"
	"github.com/Morraban-Grid/pukio/backend/internal/domain"
)

type UserRepository struct{ db *sql.DB }

func NewUserRepository(db *sql.DB) *UserRepository { return &UserRepository{db: db} }

var _ application.UserRepository = (*UserRepository)(nil)

const userCols = "id, username, display_name, role, active, password_hash, created_at, must_change_password"

func scanUser(sc interface{ Scan(...any) error }) (domain.User, error) {
	var u domain.User
	var role, created string
	var active, must int
	err := sc.Scan(&u.ID, &u.Username, &u.DisplayName, &role, &active, &u.PasswordHash, &created, &must)
	u.Role, u.Active, u.MustChangePassword = domain.Role(role), active == 1, must == 1
	u.CreatedAt, _ = time.Parse(time.RFC3339, created)
	return u, err
}

func (r *UserRepository) Create(ctx context.Context, u *domain.User) error {
	res, err := exec(ctx, r.db).ExecContext(ctx,
		`INSERT INTO users (username, display_name, role, active, password_hash, created_at, must_change_password) VALUES (?,?,?,?,?,?,?)`,
		u.Username, u.DisplayName, string(u.Role), boolInt(u.Active), u.PasswordHash, u.CreatedAt.Format(time.RFC3339), boolInt(u.MustChangePassword))
	if isUnique(err) {
		return domain.ErrConflict
	}
	if err != nil {
		return err
	}
	u.ID, err = res.LastInsertId()
	return err
}

func (r *UserRepository) Update(ctx context.Context, u *domain.User) error {
	res, err := exec(ctx, r.db).ExecContext(ctx,
		`UPDATE users SET display_name=?, role=?, active=?, password_hash=?, must_change_password=? WHERE id=?`,
		u.DisplayName, string(u.Role), boolInt(u.Active), u.PasswordHash, boolInt(u.MustChangePassword), u.ID)
	if err != nil {
		return err
	}
	if n, _ := res.RowsAffected(); n == 0 {
		return domain.ErrNotFound
	}
	return nil
}

func (r *UserRepository) one(ctx context.Context, where string, arg any) (domain.User, error) {
	u, err := scanUser(exec(ctx, r.db).QueryRowContext(ctx, "SELECT "+userCols+" FROM users WHERE "+where, arg))
	if errors.Is(err, sql.ErrNoRows) {
		return u, domain.ErrNotFound
	}
	return u, err
}

func (r *UserRepository) GetByID(ctx context.Context, id int64) (domain.User, error) {
	return r.one(ctx, "id=?", id)
}

func (r *UserRepository) GetByUsername(ctx context.Context, username string) (domain.User, error) {
	return r.one(ctx, "username=?", username)
}

func (r *UserRepository) List(ctx context.Context) ([]domain.User, error) {
	rows, err := exec(ctx, r.db).QueryContext(ctx, "SELECT "+userCols+" FROM users ORDER BY username")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := []domain.User{}
	for rows.Next() {
		u, err := scanUser(rows)
		if err != nil {
			return nil, err
		}
		out = append(out, u)
	}
	return out, rows.Err()
}

func (r *UserRepository) count(ctx context.Context, where string) (n int, err error) {
	err = exec(ctx, r.db).QueryRowContext(ctx, "SELECT COUNT(*) FROM users"+where).Scan(&n)
	return
}

func (r *UserRepository) Count(ctx context.Context) (int, error) { return r.count(ctx, "") }

func (r *UserRepository) CountActiveAdmins(ctx context.Context) (int, error) {
	return r.count(ctx, " WHERE role='admin' AND active=1")
}

// SessionRepository stores sessions by token hash.
type SessionRepository struct{ db *sql.DB }

func NewSessionRepository(db *sql.DB) *SessionRepository { return &SessionRepository{db: db} }

var _ application.SessionRepository = (*SessionRepository)(nil)

func (r *SessionRepository) Create(ctx context.Context, s domain.Session) error {
	_, err := exec(ctx, r.db).ExecContext(ctx,
		`INSERT INTO sessions (token_hash, user_id, expires_at, created_at) VALUES (?,?,?,?)`,
		s.TokenHash, s.UserID, s.ExpiresAt.Format(time.RFC3339), s.CreatedAt.Format(time.RFC3339))
	return err
}

func (r *SessionRepository) GetByTokenHash(ctx context.Context, hash string) (domain.Session, error) {
	var s domain.Session
	var exp, created string
	err := exec(ctx, r.db).QueryRowContext(ctx,
		`SELECT token_hash, user_id, expires_at, created_at FROM sessions WHERE token_hash=?`, hash).
		Scan(&s.TokenHash, &s.UserID, &exp, &created)
	if errors.Is(err, sql.ErrNoRows) {
		return s, domain.ErrNotFound
	}
	s.ExpiresAt, _ = time.Parse(time.RFC3339, exp)
	s.CreatedAt, _ = time.Parse(time.RFC3339, created)
	return s, err
}

func (r *SessionRepository) DeleteByTokenHash(ctx context.Context, hash string) error {
	_, err := exec(ctx, r.db).ExecContext(ctx, "DELETE FROM sessions WHERE token_hash=?", hash)
	return err
}

func (r *SessionRepository) DeleteByUser(ctx context.Context, userID int64, keepHash string) error {
	_, err := exec(ctx, r.db).ExecContext(ctx, "DELETE FROM sessions WHERE user_id=? AND token_hash<>?", userID, keepHash)
	return err
}

func (r *SessionRepository) DeleteExpired(ctx context.Context, now time.Time) error {
	_, err := exec(ctx, r.db).ExecContext(ctx, "DELETE FROM sessions WHERE expires_at<?", now.Format(time.RFC3339))
	return err
}
