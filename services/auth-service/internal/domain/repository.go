package domain

import "context"

// UserRepository is implemented by the persistence layer.
type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*User, error)
}
