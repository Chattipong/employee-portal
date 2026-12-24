package postgres

import (
	"context"

	"github.com/employee-portal/employee-service/internal/domain"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type OutboxRepository struct{ pool *pgxpool.Pool }

var _ domain.OutboxRepository = (*OutboxRepository)(nil)

func NewOutboxRepository(pool *pgxpool.Pool) *OutboxRepository { return &OutboxRepository{pool: pool} }

func (r *OutboxRepository) PublishPending(ctx context.Context, limit int, publish func(context.Context, []domain.OutboxMessage) error) (int, error) {
	tx, err := r.pool.Begin(ctx)
	if err != nil {
		return 0, err
	}
	defer func() { _ = tx.Rollback(ctx) }()

	rows, err := tx.Query(ctx, `SELECT id::text, event_type, aggregate_id::text, payload, created_at
	  FROM outbox_events WHERE status = 'PENDING'
	  ORDER BY created_at, id LIMIT $1 FOR UPDATE SKIP LOCKED`, limit)
	if err != nil {
		return 0, err
	}
	msgs, err := pgx.CollectRows(rows, func(row pgx.CollectableRow) (domain.OutboxMessage, error) {
		var m domain.OutboxMessage
		err := row.Scan(&m.ID, &m.EventType, &m.AggregateID, &m.Payload, &m.CreatedAt)
		return m, err
	})
	if err != nil || len(msgs) == 0 {
		return 0, err
	}

	if err := publish(ctx, msgs); err != nil {
		return 0, err // rolled back: rows stay PENDING and are retried
	}

	ids := make([]string, len(msgs))
	for i, m := range msgs {
		ids[i] = m.ID
	}
	if _, err := tx.Exec(ctx, `UPDATE outbox_events SET status = 'SENT', published_at = NOW() WHERE id = ANY($1::uuid[])`, ids); err != nil {
		return 0, err
	}
	if err := tx.Commit(ctx); err != nil {
		return 0, err
	}
	return len(msgs), nil
}
