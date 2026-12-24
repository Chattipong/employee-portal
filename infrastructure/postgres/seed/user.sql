INSERT INTO employees (id, employee_code, first_name, last_name, email, mobile_phone, address, department_id, position_id) VALUES
 ('e0000000-0000-0000-0000-000000000001','EMP001','Somchai','Jaidee','somchai@example.com','0811111111','1 Rongmuang Rd, Bangkok','d0000000-0000-0000-0000-000000000001','b0000000-0000-0000-0000-000000000001'),
 ('e0000000-0000-0000-0000-000000000002','EMP002','Suda','Rakdee','suda@example.com','0822222222','2 Sukhumvit Rd, Bangkok','d0000000-0000-0000-0000-000000000002','b0000000-0000-0000-0000-000000000003')
ON CONFLICT (id) DO NOTHING;

INSERT INTO employee_skills (id, employee_id, skill_id) VALUES
 ('f0000000-0000-0000-0000-000000000001','e0000000-0000-0000-0000-000000000001','a0000000-0000-0000-0000-000000000001'),
 ('f0000000-0000-0000-0000-000000000002','e0000000-0000-0000-0000-000000000001','a0000000-0000-0000-0000-000000000002')
ON CONFLICT (employee_id, skill_id) DO NOTHING;

-- Dev-only demo users. Password comes from psql variable :seed_password (bcrypt via pgcrypto).
CREATE EXTENSION IF NOT EXISTS pgcrypto;
INSERT INTO users (id, employee_id, email, password_hash, role) VALUES
 ('c0000000-0000-0000-0000-000000000001','e0000000-0000-0000-0000-000000000001','somchai@example.com', crypt(:'seed_password', gen_salt('bf', 10)),'employee'),
 ('c0000000-0000-0000-0000-000000000002','e0000000-0000-0000-0000-000000000002','suda@example.com',    crypt(:'seed_password', gen_salt('bf', 10)),'admin')
ON CONFLICT (email) DO NOTHING;
