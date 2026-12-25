-- Lets the admin list show the newest skills first. Existing rows get the time of this migration.
ALTER TABLE skills ADD COLUMN created_at TIMESTAMPTZ NOT NULL DEFAULT clock_timestamp();
CREATE INDEX skills_created_at_idx ON skills (created_at DESC, id);
