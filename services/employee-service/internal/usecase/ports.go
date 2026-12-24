// Package usecase contains application rules. It depends only on domain.
package usecase

import "time"

// Identity is what a validated access token proves about the caller.
type Identity struct {
	UserID     string
	EmployeeID string
	Role       string
}

// TokenParser validates access tokens issued by the auth service.
type TokenParser interface {
	Parse(raw string) (*Identity, error)
}

type IDGenerator interface{ NewID() string }

type Clock func() time.Time
