ALTER INDEX history_user_changed_idx RENAME TO history_employee_changed_idx;
ALTER TABLE profile_change_histories RENAME COLUMN user_id TO employee_id;
