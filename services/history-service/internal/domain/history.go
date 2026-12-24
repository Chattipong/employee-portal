// Package domain contains entities, business rules and repository ports.
// It imports nothing outside the standard library.
package domain

import (
	"context"
	"errors"
	"fmt"
	"regexp"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

var ErrInvalidToken = errors.New("invalid or expired token")

// ValidationError describes a rejected input; the message is safe to show.
type ValidationError struct{ Field, Message string }

func (e *ValidationError) Error() string { return fmt.Sprintf("%s: %s", e.Field, e.Message) }

// ---- events (produced by the User Service) ----

const (
	EventProfileUpdated = "EmployeeProfileUpdated"
	EventSkillsUpdated  = "EmployeeSkillsUpdated"
	EventEmailChanged   = "UserEmailChanged"

	maxChangesPerEvent = 50
	maxFieldNameLen    = 100
)

type Change struct {
	Field    string
	OldValue string
	NewValue string
}

type Event struct {
	ID         string
	Type       string
	EmployeeID string
	ChangedBy  string
	OccurredAt time.Time
	Changes    []Change
}

var uuidPattern = regexp.MustCompile(`^[0-9a-f]{8}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{4}-[0-9a-f]{12}$`)

// IsUUID reports whether s is a lower-case UUID.
func IsUUID(s string) bool { return uuidPattern.MatchString(s) }

// Validate rejects events that can never be stored. Such events are permanent
// failures: retrying will not help.
func (e *Event) Validate() error {
	e.ID, e.EmployeeID, e.ChangedBy = strings.ToLower(e.ID), strings.ToLower(e.EmployeeID), strings.ToLower(e.ChangedBy)
	switch {
	case !IsUUID(e.ID):
		return &ValidationError{"event_id", "must be a uuid"}
	case e.Type != EventProfileUpdated && e.Type != EventSkillsUpdated && e.Type != EventEmailChanged:
		return &ValidationError{"event_type", "unknown event type"}
	case !IsUUID(e.EmployeeID):
		return &ValidationError{"employee_id", "must be a uuid"}
	case !IsUUID(e.ChangedBy):
		return &ValidationError{"changed_by", "must be a uuid"}
	case e.OccurredAt.IsZero():
		return &ValidationError{"occurred_at", "is required"}
	case len(e.Changes) == 0:
		return &ValidationError{"changes", "must not be empty"}
	case len(e.Changes) > maxChangesPerEvent:
		return &ValidationError{"changes", "too many changes"}
	}
	seen := map[string]bool{}
	for _, c := range e.Changes {
		if c.Field == "" || utf8.RuneCountInString(c.Field) > maxFieldNameLen {
			return &ValidationError{"changes.field", "must be 1-100 characters"}
		}
		if seen[c.Field] {
			return &ValidationError{"changes.field", "duplicate field " + c.Field}
		}
		seen[c.Field] = true
	}
	return nil
}

// ---- stored history ----

// Entry is one changed field (an event with N changes becomes N entries).
type Entry struct {
	ID         string
	EmployeeID string
	ChangedBy  string
	FieldName  string
	OldValue   string // "" = no value
	NewValue   string
	EventID    string
	ChangedAt  time.Time
}

// Entries expands a validated event into rows; newID supplies row ids.
func (e Event) Entries(newID func() string) []Entry {
	out := make([]Entry, len(e.Changes))
	for i, c := range e.Changes {
		out[i] = Entry{ID: newID(), EmployeeID: e.EmployeeID, ChangedBy: e.ChangedBy, FieldName: c.Field,
			OldValue: c.OldValue, NewValue: c.NewValue, EventID: e.ID, ChangedAt: e.OccurredAt.UTC()}
	}
	return out
}

type HistoryRepository interface {
	// Record stores the entries of eventID exactly once. It returns false (and
	// stores nothing) when the event was already processed.
	Record(ctx context.Context, eventID string, entries []Entry) (bool, error)
	// ListSince returns the employee's entries with ChangedAt >= since, newest first.
	ListSince(ctx context.Context, employeeID string, since time.Time) ([]Entry, error)
}

// ---- look-back window ----

// AllowedDays are the look-back windows a client may ask for.
var AllowedDays = []int{7, 30, 90}

func daysAllowed(d int) bool {
	for _, a := range AllowedDays {
		if a == d {
			return true
		}
	}
	return false
}

func allowedText() string {
	s := make([]string, len(AllowedDays))
	for i, d := range AllowedDays {
		s[i] = strconv.Itoa(d)
	}
	return strings.Join(s, ", ")
}

// ResolveDays turns the raw `days` query value into a window. "" = def.
func ResolveDays(raw string, def int) (int, error) {
	if raw == "" {
		return def, nil
	}
	d, err := strconv.Atoi(raw)
	if err != nil || !daysAllowed(d) {
		return 0, &ValidationError{"days", "must be one of " + allowedText()}
	}
	return d, nil
}

// ValidateDefaultDays checks the configured default.
func ValidateDefaultDays(d int) error {
	if !daysAllowed(d) {
		return fmt.Errorf("default days %d must be one of %s", d, allowedText())
	}
	return nil
}
