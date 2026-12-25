-- Splits the table again. The original users.id values are gone, so each account
-- gets the same id as its employee.
ALTER TABLE employee_skills RENAME CONSTRAINT employee_skills_user_id_fkey TO employee_skills_employee_id_fkey;
ALTER TABLE employee_skills RENAME COLUMN user_id TO employee_id;
ALTER TABLE refresh_tokens DROP CONSTRAINT refresh_tokens_user_id_fkey;

ALTER TABLE users DROP CONSTRAINT users_email_key, DROP CONSTRAINT users_role_check;
ALTER TABLE users RENAME CONSTRAINT users_pkey TO employees_pkey;
ALTER TABLE users RENAME CONSTRAINT users_employee_code_key TO employees_employee_code_key;
ALTER TABLE users RENAME TO employees;

CREATE TABLE users (
    id            UUID PRIMARY KEY,
    employee_id   UUID NOT NULL UNIQUE REFERENCES employees (id) ON DELETE CASCADE,
    email         VARCHAR(255) NOT NULL UNIQUE,
    password_hash VARCHAR(255) NOT NULL,
    role          VARCHAR(30) NOT NULL DEFAULT 'employee',
    is_active     BOOLEAN NOT NULL DEFAULT TRUE,
    created_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    updated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
    CONSTRAINT users_role_check CHECK (role IN ('employee', 'admin'))
);
INSERT INTO users (id, employee_id, email, password_hash, role, is_active, created_at, updated_at)
SELECT id, id, email, password_hash, role, is_active, created_at, updated_at FROM employees;

ALTER TABLE employees
    DROP COLUMN email, DROP COLUMN password_hash, DROP COLUMN role, DROP COLUMN is_active,
    ALTER COLUMN photo_url TYPE VARCHAR(500);
ALTER TABLE refresh_tokens
    ALTER COLUMN token_hash TYPE CHAR(64),
    ADD CONSTRAINT refresh_tokens_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE;
