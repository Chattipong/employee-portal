DROP INDEX IF EXISTS skills_created_at_idx;
ALTER TABLE skills DROP COLUMN IF EXISTS created_at;
