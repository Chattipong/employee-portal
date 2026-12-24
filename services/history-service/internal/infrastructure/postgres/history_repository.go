// Package postgres implements domain.HistoryRepository on PostgreSQL (pgx).
package postgres

import (
	"context"
	"time"

	"github.com/employee-portal/history-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type HistoryRepository struct{ pool *pgxpool.Pool }

var _ domain.HistoryRepository = (*HistoryRepository)(nil)

func NewHistoryRepository(pool *pgxpool.Pool) *HistoryRepository {
	return &HistoryRepository{pool: pool}
}

func (r *HistoryRepository) Record(ctx context.Context, eventID string, entries []domain.Entry) (bool, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return false, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	// The primary key makes concurrent duplicates race-safe: only one inserts.
	tag, err := tx.Exec(ctx, `INSERT INTO processed_events (event_id) VALUES ($1) ON CONFLICT (event_id) DO NOTHING`, eventID)
	if err != nil {
		return false, err
	}
	if tag.RowsAffected() == 0 {
		return false, nil
	}
	batch := &pgx.Batch{}
	for _, e := range entries {
		batch.Queue(`INSERT INTO profile_change_histories
		  (id, employee_id, changed_by, field_name, old_value, new_value, event_id, changed_at)
		  VALUES ($1,$2,$3,$4,NULLIF($5,''),NULLIF($6,''),$7,$8)`,
			e.ID, e.EmployeeID, e.ChangedBy, e.FieldName, e.OldValue, e.NewValue, e.EventID, e.ChangedAt)
	}
	res := tx.SendBatch(ctx, batch)
	for range entries {
		if _, err := res.Exec(); err != nil {
			_ = res.Close()
			return false, err
		}
	}
	if err := res.Close(); err != nil {
		return false, err
	}
	if err := tx.Commit(ctx); err != nil {
		return false, err
	}
	return true, nil
}

func (r *HistoryRepository) ListSince(ctx context.Context, employeeID string, since time.Time) ([]domain.Entry, error) {
	rows, err := r.pool.Query(ctx, `SELECT id::text, employee_id::text, changed_by::text, field_name,
	  COALESCE(old_value,''), COALESCE(new_value,''), event_id::text, changed_at
	  FROM profile_change_histories WHERE employee_id = $1 AND changed_at >= $2
	  ORDER BY changed_at DESC, id`, employeeID, since)
	if err != nil {
		return nil, err
	}
	return pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.Entry, error) {
		var e domain.Entry
		err := row.Scan(&e.ID, &e.EmployeeID, &e.ChangedBy, &e.FieldName, &e.OldValue, &e.NewValue, &e.EventID, &e.ChangedAt)
		return e, err
	})
}
