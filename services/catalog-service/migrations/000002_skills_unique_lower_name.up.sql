-- Skill names are unique ignoring case ("go" and "Go" are the same skill).
CREATE UNIQUE INDEX skills_name_lower_key ON skills (lower(name));
