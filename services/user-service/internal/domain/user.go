package domain

import (
	"context"
	"errors"
	"time"
)

const (
	RoleEmployee = "employee"
	RoleAdmin    = "admin"
)

var (
	ErrInvalidCredentials  = errors.New("invalid email or password")
	ErrUserNotFound        = errors.New("user not found")
	ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
)

// User is a sign-in account. Every user belongs to exactly one employee.
type User struct {
	ID           string
	EmployeeID   string
	Email        string // sign-in email; independent of Employee.Email (contact)
	PasswordHash string
	Role         string
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (u *User) CanLogin() bool { return u.IsActive }

type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id string) (*User, error)
}

// RefreshToken is the server-side record of an issued refresh token. Only the
// hash is stored; the raw value exists only in the client's hands.
type RefreshToken struct {
	ID        string
	UserID    string
	TokenHash string
	ExpiresAt time.Time
	CreatedAt time.Time
}

type RefreshTokenRepository interface {
	Create(ctx context.Context, t RefreshToken) error

	// Rotate atomically revokes the token with oldHash and stores next (for the
	// same user), returning that user's id. It returns ErrInvalidRefreshToken
	// when the token is unknown, expired or already revoked. Presenting an
	// already revoked token (replay) also revokes all of the user's tokens.
	Rotate(ctx context.Context, oldHash string, now time.Time, next RefreshToken) (userID string, err error)

	// Revoke revokes the token with this hash; unknown or revoked is not an error.
	Revoke(ctx context.Context, hash string, now time.Time) error
}
