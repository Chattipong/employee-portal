package domain

import (
	"context"
	"time"
)

// OutboxMessage is a stored event waiting to be published.
type OutboxMessage struct {
	ID          string // = event_id
	EventType   string
	AggregateID string // employee id (used as the Kafka key to keep per-employee order)
	Payload     []byte // JSON of Event
	CreatedAt   time.Time
}

// OutboxRepository is implemented by the persistence layer.
type OutboxRepository interface {
	// PublishPending locks up to limit PENDING messages (oldest first, skipping
	// rows locked by another publisher), calls publish, and marks them SENT in
	// the same transaction only if publish succeeded. Returns the number sent.
	// Delivery is at-least-once; consumers must be idempotent.
	PublishPending(ctx context.Context, limit int, publish func(context.Context, []OutboxMessage) error) (int, error)
}
