// Package domain contains entities, business rules and repository ports.
// It imports nothing outside the standard library.
package domain

import (
	"errors"
	"fmt"
	"regexp"
	"strings"
	"unicode/utf8"
)

var (
	ErrInvalidToken = errors.New("invalid or expired token")
	ErrNoChanges    = errors.New("no fields to update")
)

// ValidationError describes a rejected input value; its message is safe to show.
type ValidationError struct{ Field, Message string }

func (e *ValidationError) Error() string { return fmt.Sprintf("%s: %s", e.Field, e.Message) }

// ProfileUpdate lists the only fields an employee may edit. First and last
// name are deliberately absent, and so is the email: it is the sign-in
// email and changes only through User.ChangeEmail. nil = leave unchanged, "" = clear.
type ProfileUpdate struct {
	MobilePhone *string
	Address     *string
	// chosen from the catalog; checked against it by User.ChangeOrg
	DepartmentID *string
	PositionID   *string
}

// ChangesOrg reports whether the request needs the catalog.
func (u ProfileUpdate) ChangesOrg() bool { return u.DepartmentID != nil || u.PositionID != nil }

const (
	maxAddressLen = 500
)

var phonePattern = regexp.MustCompile(`^[0-9]{10}$`)

// Normalize trims values and validates them.
func (u *ProfileUpdate) Normalize() error {
	if u.MobilePhone == nil && u.Address == nil && !u.ChangesOrg() {
		return ErrNoChanges
	}
	for _, p := range []*string{u.MobilePhone, u.Address} {
		if p != nil {
			*p = strings.TrimSpace(*p)
		}
	}
	for field, p := range map[string]*string{"departmentId": u.DepartmentID, "positionId": u.PositionID} {
		if p == nil {
			continue
		}
		*p = strings.ToLower(strings.TrimSpace(*p))
		if !uuidPattern.MatchString(*p) {
			return &ValidationError{field, "must be a valid id"}
		}
	}
	if v := u.MobilePhone; v != nil && *v != "" && !phonePattern.MatchString(*v) {
		return &ValidationError{"mobilePhone", "must be exactly 10 digits"}
	}
	if v := u.Address; v != nil && utf8.RuneCountInString(*v) > maxAddressLen {
		return &ValidationError{"address", fmt.Sprintf("must be at most %d characters", maxAddressLen)}
	}
	return nil
}

// Apply edits the contact info and returns what actually changed.
func (u *User) Apply(in ProfileUpdate) []FieldChange {
	var changes []FieldChange
	set := func(field string, dst *string, v *string) {
		if v == nil || *v == *dst {
			return
		}
		changes = append(changes, FieldChange{Field: field, OldValue: *dst, NewValue: *v})
		*dst = *v
	}
	set("mobile_phone", &u.MobilePhone, in.MobilePhone)
	set("address", &u.Address, in.Address)
	return changes
}
