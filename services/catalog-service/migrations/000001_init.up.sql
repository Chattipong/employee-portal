-- Names are unique ignoring case ("go" and "Go" are the same skill).
-- created_at lets the admin lists show the newest first.
CREATE TABLE skills (
    id          UUID PRIMARY KEY,
    name        VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE UNIQUE INDEX skills_name_lower_key ON skills (lower(name));
CREATE INDEX skills_created_at_idx ON skills (created_at DESC, id);

CREATE TABLE departments (
    id          UUID PRIMARY KEY,
    name        VARCHAR(100) UNIQUE NOT NULL,
    description TEXT,
    is_active   BOOLEAN NOT NULL DEFAULT TRUE,
    created_at  TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp()
);
CREATE UNIQUE INDEX departments_name_lower_key ON departments (lower(name));

CREATE TABLE positions (
    id            UUID PRIMARY KEY,
    department_id UUID NOT NULL REFERENCES departments (id),
    name          VARCHAR(100) NOT NULL,
    description   TEXT,
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp(),
    CONSTRAINT positions_dept_name_unique UNIQUE (department_id, name)
);
CREATE UNIQUE INDEX positions_dept_name_lower_key ON positions (department_id, lower(name));
