package domain

import "context"

// EmployeeRepository is implemented by the persistence layer.
type EmployeeRepository interface {
	FindByID(ctx context.Context, id string) (*Employee, error)

	// Update loads the employee under a row lock and calls mutate. When mutate
	// returns an event, the employee and the outbox event are saved in the same
	// transaction; a nil event means there is nothing to save.
	Update(ctx context.Context, id string, mutate func(*Employee) (*Event, error)) (*Employee, error)
}
