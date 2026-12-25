CREATE TABLE users (
    id            UUID PRIMARY KEY,
    employee_code VARCHAR(50)  NOT NULL,
    first_name    VARCHAR(100) NOT NULL,
    last_name     VARCHAR(100) NOT NULL,
    mobile_phone  VARCHAR(30),
    address       TEXT,
    photo_url     TEXT,
    department_id UUID,   -- logical ref -> catalog_db.departments.id
    position_id   UUID,   -- logical ref -> catalog_db.positions.id
    created_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ  NOT NULL DEFAULT NOW(),
    email         VARCHAR(255) NOT NULL,   -- sign-in email, stored lower-case
    password_hash TEXT         NOT NULL,
    role          VARCHAR(30)  NOT NULL DEFAULT 'employee',
    is_active     BOOLEAN      NOT NULL DEFAULT TRUE,
    CONSTRAINT users_employee_code_key UNIQUE (employee_code),
    CONSTRAINT users_email_key UNIQUE (email),
    CONSTRAINT users_role_check CHECK (role IN ('employee', 'admin'))
);

CREATE TABLE user_skills (
    id         UUID PRIMARY KEY,
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    skill_id   UUID NOT NULL,   -- logical ref -> catalog_db.skills.id
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT user_skills_unique UNIQUE (user_id, skill_id)
);

-- Server-side record of refresh tokens (hash only). One row per issued token;
-- rotation revokes the old row and inserts a new one.
CREATE TABLE refresh_tokens (
    id         UUID PRIMARY KEY,
    user_id    UUID NOT NULL REFERENCES users (id) ON DELETE CASCADE,
    token_hash TEXT NOT NULL UNIQUE,
    expires_at TIMESTAMPTZ NOT NULL,
    revoked_at TIMESTAMPTZ,
    created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);
CREATE INDEX refresh_tokens_user_active_idx ON refresh_tokens (user_id) WHERE revoked_at IS NULL;

CREATE TABLE outbox_events (
    id           UUID PRIMARY KEY,   -- also used as the Kafka event_id
    event_type   VARCHAR(100) NOT NULL,
    aggregate_id UUID NOT NULL,      -- user id
    payload      JSONB NOT NULL,
    status       VARCHAR(20) NOT NULL DEFAULT 'PENDING',
    created_at   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    published_at TIMESTAMPTZ,
    CONSTRAINT outbox_status_check CHECK (status IN ('PENDING', 'SENT', 'FAILED'))
);
CREATE INDEX outbox_events_pending_idx ON outbox_events (created_at) WHERE status = 'PENDING';
