-- Same rules as skills: names are unique ignoring case, and the admin list shows the newest first.
CREATE UNIQUE INDEX departments_name_lower_key ON departments (lower(name));
CREATE UNIQUE INDEX positions_dept_name_lower_key ON positions (department_id, lower(name));
ALTER TABLE departments ADD COLUMN created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp();
ALTER TABLE positions ADD COLUMN created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp();
