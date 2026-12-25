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
	ErrEmailTaken          = errors.New("email already in use")
	ErrIncorrectPassword   = errors.New("current password is incorrect")
	ErrInvalidRefreshToken = errors.New("invalid or expired refresh token")
)

// User is the aggregate root: one person, with the sign-in account, the employee
// profile and the selected skills. Refresh tokens refer to it by id only; they
// have their own lifecycle and repository. Empty profile strings mean "not set".
type User struct {
	ID           string
	EmployeeCode string
	Email        Email // the one email of the account: sign-in and shown on the profile
	PasswordHash string
	Role         string
	IsActive     bool
	FirstName    string // read-only for the user
	LastName     string // read-only for the user
	MobilePhone  string
	Address      string
	PhotoURL     string   // object key, not a full URL
	DepartmentID string   // catalog service reference
	PositionID   string   // catalog service reference
	SkillIDs     []string // catalog service references
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

func (u *User) CanLogin() bool { return u.IsActive }

// ChangeEmail is the only way an account's email changes. It reports what
// changed, or false when the new email equals the current one.
func (u *User) ChangeEmail(to Email) (FieldChange, bool) {
	if u.Email == to {
		return FieldChange{}, false
	}
	c := FieldChange{Field: "email", OldValue: u.Email.String(), NewValue: to.String()}
	u.Email = to
	return c, true
}

// UserRepository loads and saves whole User aggregates (skills included).
type UserRepository interface {
	FindByEmail(ctx context.Context, email string) (*User, error)
	FindByID(ctx context.Context, id string) (*User, error)

	// Update loads the user under a row lock and calls mutate. When mutate
	// returns an event, the user and the outbox event are saved in the same
	// transaction; a nil event means nothing to save. A duplicate email makes
	// it return ErrEmailTaken.
	Update(ctx context.Context, id string, mutate func(*User) (*Event, error)) (*User, error)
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

	// DeleteOthers ends every other active session of the user, keeping the one
	// with keepHash (empty keeps none). The rows are deleted rather than revoked,
	// so a signed-out device presenting its token is not mistaken for a replay.
	DeleteOthers(ctx context.Context, userID, keepHash string) error
}
