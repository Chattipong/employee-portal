CREATE TABLE employees (
    id            UUID PRIMARY KEY,
    employee_code VARCHAR(50) UNIQUE NOT NULL,
    first_name    VARCHAR(100) NOT NULL,
    last_name     VARCHAR(100) NOT NULL,
    email         VARCHAR(255),
    mobile_phone  VARCHAR(30),
    address       TEXT,
    photo_url     VARCHAR(500),
    department_id UUID,   -- logical ref -> catalog_db.departments.id
    position_id   UUID,   -- logical ref -> catalog_db.positions.id
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE TABLE employee_skills (
    id          UUID PRIMARY KEY,
    employee_id UUID NOT NULL REFERENCES employees (id) ON DELETE CASCADE,
    skill_id    UUID NOT NULL,  -- logical ref -> catalog_db.skills.id
    created_at  TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT employee_skills_unique UNIQUE (employee_id, skill_id)
);
