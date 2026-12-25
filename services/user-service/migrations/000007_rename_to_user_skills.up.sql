ALTER TABLE employee_skills RENAME TO user_skills;
ALTER TABLE user_skills RENAME CONSTRAINT employee_skills_pkey TO user_skills_pkey;
ALTER TABLE user_skills RENAME CONSTRAINT employee_skills_unique TO user_skills_unique;
ALTER TABLE user_skills RENAME CONSTRAINT employee_skills_user_id_fkey TO user_skills_user_id_fkey;
-- events not yet published must use the new field name
UPDATE outbox_events SET payload = (payload - 'employee_id') || jsonb_build_object('user_id', payload->'employee_id')
WHERE payload ? 'employee_id';
