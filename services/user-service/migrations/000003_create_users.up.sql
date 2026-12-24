-- Sign-in accounts. Same database as employees, so the link is a real foreign key.
CREATE TABLE users (
    id            UUID PRIMARY KEY,
    employee_id   UUID NOT NULL UNIQUE REFERENCES employees (id) ON DELETE CASCADE,
    email         VARCHAR(255) NOT NULL UNIQUE,   -- sign-in email, stored lower-case
    password_hash VARCHAR(255) NOT NULL,
    role          VARCHAR(30) NOT NULL DEFAULT 'employee',
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT users_role_check CHECK (role IN ('employee', 'admin'))
);
