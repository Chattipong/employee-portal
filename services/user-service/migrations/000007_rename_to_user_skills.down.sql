UPDATE outbox_events SET payload = (payload - 'user_id') || jsonb_build_object('employee_id', payload->'user_id')
WHERE payload ? 'user_id';
ALTER TABLE user_skills RENAME CONSTRAINT user_skills_user_id_fkey TO employee_skills_user_id_fkey;
ALTER TABLE user_skills RENAME CONSTRAINT user_skills_unique TO employee_skills_unique;
ALTER TABLE user_skills RENAME CONSTRAINT user_skills_pkey TO employee_skills_pkey;
ALTER TABLE user_skills RENAME TO employee_skills;
