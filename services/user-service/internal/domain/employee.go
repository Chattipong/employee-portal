// Package domain contains entities, business rules and repository ports.
// It imports nothing outside the standard library.
package domain

import (
	"errors"
	"fmt"
	"net/mail"
	"regexp"
	"strings"
	"time"
	"unicode/utf8"
)

var (
	ErrEmployeeNotFound = errors.New("employee not found")
	ErrInvalidToken     = errors.New("invalid or expired token")
	ErrNoChanges        = errors.New("no fields to update")
)

// ValidationError describes a rejected input value; its message is safe to show.
type ValidationError struct{ Field, Message string }

func (e *ValidationError) Error() string { return fmt.Sprintf("%s: %s", e.Field, e.Message) }

// Employee is the profile aggregate. Empty strings mean "not set".
type Employee struct {
	ID           string
	EmployeeCode string
	FirstName    string
	LastName     string
	Email        string
	MobilePhone  string
	Address      string
	PhotoURL     string
	DepartmentID string
	PositionID   string
	SkillIDs     []string
	CreatedAt    time.Time
	UpdatedAt    time.Time
}

// ContactUpdate lists the only fields an employee may edit. First and last
// name are deliberately absent. nil = leave unchanged, "" = clear.
type ContactUpdate struct {
	Email       *string
	MobilePhone *string
	Address     *string
}

const (
	maxEmailLen   = 255
	maxAddressLen = 500
)

var phonePattern = regexp.MustCompile(`^\+?[0-9][0-9 \-]{7,18}$`)

// Normalize trims values and validates them.
func (u *ContactUpdate) Normalize() error {
	if u.Email == nil && u.MobilePhone == nil && u.Address == nil {
		return ErrNoChanges
	}
	for _, p := range []*string{u.Email, u.MobilePhone, u.Address} {
		if p != nil {
			*p = strings.TrimSpace(*p)
		}
	}
	if v := u.Email; v != nil && *v != "" {
		a, err := mail.ParseAddress(*v)
		if err != nil || a.Address != *v || len(*v) > maxEmailLen {
			return &ValidationError{"email", "must be a valid email address"}
		}
	}
	if v := u.MobilePhone; v != nil && *v != "" && !phonePattern.MatchString(*v) {
		return &ValidationError{"mobile_phone", "must be 8-19 digits, optionally with +, spaces or dashes"}
	}
	if v := u.Address; v != nil && utf8.RuneCountInString(*v) > maxAddressLen {
		return &ValidationError{"address", fmt.Sprintf("must be at most %d characters", maxAddressLen)}
	}
	return nil
}

// Apply mutates the employee and returns what actually changed.
func (e *Employee) Apply(u ContactUpdate) []FieldChange {
	var changes []FieldChange
	set := func(field string, dst *string, v *string) {
		if v == nil || *v == *dst {
			return
		}
		changes = append(changes, FieldChange{Field: field, OldValue: *dst, NewValue: *v})
		*dst = *v
	}
	set("email", &e.Email, u.Email)
	set("mobile_phone", &e.MobilePhone, u.MobilePhone)
	set("address", &e.Address, u.Address)
	return changes
}
