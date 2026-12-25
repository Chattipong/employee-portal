-- Same values: the user id has been the former employee id since the tables were merged.
ALTER TABLE profile_change_histories RENAME COLUMN employee_id TO user_id;
ALTER INDEX history_employee_changed_idx RENAME TO history_user_changed_idx;
