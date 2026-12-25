-- One person = one row: employees and users become a single users table.
-- The surviving id is employees.id, because history_db and stored photo keys
-- already refer to it. An employee without an account has no email/password, so
-- SET NOT NULL below fails and rolls everything back instead of losing the row.
ALTER TABLE employees
    ADD COLUMN email         VARCHAR(255),
    ADD COLUMN password_hash TEXT,
    ADD COLUMN role          VARCHAR(30) NOT NULL DEFAULT 'employee',
    ADD COLUMN is_active     BOOLEAN NOT NULL DEFAULT TRUE;

UPDATE employees e
SET email = u.email, password_hash = u.password_hash, role = u.role, is_active = u.is_active,
    created_at = LEAST(e.created_at, u.created_at), updated_at = GREATEST(e.updated_at, u.updated_at)
FROM users u WHERE u.employee_id = e.id;

ALTER TABLE employees
    ALTER COLUMN email SET NOT NULL,
    ALTER COLUMN password_hash SET NOT NULL,
    ALTER COLUMN photo_url TYPE TEXT;

ALTER TABLE refresh_tokens DROP CONSTRAINT refresh_tokens_user_id_fkey;
UPDATE refresh_tokens t SET user_id = u.employee_id FROM users u WHERE u.id = t.user_id;

DROP TABLE users;
ALTER TABLE employees RENAME TO users;
ALTER TABLE users RENAME CONSTRAINT employees_pkey TO users_pkey;
ALTER TABLE users RENAME CONSTRAINT employees_employee_code_key TO users_employee_code_key;
ALTER TABLE users
    ADD CONSTRAINT users_email_key UNIQUE (email),
    ADD CONSTRAINT users_role_check CHECK (role IN ('employee', 'admin'));

ALTER TABLE refresh_tokens
    ALTER COLUMN token_hash TYPE TEXT,
    ADD CONSTRAINT refresh_tokens_user_id_fkey FOREIGN KEY (user_id) REFERENCES users (id) ON DELETE CASCADE;

ALTER TABLE employee_skills RENAME COLUMN employee_id TO user_id;
ALTER TABLE employee_skills RENAME CONSTRAINT employee_skills_employee_id_fkey TO employee_skills_user_id_fkey;
