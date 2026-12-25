package postgres

import (
	"context"
	"errors"

	"github.com/employee-portal/catalog-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

const foreignKeyViolation = "23503"

const (
	departmentColumns = `id, name, COALESCE(description,''), is_active`
	positionColumns   = `id, department_id, name, COALESCE(description,''), is_active`
)

func scanDepartment(row pgx.CollectableRow) (d domain.Department, err error) {
	err = row.Scan(&d.ID, &d.Name, &d.Description, &d.IsActive)
	return d, err
}

func scanPosition(row pgx.CollectableRow) (p domain.Position, err error) {
	err = row.Scan(&p.ID, &p.DepartmentID, &p.Name, &p.Description, &p.IsActive)
	return p, err
}

// page runs a count and one newest-first page. table and columns are constants of this file.
func page[T any](ctx context.Context, r *Repository, table, columns string, scan pgx.RowToFunc[T], offset, limit int) ([]T, int, error) {
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM `+table).Scan(&total); err != nil {
		return nil, 0, err
	}
	rows, err := r.pool.Query(ctx, `SELECT `+columns+` FROM `+table+` ORDER BY created_at DESC, id DESC OFFSET $1 LIMIT $2`, offset, limit)
	if err != nil {
		return nil, 0, err
	}
	items, err := pgx.CollectRows(rows, scan)
	return items, total, err
}

// update loads one row under a lock, lets mutate change it, and saves it.
func update[T any](ctx context.Context, r *Repository, table, columns string, scan pgx.RowToFunc[T], id string,
	mutate func(*T) error, values func(T) (name, description string, active bool)) (*T, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return nil, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, `SELECT `+columns+` FROM `+table+` WHERE id = $1 FOR UPDATE`, id)
	if err != nil {
		return nil, err
	}
	item, err := pgx.CollectExactlyOneRow(rows, scan)
	if errors.Is(err, pgx.ErrNoRows) {
		return nil, domain.ErrNotFound
	}
	if err != nil {
		return nil, err
	}
	if err := mutate(&item); err != nil {
		return nil, err
	}
	name, description, active := values(item)
	if _, err := tx.Exec(ctx, `UPDATE `+table+` SET name=$2, description=NULLIF($3,''), is_active=$4 WHERE id=$1`,
		id, name, description, active); err != nil {
		return nil, mapErr(err)
	}
	if err := tx.Commit(ctx); err != nil {
		return nil, err
	}
	return &item, nil
}

func (r *Repository) PageDepartments(ctx context.Context, offset, limit int) ([]domain.Department, int, error) {
	return page(ctx, r, "departments", departmentColumns, scanDepartment, offset, limit)
}

func (r *Repository) PagePositions(ctx context.Context, offset, limit int) ([]domain.Position, int, error) {
	return page(ctx, r, "positions", positionColumns, scanPosition, offset, limit)
}

func (r *Repository) CreateDepartment(ctx context.Context, d *domain.Department) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO departments (id, name, description, is_active) VALUES ($1,$2,NULLIF($3,''),$4)`,
		d.ID, d.Name, d.Description, d.IsActive)
	return mapErr(err)
}

func (r *Repository) CreatePosition(ctx context.Context, p *domain.Position) error {
	_, err := r.pool.Exec(ctx, `INSERT INTO positions (id, department_id, name, description, is_active) VALUES ($1,$2,$3,NULLIF($4,''),$5)`,
		p.ID, p.DepartmentID, p.Name, p.Description, p.IsActive)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == foreignKeyViolation {
		return &domain.ValidationError{Field: "departmentId", Message: "department does not exist"}
	}
	return mapErr(err)
}

func (r *Repository) UpdateDepartment(ctx context.Context, id string, mutate func(*domain.Department) error) (*domain.Department, error) {
	return update(ctx, r, "departments", departmentColumns, scanDepartment, id, mutate,
		func(d domain.Department) (string, string, bool) { return d.Name, d.Description, d.IsActive })
}

func (r *Repository) UpdatePosition(ctx context.Context, id string, mutate func(*domain.Position) error) (*domain.Position, error) {
	return update(ctx, r, "positions", positionColumns, scanPosition, id, mutate,
		func(p domain.Position) (string, string, bool) { return p.Name, p.Description, p.IsActive })
}
