// Package usecase contains application business rules. It depends only on the
// domain package and on the small ports declared here; frameworks, databases
// and crypto libraries are plugged in from the outside.
package usecase

// Identity is what a validated access token proves about the caller.
// employee_id must always come from here, never from a request body.
type Identity struct {
	UserID     string
	EmployeeID string
	Role       string
}

// PasswordHasher is implemented by e.g. a bcrypt adapter.
type PasswordHasher interface {
	Hash(plain string) (string, error)
	Compare(hash, plain string) error
}

// TokenService issues and validates access tokens (e.g. JWT).
type TokenService interface {
	Issue(id Identity) (string, error)
	// Parse returns domain.ErrInvalidToken when the token is invalid or expired.
	Parse(raw string) (*Identity, error)
}
