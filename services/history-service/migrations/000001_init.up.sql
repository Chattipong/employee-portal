CREATE TABLE profile_change_histories (
    id         UUID PRIMARY KEY,
    user_id    UUID NOT NULL,   -- logical ref -> user_db.users.id
    changed_by UUID NOT NULL,   -- logical ref -> user_db.users.id
    field_name VARCHAR(100) NOT NULL,
    old_value  TEXT,
    new_value  TEXT,
    event_id   UUID NOT NULL,
    changed_at TIMESTAMPTZ NOT NULL,
    CONSTRAINT history_event_field_unique UNIQUE (event_id, field_name)
);
CREATE INDEX history_user_changed_idx ON profile_change_histories (user_id, changed_at DESC);

CREATE TABLE processed_events (
    event_id     UUID PRIMARY KEY,
    processed_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
