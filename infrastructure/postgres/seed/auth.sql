-- Dev-only demo users. Password comes from psql variable :seed_password (bcrypt via pgcrypto).
CREATE EXTENSION IF NOT EXISTS pgcrypto;
INSERT INTO users (id, employee_id, email, password_hash, role) VALUES
 ('c0000000-0000-0000-0000-000000000001','e0000000-0000-0000-0000-000000000001','somchai@example.com', crypt(:'seed_password', gen_salt('bf', 10)),'employee'),
 ('c0000000-0000-0000-0000-000000000002','e0000000-0000-0000-0000-000000000002','suda@example.com',    crypt(:'seed_password', gen_salt('bf', 10)),'admin')
ON CONFLICT (email) DO NOTHING;
