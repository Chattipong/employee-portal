// Package postgres implements domain repositories on PostgreSQL (pgx).
package postgres

import (
	"context"
	"encoding/json"
	"errors"

	"github.com/employee-portal/employee-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type EmployeeRepository struct{ pool *pgxpool.Pool }

var _ domain.EmployeeRepository = (*EmployeeRepository)(nil)

func NewEmployeeRepository(pool *pgxpool.Pool) *EmployeeRepository {
	return &EmployeeRepository{pool: pool}
}

type querier interface {
	QueryRow(ctx context.Context, sql string, args ...any) pgx.Row
	Query(ctx context.Context, sql string, args ...any) (pgx.Rows, error)
}

const selectEmployee = `SELECT id, employee_code, first_name, last_name,
  COALESCE(email,''), COALESCE(mobile_phone,''), COALESCE(address,''), COALESCE(photo_url,''),
  COALESCE(department_id::text,''), COALESCE(position_id::text,''), created_at, updated_at
  FROM employees WHERE id = $1`

func load(ctx context.Context, q querier, id, suffix string) (*domain.Employee, error) {
	var e domain.Employee
	err := q.QueryRow(ctx, selectEmployee+suffix, id).Scan(
		&e.ID, &e.EmployeeCode, &e.FirstName, &e.LastName, &e.Email, &e.MobilePhone, &e.Address,
		&e.PhotoURL, &e.DepartmentID, &e.PositionID, &e.CreatedAt, &e.UpdatedAt)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrEmployeeNotFound
	}
	if err != nil {
		return nil, err
	}
	rows, err := q.Query(ctx, `SELECT skill_id::text FROM employee_skills WHERE employee_id = $1 ORDER BY created_at, skill_id`, id)
	if err != nil {
		return nil, err
	}
	e.SkillIDs, err = pgx.CollectRows(rows, pgx.RowTo[string])
	if err != nil {
		return nil, err
	}
	return &e, nil
}

func (r *EmployeeRepository) FindByID(ctx context.Context, id string) (*domain.Employee, error) {
	return load(ctx, r.pool, id, "")
}

func (r *EmployeeRepository) Update(ctx context.Context, id string, mutate func(*domain.Employee) (*domain.Event, error)) (*domain.Employee, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }() // no-op after commit

	e, err := load(ctx, tx, id, " FOR UPDATE")
	if err != nil {
		return nil, err
	}
	event, err := mutate(e)
	if err != nil || event == nil {
		return e, err
	}
	_, err = tx.Exec(ctx, `UPDATE employees SET email = NULLIF($2,''), mobile_phone = NULLIF($3,''),
	  address = NULLIF($4,''), photo_url = NULLIF($5,''), updated_at = $6 WHERE id = $1`,
		e.ID, e.Email, e.MobilePhone, e.Address, e.PhotoURL, e.UpdatedAt)
	if err != nil {
		return nil, err
	}
	if err := syncSkills(ctx, tx, e); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(event)
	if err != nil {
		return nil, err
	}
	_, err = tx.Exec(ctx, `INSERT INTO outbox_events (id, event_type, aggregate_id, payload) VALUES ($1,$2,$3,$4)`,
		event.ID, event.Type, event.EmployeeID, payload)
	if err != nil {
		return nil, err
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return e, nil
}

type execer interface {
	Exec(ctx context.Context, sql string, args ...any) (pgconn.CommandTag, error)
}

// syncSkills makes employee_skills match e.SkillIDs (existing rows are kept).
func syncSkills(ctx context.Context, q execer, e *domain.Employee) error {
	ids := e.SkillIDs
	if ids == nil {
		ids = []string{} // a NULL array would make the DELETE match nothing
	}
	if _, err := q.Exec(ctx, `DELETE FROM employee_skills WHERE employee_id = $1 AND NOT (skill_id = ANY($2::uuid[]))`, e.ID, ids); err != nil {
		return err
	}
	_, err := q.Exec(ctx, `INSERT INTO employee_skills (id, employee_id, skill_id)
	  SELECT gen_random_uuid(), $1, s FROM unnest($2::uuid[]) AS s
	  ON CONFLICT (employee_id, skill_id) DO NOTHING`, e.ID, ids)
	return err
}
