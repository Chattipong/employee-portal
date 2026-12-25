-- Dev-only demo users. Password comes from psql variable :seed_password (bcrypt via pgcrypto).
CREATE EXTENSION IF NOT EXISTS pgcrypto;
INSERT INTO users (id, employee_code, email, password_hash, role, first_name, last_name, mobile_phone, address, department_id, position_id) VALUES
 ('8a9cfc44-55d4-452a-9505-381d65fe1346','EMP001','somchai@example.com', crypt(:'seed_password', gen_salt('bf', 10)),'employee','Somchai','Jaidee','0811111111','1 Rongmuang Rd, Bangkok','657c5633-90be-476d-ad70-42ea5f07bcc1','0f4f7e2e-f3f9-46fa-97d0-8fc192edf2f2'),
 ('b4e51edb-6885-4c4f-84e0-201a7024460e','EMP002','suda@example.com',    crypt(:'seed_password', gen_salt('bf', 10)),'admin',   'Suda','Rakdee','0822222222','2 Sukhumvit Rd, Bangkok','d4343181-732f-4eec-873d-f72cdc4a9ef1','cc790b56-2ebb-4929-a201-cc0fa2f929de')
ON CONFLICT DO NOTHING;

INSERT INTO user_skills (id, user_id, skill_id) VALUES
 ('b8458eaa-b143-4ef1-96e3-d7b74519d224','8a9cfc44-55d4-452a-9505-381d65fe1346','92a5d429-69e4-4ada-bcbb-d26a2fa400c9'),
 ('f7889404-af87-4975-af99-4b9324dbea52','8a9cfc44-55d4-452a-9505-381d65fe1346','5d74beeb-6aa6-4fb6-bb53-927e546a46f5')
ON CONFLICT DO NOTHING;
