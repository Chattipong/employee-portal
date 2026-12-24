CREATE TABLE outbox_events (
    id           UUID PRIMARY KEY,           -- also used as the Kafka event_id
    event_type   VARCHAR(100) NOT NULL,
    aggregate_id UUID NOT NULL,              -- employee id
    payload      JSONB NOT NULL,
    status       VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at TIMESTAMPTZ,
    CONSTRAINT outbox_status_check CHECK (status IN ('PENDING', 'SENT', 'FAILED'))
);
CREATE INDEX outbox_events_pending_idx ON outbox_events (created_at) WHERE status = 'PENDING';
