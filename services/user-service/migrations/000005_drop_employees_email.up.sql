-- One email per person: users.email is the sign-in email and also what the
-- profile shows. The separate contact email on employees is removed.
ALTER TABLE employees DROP COLUMN email;
