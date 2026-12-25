INSERT INTO skills (id, name, description) VALUES
 ('92a5d429-69e4-4ada-bcbb-d26a2fa400c9','Go','Go programming language'),
 ('5d74beeb-6aa6-4fb6-bb53-927e546a46f5','React','React UI library'),
 ('0cc540d1-722b-4a68-9ec0-0b9be00e4cfe','Flutter','Flutter mobile framework'),
 ('ae86d601-1f91-4ff3-a746-adf20f91d96d','CI/CD','Continuous integration and delivery'),
 ('8adc9c8b-b4fe-4a24-be7f-a7ffacc93f97','Docker','Containers'),
 ('e5de0503-4e95-42c6-a9ff-e1ee1c8a1309','PostgreSQL','Relational database')
ON CONFLICT (name) DO NOTHING;

INSERT INTO departments (id, name, description) VALUES
 ('657c5633-90be-476d-ad70-42ea5f07bcc1','Engineering','Software engineering'),
 ('d4343181-732f-4eec-873d-f72cdc4a9ef1','Human Resources','People operations')
ON CONFLICT (name) DO NOTHING;

INSERT INTO positions (id, department_id, name, description) VALUES
 ('0f4f7e2e-f3f9-46fa-97d0-8fc192edf2f2','657c5633-90be-476d-ad70-42ea5f07bcc1','Full Stack Developer',NULL),
 ('e3103db9-28d4-4045-97af-315e0bde6c63','657c5633-90be-476d-ad70-42ea5f07bcc1','QA Engineer',NULL),
 ('cc790b56-2ebb-4929-a201-cc0fa2f929de','d4343181-732f-4eec-873d-f72cdc4a9ef1','HR Officer',NULL)
ON CONFLICT (id) DO NOTHING;

-- more reference data
INSERT INTO skills (id, name, description) VALUES
 ('eac88d39-4046-420d-9b9a-b926f25ef64b','Java','Java programming language'),
 ('a6f5172e-d05e-4484-8c4a-4389909ead59','Python','Python programming language'),
 ('53e5b721-e27a-4180-9e87-ac3127288542','TypeScript','Typed JavaScript'),
 ('f7a2a20a-3dd0-4536-b356-802c57acf07c','Node.js','JavaScript runtime'),
 ('7fdedc49-3708-42fb-b9c9-c8536eca6969','Vue.js','Vue UI framework'),
 ('64244a0c-88a2-4cfa-b44c-28786e593008','Angular','Angular framework'),
 ('74753482-6698-4b64-8ebd-6ea08fa29bfc','Kotlin','Android and JVM language'),
 ('a3d7b06a-1596-4d9c-87ae-a8760b9db6a8','Swift','iOS language'),
 ('13cc7ce3-82d5-4461-a206-18629723fcdc','Kubernetes','Container orchestration'),
 ('185611e3-6ff2-4c48-80b0-1380b6c3b420','AWS','Amazon Web Services'),
 ('7fca969d-a5f7-454b-a26e-6f989abb3fc5','Google Cloud','Google Cloud Platform'),
 ('4eaa2cc2-a067-4fcc-9651-38a6d3070ca1','MySQL','Relational database'),
 ('359b5c0c-072a-4a67-9554-e70d10117f36','MongoDB','Document database'),
 ('ea445923-cf7e-43dc-b526-1417484f613a','Redis','In-memory data store'),
 ('c538d0b5-a329-42ea-a757-eb47aec9ee2c','Kafka','Event streaming'),
 ('dd16b039-c89c-48eb-aa37-5a14bb9b639b','GraphQL','API query language'),
 ('a1d32014-b488-4ff1-a0dc-07ebc2c22050','Git','Version control'),
 ('8d444f15-8229-45d2-9d31-e6624c648739','Figma','Interface design'),
 ('a758929f-9323-45e6-8ecb-e0a1f27ba1e4','UX Research','User research'),
 ('2b1c9ebb-5f2b-40b5-b32f-de0a9740ccd8','Test Automation','Automated testing'),
 ('c5ccf47a-ddd3-4704-b68c-1188f43697b7','Agile / Scrum','Agile delivery'),
 ('01e2a2f6-0d91-4566-b376-6427370dd502','Data Analysis','Analysing and presenting data'),
 ('c502e1f0-a826-4b09-90ca-a3e4f290dfe2','Recruitment','Hiring and interviewing'),
 ('dbbc0fe1-1ceb-43fb-b6de-9a0e877032ea','Payroll','Payroll processing'),
 ('18303e19-5620-4dc8-b93b-7f6dfbc5a7c7','Accounting','Bookkeeping and reporting'),
 ('d6196e8b-765f-4b22-ac59-7a98e9cb001b','Communication','Written and spoken communication')
