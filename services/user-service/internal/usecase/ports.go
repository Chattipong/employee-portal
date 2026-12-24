// Package usecase contains application rules. It depends only on domain.
package usecase

import "time"

// Identity is what a validated access token proves about the caller.
type Identity struct {
	UserID     string
	EmployeeID string
	Role       string
}

// TokenParser validates access tokens.
type TokenParser interface {
	Parse(raw string) (*Identity, error)
}

// TokenIssuer signs access tokens.
type TokenIssuer interface {
	Issue(id Identity) (string, error)
}

type PasswordHasher interface {
	Hash(plain string) (string, error)
	Compare(hash, plain string) error
}

// RefreshTokenGenerator creates opaque refresh tokens and hashes them for storage.
type RefreshTokenGenerator interface {
	Generate() (raw, hash string, err error)
	Hash(raw string) string
}

type IDGenerator interface{ NewID() string }

type Clock func() time.Time
