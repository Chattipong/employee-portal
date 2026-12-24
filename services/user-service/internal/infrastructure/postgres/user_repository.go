package postgres

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"

	"github.com/employee-portal/user-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository struct{ pool *pgxpool.Pool }

var _ domain.UserRepository = (*UserRepository)(nil)

func NewUserRepository(pool *pgxpool.Pool) *UserRepository { return &UserRepository{pool: pool} }

const userColumns = `SELECT id::text, employee_id::text, email, password_hash, role, is_active, created_at, updated_at FROM users`

func (r *UserRepository) one(ctx context.Context, where string, arg any) (*domain.User, error) {
	return scanUser(r.pool.QueryRow(ctx, userColumns+where, arg))
}

func scanUser(row pgx.Row) (*domain.User, error) {
	var u domain.User
	var email string
	err := row.Scan(&u.ID, &u.EmployeeID, &email, &u.PasswordHash, &u.Role, &u.IsActive, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	if u.Email, err = domain.NewEmail(email); err != nil {
		return nil, fmt.Errorf("user %s has an invalid stored email: %w", u.ID, err)
	}
	return &u, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	return r.one(ctx, " WHERE email = $1", email)
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	return r.one(ctx, " WHERE id = $1", id)
}

func (r *UserRepository) Update(ctx context.Context, id string, mutate func(*domain.User) (*domain.Event, error)) (*domain.User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	u, err := scanUser(tx.QueryRow(ctx, userColumns+" WHERE id = $1 FOR UPDATE", id))
	if err != nil {
		return nil, err
	}
	event, err := mutate(u)
	if err != nil || event == nil {
		return u, err
	}
	if _, err = tx.Exec(ctx, `UPDATE users SET email = $2, updated_at = NOW() WHERE id = $1`, u.ID, u.Email.String()); err != nil {
		if isUniqueViolation(err, "users_email_key") {
			return nil, domain.ErrEmailTaken
		}
		return nil, err
	}
	payload, err := json.Marshal(event)
	if err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO outbox_events (id, event_type, aggregate_id, payload) VALUES ($1,$2,$3,$4)`,
		event.ID, event.Type, event.EmployeeID, payload); err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return u, nil
}

func isUniqueViolation(err error, constraint string) bool {
	var pg *pgconn.PgError
	return errors.As(err, &pg) && pg.Code == "23505" && pg.ConstraintName == constraint
}