ON CONFLICT DO NOTHING;

INSERT INTO departments (id, name, description) VALUES
 ('3cca78c3-3dc7-4e93-aff0-651f9d11a222','Product','Product management'),
 ('5793fc7d-30b8-433e-9f33-a0a5840df428','Design','Product and visual design'),
 ('a95c68ca-04e5-4fb1-95be-b3563d885543','Data','Data and analytics'),
 ('3da6118a-5c05-4404-8bd9-dc21d1cff814','Finance','Finance and accounting'),
 ('03ae5308-72f8-4d4f-bf41-1940d92e47d8','Marketing','Marketing and communications'),
 ('a69edc06-26cf-4127-913e-6f3022285c9a','Sales','Sales and customer success'),
 ('3abf4f91-65b5-4fdc-82da-079691c1834e','IT Support','Internal IT')
ON CONFLICT DO NOTHING;

-- joined by department name, so it also works where a department was created by hand
INSERT INTO positions (id, department_id, name)
SELECT v.id::uuid, d.id, v.name FROM (VALUES
 ('c62c6dfb-d6b1-4b0e-9910-d638896a995c','Engineering','Backend Developer'),
 ('c3433f1b-6ebc-4d73-8503-8231d9226a94','Engineering','Frontend Developer'),
 ('748f0bc2-f626-46e1-a365-50e8458cfdd6','Engineering','Mobile Developer'),
 ('0503f4c0-2da3-4009-a37b-7de717725961','Engineering','DevOps Engineer'),
 ('c07c00e6-69da-444d-8753-017719fd07f9','Engineering','Tech Lead'),
 ('4fe909c8-b5e4-4446-bef6-2b9555a67380','Engineering','Engineering Manager'),
 ('501ff21e-04c3-471a-9130-f029a7956782','Human Resources','Recruiter'),
 ('424fa885-880a-4f81-a746-529f4564508f','Human Resources','HR Manager'),
 ('42055cb7-450a-4ce1-8ba4-17fca38f9b0a','Human Resources','Payroll Specialist'),
 ('52fad6d8-a5c5-4743-b45a-4414578af33e','Product','Product Manager'),
 ('5dcc4253-e003-4ba4-9f58-b0b7accb373d','Product','Product Owner'),
 ('45291439-7441-48c9-a649-4a67118c9b7b','Product','Business Analyst'),
 ('7689e597-ace4-4952-9b3b-47233c5bce71','Design','UX/UI Designer'),
 ('f37247bc-a694-4132-95c6-f7463b594d2e','Design','UX Researcher'),
 ('6172ac94-3513-4249-b5be-4b853c1a202f','Data','Data Engineer'),
 ('f3ff8697-711e-450a-aa86-8b659e302ad3','Data','Data Analyst'),
 ('631fdeb1-9089-40f5-99bf-8dea19209b4a','Data','Data Scientist'),
 ('7e998eb0-1556-48eb-9490-96f1650e47f9','Finance','Accountant'),
 ('9eb15ff2-b482-4b75-a619-8ed37284d009','Finance','Financial Analyst'),
 ('1b8838cd-edc4-49f0-8a33-0515c0d3b9b4','Finance','Finance Manager'),
 ('1354eb33-80ee-4953-b052-f2caec6f99a0','Marketing','Marketing Specialist'),
 ('6776269a-b955-47c1-9410-42e11e68084d','Marketing','Content Writer'),
 ('437c7fc5-8b8e-4784-b98b-ba69eed86dfd','Sales','Account Executive'),
 ('dbf5e5ab-53ea-4df5-b629-3baf9bb31215','Sales','Customer Success Manager'),
 ('1441390d-f17e-4fd6-bf95-429ce6655ba5','IT Support','IT Support Specialist'),
 ('f4f5ab1b-cc54-4ddc-92aa-50106ee7dd49','IT Support','System Administrator')
) AS v(id, department, name)
JOIN departments d ON d.name = v.department
ON CONFLICT DO NOTHING;
