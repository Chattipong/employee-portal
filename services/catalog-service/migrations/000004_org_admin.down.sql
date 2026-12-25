ALTER TABLE positions DROP COLUMN created_at;
ALTER TABLE departments DROP COLUMN created_at;
DROP INDEX positions_dept_name_lower_key;
DROP INDEX departments_name_lower_key;
