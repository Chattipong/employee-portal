// Package domain contains enterprise business rules: entities, domain errors
// and the ports (interfaces) the domain needs. It imports nothing outside the
// standard library.
package domain

import (
	"errors"
	"time"
)

const (
	RoleEmployee = "employee"
	RoleAdmin    = "admin"
)

var (
	// ErrInvalidCredentials is returned for every login failure so callers
	// cannot tell "unknown email" from "wrong password" or "disabled account".
	ErrInvalidCredentials = errors.New("invalid email or password")
	ErrInvalidToken       = errors.New("invalid or expired token")
	ErrUserNotFound       = errors.New("user not found")
)

type User struct {
	ID           string
	EmployeeID   string
	Email        string
	PasswordHash string
	Role         string
	IsActive     bool
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// CanLogin reports whether the account may authenticate.
func (u *User) CanLogin() bool { return u.IsActive }
