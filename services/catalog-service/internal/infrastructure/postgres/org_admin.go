package postgres

import (
	"context"
	"errors"
	"fmt"
	"strings"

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

// likePattern turns a search text into a contains-pattern for ILIKE; %, _ and \ in the text match themselves.
func likePattern(search string) string {
	return "%" + strings.NewReplacer(`\`, `\\`, `%`, `\%`, `_`, `\_`).Replace(search) + "%"
}

// page runs a count and one newest-first page of the rows matching search. table, columns and
// match are constants of this file; match is a condition on $1 (the pattern) that is true for every row when search is "".
func page[T any](ctx context.Context, r *Repository, table, columns, match string, scan pgx.RowToFunc[T], search string, offset, limit int) ([]T, int, error) {
	where, args := "", []any{}
	if search != "" {
		where, args = ` WHERE `+match, []any{likePattern(search)}
	}
	var total int
	if err := r.pool.QueryRow(ctx, `SELECT count(*) FROM `+table+where, args...).Scan(&total); err != nil {
		return nil, 0, err
	}
	n := len(args)
	rows, err := r.pool.Query(ctx, `SELECT `+columns+` FROM `+table+where+
		fmt.Sprintf(` ORDER BY created_at DESC, id DESC OFFSET $%d LIMIT $%d`, n+1, n+2), append(args, offset, limit)...)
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

const (
	nameOrDescription = `(name ILIKE $1 OR description ILIKE $1)`
	// a position is also found by its department's name, which the table shows next to it
	positionMatch = `(name ILIKE $1 OR description ILIKE $1 OR department_id IN (SELECT id FROM departments WHERE name ILIKE $1))`
)

func (r *Repository) PageDepartments(ctx context.Context, search string, offset, limit int) ([]domain.Department, int, error) {
	return page(ctx, r, "departments", departmentColumns, nameOrDescription, scanDepartment, search, offset, limit)
}

func (r *Repository) PagePositions(ctx context.Context, search string, offset, limit int) ([]domain.Position, int, error) {
	return page(ctx, r, "positions", positionColumns, positionMatch, scanPosition, search, offset, limit)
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

// Delete removes one row. kind is one of the domain constants, which are the table names.
func (r *Repository) Delete(ctx context.Context, kind domain.Kind, id string) error {
	tag, err := r.pool.Exec(ctx, `DELETE FROM `+string(kind)+` WHERE id = $1`, id)
	var pg *pgconn.PgError
	if errors.As(err, &pg) && pg.Code == foreignKeyViolation {
		return domain.ErrInUse
	}
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
