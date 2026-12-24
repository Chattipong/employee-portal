package domain

import (
	"errors"
	"strings"
	"testing"
	"time"
)

const (
	evID = "11111111-1111-1111-1111-111111111111"
	emp  = "e0000000-0000-0000-0000-000000000001"
	usr  = "c0000000-0000-0000-0000-000000000001"
)

var t0 = time.Date(2026, 12, 24, 8, 0, 0, 0, time.UTC)

func validEvent() Event {
	return Event{ID: evID, Type: EventProfileUpdated, EmployeeID: emp, ChangedBy: usr, OccurredAt: t0,
		Changes: []Change{{"mobile_phone", "0811111111", "0899999999"}, {"address", "", "New"}}}
}

func TestValidateOK(t *testing.T) {
	e := validEvent()
	e.ID = strings.ToUpper(e.ID)
	if err := e.Validate(); err != nil || e.ID != evID {
		t.Fatalf("%v id=%s (must be lower-cased)", err, e.ID)
	}
	e.Type = EventEmailChanged
	if err := e.Validate(); err != nil {
		t.Fatalf("UserEmailChanged must be accepted: %v", err)
	}
	e.Type = EventSkillsUpdated
	if err := e.Validate(); err != nil {
		t.Fatal(err)
	}
}

func TestValidateRejects(t *testing.T) {
	cases := map[string]func(*Event){
		"bad event id":   func(e *Event) { e.ID = "x" },
		"unknown type":   func(e *Event) { e.Type = "Other" },
		"bad employee":   func(e *Event) { e.EmployeeID = "e1" },
		"bad changed_by": func(e *Event) { e.ChangedBy = "" },
		"no time":        func(e *Event) { e.OccurredAt = time.Time{} },
		"no changes":     func(e *Event) { e.Changes = nil },
		"empty field":    func(e *Event) { e.Changes[0].Field = "" },
		"long field":     func(e *Event) { e.Changes[0].Field = strings.Repeat("a", 101) },
		"duplicate":      func(e *Event) { e.Changes[1].Field = e.Changes[0].Field },
		"too many": func(e *Event) {
			e.Changes = nil
			for i := 0; i <= 50; i++ {
				e.Changes = append(e.Changes, Change{Field: strings.Repeat("a", 1+i%50) + string(rune('a'+i/50))})
			}
		},
	}
	for name, mutate := range cases {
		e := validEvent()
		mutate(&e)
		var v *ValidationError
		if err := e.Validate(); !errors.As(err, &v) {
			t.Errorf("%s: want ValidationError, got %v", name, err)
		}
	}
}

func TestEntries(t *testing.T) {
	n := 0
	entries := validEvent().Entries(func() string { n++; return string(rune('a' + n)) })
	if len(entries) != 2 || entries[0].ID == entries[1].ID {
		t.Fatalf("%+v", entries)
	}
	e := entries[0]
	if e.EventID != evID || e.EmployeeID != emp || e.ChangedBy != usr || e.FieldName != "mobile_phone" ||
		e.OldValue != "0811111111" || e.NewValue != "0899999999" || !e.ChangedAt.Equal(t0) {
		t.Fatalf("%+v", e)
	}
}

func TestResolveDays(t *testing.T) {
	for raw, want := range map[string]int{"": 7, "7": 7, "30": 30, "90": 90} {
		if got, err := ResolveDays(raw, 7); err != nil || got != want {
			t.Errorf("%q: %d %v", raw, got, err)
		}
	}
	var v *ValidationError
	for _, bad := range []string{"0", "1", "8", "91", "-7", "abc", "7.5", " 7"} {
		if _, err := ResolveDays(bad, 7); !errors.As(err, &v) {
			t.Errorf("%q must be rejected", bad)
		}
	}
	if err := ValidateDefaultDays(30); err != nil {
		t.Error(err)
	}
	if ValidateDefaultDays(5) == nil {
		t.Error("5 is not an allowed default")
	}
}
