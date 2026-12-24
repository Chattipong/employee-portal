INSERT INTO skills (id, name, description) VALUES
 ('a0000000-0000-0000-0000-000000000001','Go','Go programming language'),
 ('a0000000-0000-0000-0000-000000000002','React','React UI library'),
 ('a0000000-0000-0000-0000-000000000003','Flutter','Flutter mobile framework'),
 ('a0000000-0000-0000-0000-000000000004','CI/CD','Continuous integration and delivery'),
 ('a0000000-0000-0000-0000-000000000005','Docker','Containers'),
 ('a0000000-0000-0000-0000-000000000006','PostgreSQL','Relational database')
ON CONFLICT (name) DO NOTHING;

INSERT INTO departments (id, name, description) VALUES
 ('d0000000-0000-0000-0000-000000000001','Engineering','Software engineering'),
 ('d0000000-0000-0000-0000-000000000002','Human Resources','People operations')
ON CONFLICT (name) DO NOTHING;

INSERT INTO positions (id, department_id, name, description) VALUES
 ('b0000000-0000-0000-0000-000000000001','d0000000-0000-0000-0000-000000000001','Full Stack Developer',NULL),
 ('b0000000-0000-0000-0000-000000000002','d0000000-0000-0000-0000-000000000001','QA Engineer',NULL),
 ('b0000000-0000-0000-0000-000000000003','d0000000-0000-0000-0000-000000000002','HR Officer',NULL)
ON CONFLICT (id) DO NOTHING;
