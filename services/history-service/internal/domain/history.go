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
	UserID     string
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
	e.ID, e.UserID, e.ChangedBy = strings.ToLower(e.ID), strings.ToLower(e.UserID), strings.ToLower(e.ChangedBy)
	switch {
	case !IsUUID(e.ID):
		return &ValidationError{"event_id", "must be a uuid"}
	case e.Type != EventProfileUpdated && e.Type != EventSkillsUpdated && e.Type != EventEmailChanged:
		return &ValidationError{"event_type", "unknown event type"}
	case !IsUUID(e.UserID):
		return &ValidationError{"user_id", "must be a uuid"}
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
	ID        string
	UserID    string
	ChangedBy string
	FieldName string
	OldValue  string // "" = no value
	NewValue  string
	EventID   string
	ChangedAt time.Time
}

// Entries expands a validated event into rows; newID supplies row ids.
func (e Event) Entries(newID func() string) []Entry {
	out := make([]Entry, len(e.Changes))
	for i, c := range e.Changes {
		out[i] = Entry{ID: newID(), UserID: e.UserID, ChangedBy: e.ChangedBy, FieldName: c.Field,
			OldValue: c.OldValue, NewValue: c.NewValue, EventID: e.ID, ChangedAt: e.OccurredAt.UTC()}
	}
	return out
}

type HistoryRepository interface {
	// Record stores the entries of eventID exactly once. It returns false (and
	// stores nothing) when the event was already processed.
	Record(ctx context.Context, eventID string, entries []Entry) (bool, error)
	// ListSince returns one page of the user's entries with ChangedAt >= since,
	// newest first, and how many there are in total.
	ListSince(ctx context.Context, userID string, since time.Time, page Page) ([]Entry, int, error)
	// DeleteBefore permanently removes entries older than cutoff and returns how many.
	DeleteBefore(ctx context.Context, cutoff time.Time) (int64, error)
}

// ---- paging ----

const (
	DefaultPageSize = 10
	MaxPageSize     = 100
	maxPageNumber   = 1_000_000
)

// Page is a 1-based page request.
type Page struct{ Number, Size int }

func (p Page) Offset() int { return (p.Number - 1) * p.Size }

// ResolvePage turns the raw query values into a page; "" = default.
func ResolvePage(rawPage, rawSize string) (Page, error) {
	number, err := boundedInt("page", rawPage, 1, maxPageNumber)
	if err != nil {
		return Page{}, err
	}
	size, err := boundedInt("pageSize", rawSize, DefaultPageSize, MaxPageSize)
	return Page{Number: number, Size: size}, err
}

func boundedInt(field, raw string, def, max int) (int, error) {
	if raw == "" {
		return def, nil
	}
	n, err := strconv.Atoi(raw)
	if err != nil || n < 1 || n > max {
		return 0, &ValidationError{field, fmt.Sprintf("must be a number from 1 to %d", max)}
	}
	return n, nil
}

// ---- retention ----

const MaxRetentionDays = 365

// ValidateRetentionDays checks the configured number of days history is kept.
func ValidateRetentionDays(d int) error {
	if d < 1 || d > MaxRetentionDays {
		return fmt.Errorf("retention must be 1 to %d days, got %d", MaxRetentionDays, d)
	}
	return nil
}

// RetentionCutoff is the oldest moment still kept.
func RetentionCutoff(now time.Time, days int) time.Time { return now.UTC().AddDate(0, 0, -days) }
