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

const selectUser = `SELECT id::text, employee_code, email, password_hash, role, is_active, first_name, last_name,
  COALESCE(mobile_phone,''), COALESCE(address,''), COALESCE(photo_url,''),
  COALESCE(department_id::text,''), COALESCE(position_id::text,''), created_at, updated_at FROM users`

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

// loadUser reads the whole aggregate: the row and its skills.
func loadUser(ctx context.Context, q querier, where string, arg any) (*domain.User, error) {
	var u domain.User
	var email string
	err := q.QueryRow(ctx, selectUser+where, arg).Scan(&u.ID, &u.EmployeeCode, &email, &u.PasswordHash, &u.Role, &u.IsActive,
		&u.FirstName, &u.LastName, &u.MobilePhone, &u.Address, &u.PhotoURL, &u.DepartmentID, &u.PositionID, &u.CreatedAt, &u.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrUserNotFound
	}
	if err != nil {
		return nil, err
	}
	if u.Email, err = domain.NewEmail(email); err != nil {
		return nil, fmt.Errorf("user %s has an invalid stored email: %w", u.ID, err)
	}
	rows, err := q.Query(ctx, `SELECT skill_id::text FROM user_skills WHERE user_id = $1 ORDER BY created_at, skill_id`, u.ID)
	if err != nil {
		return nil, err
	}
	if u.SkillIDs, err = pgx.CollectRows(rows, pgx.RowTo[string]); err != nil {
		return nil, err
	}
	return &u, nil
}

func (r *UserRepository) FindByEmail(ctx context.Context, email string) (*domain.User, error) {
	return loadUser(ctx, r.pool, " WHERE email = $1", email)
}

func (r *UserRepository) FindByID(ctx context.Context, id string) (*domain.User, error) {
	return loadUser(ctx, r.pool, " WHERE id = $1", id)
}

func (r *UserRepository) Update(ctx context.Context, id string, mutate func(*domain.User) (*domain.Event, error)) (*domain.User, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	u, err := loadUser(ctx, tx, " WHERE id = $1 FOR UPDATE", id)
	if err != nil {
		return nil, err
	}
	event, err := mutate(u)
	if err != nil || event == nil {
		return u, err
	}
	if _, err = tx.Exec(ctx, `UPDATE users SET email = $2, mobile_phone = NULLIF($3,''),
	  address = NULLIF($4,''), photo_url = NULLIF($5,''), updated_at = $6,
	  department_id = NULLIF($7,'')::uuid, position_id = NULLIF($8,'')::uuid WHERE id = $1`,
		u.ID, u.Email.String(), u.MobilePhone, u.Address, u.PhotoURL, u.UpdatedAt, u.DepartmentID, u.PositionID); err != nil {
		if isUniqueViolation(err, "users_email_key") {
			return nil, domain.ErrEmailTaken
		}
		return nil, err
	}
	if err := syncSkills(ctx, tx, u); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(event)
	if err != nil {
		return nil, err
	}
	if _, err = tx.Exec(ctx, `INSERT INTO outbox_events (id, event_type, aggregate_id, payload) VALUES ($1,$2,$3,$4)`,
		event.ID, event.Type, event.UserID, payload); err != nil {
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

// syncSkills makes user_skills match u.SkillIDs (existing rows are kept).
func syncSkills(ctx context.Context, tx pgx.Tx, u *domain.User) error {
	ids := u.SkillIDs
	if ids == nil {
		ids = []string{} // a NULL array would make the DELETE match nothing
	}
	if _, err := tx.Exec(ctx, `DELETE FROM user_skills WHERE user_id = $1 AND NOT (skill_id = ANY($2::uuid[]))`, u.ID, ids); err != nil {
		return err
	}
	_, err := tx.Exec(ctx, `INSERT INTO user_skills (id, user_id, skill_id)
	  SELECT gen_random_uuid(), $1, s FROM unnest($2::uuid[]) AS s
	  ON CONFLICT (user_id, skill_id) DO NOTHING`, u.ID, ids)
	return err
}
