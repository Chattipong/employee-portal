// Package usecase contains application rules. It depends only on domain.
package usecase

type Identity struct {
	UserID     string
	EmployeeID string
	Role       string
}

type TokenParser interface {
	Parse(raw string) (*Identity, error)
}

type IDGenerator interface{ NewID() string }
