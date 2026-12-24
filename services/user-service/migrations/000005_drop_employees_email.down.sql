ALTER TABLE employees ADD COLUMN email VARCHAR(255);
UPDATE employees e SET email = u.email FROM users u WHERE u.employee_id = e.id;
