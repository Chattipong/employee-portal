// Package postgres implements the domain repositories on PostgreSQL (pgx).
package postgres

import (
	"context"
	"errors"

	"github.com/employee-portal/catalog-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ pool *pgxpool.Pool }

var (
	_ domain.SkillRepository = (*Repository)(nil)
	_ domain.OrgRepository   = (*Repository)(nil)
)

func NewRepository(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

const uniqueViolation = "23505"

func mapErr(err error) error {
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == uniqueViolation {
		return domain.ErrConflict
	}
	return err
}

func (r *Repository) List(ctx context.Context, includeInactive bool) ([]domain.Skill, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name, COALESCE(description,''), is_active FROM skills
	  WHERE is_active OR $1 ORDER BY lower(name), id`, includeInactive)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Skill, error) {
		var s domain.Skill
		err := row.Scan(&s.ID, &s.Name, &s.Description, &s.IsActive)
		return s, err
	})
}

func (r *Repository) ListPage(ctx context.Context, offset, limit int) ([]domain.Skill, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM skills`).Scan(&total); err != nil {
		return nil, 0, err
	}
	// id breaks ties so pages never overlap or skip rows
	rows, err := r.pool.Query(ctx, `SELECT id, name, COALESCE(description,''), is_active FROM skills
	  ORDER BY created_at DESC, id DESC OFFSET $1 LIMIT $2`, offset, limit)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Skill, error) {
		var s domain.Skill
		err := row.Scan(&s.ID, &s.Name, &s.Description, &s.IsActive)
		return s, err
	})
	return items, total, err
}

func (r *Repository) Create(ctx context.Context, s *domain.Skill) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO skills (id, name, description, is_active) VALUES ($1,$2,NULLIF($3,''),$4)`,
		s.ID, s.Name, s.Description, s.IsActive)
	return mapErr(err)
}

func (r *Repository) Update(ctx context.Context, id string, mutate func(*domain.Skill) error) (*domain.Skill, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	var s domain.Skill
	err = tx.QueryRow(ctx, `SELECT id, name, COALESCE(description,''), is_active FROM skills WHERE id = $1 FOR UPDATE`, id).
		Scan(&s.ID, &s.Name, &s.Description, &s.IsActive)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := mutate(&s); err != nil {
		return nil, err
	}
	if _, err := tx.Exec(ctx, `UPDATE skills SET name=$2, description=NULLIF($3,''), is_active=$4 WHERE id=$1`,
		s.ID, s.Name, s.Description, s.IsActive); err != nil {
		return nil, mapErr(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &s, nil
}

func (r *Repository) ListDepartments(ctx context.Context, includeInactive bool) ([]domain.Department, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, name, COALESCE(description,''), is_active FROM departments
	  WHERE is_active OR $1 ORDER BY lower(name), id`, includeInactive)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Department, error) {
		var d domain.Department
		err := row.Scan(&d.ID, &d.Name, &d.Description, &d.IsActive)
		return d, err
	})
}

func (r *Repository) ListPositions(ctx context.Context, departmentID string, includeInactive bool) ([]domain.Position, error) {
	rows, err := r.pool.Query(ctx, `SELECT id, department_id, name, COALESCE(description,''), is_active FROM positions
	  WHERE (is_active OR $1) AND ($2 = '' OR department_id::text = $2) ORDER BY lower(name), id`, includeInactive, departmentID)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Position, error) {
		var p domain.Position
		err := row.Scan(&p.ID, &p.DepartmentID, &p.Name, &p.Description, &p.IsActive)
		return p, err
	})
}
