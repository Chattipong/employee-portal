package domain

import (
	"errors"
	"strings"
	"testing"
)

func p(s string) *string { return &s }

func TestNormalize(t *testing.T) {
	ok := []ContactUpdate{
		{Email: p("  a@example.com ")},
		{MobilePhone: p("081-111-1111")},
		{MobilePhone: p("+66 81 111 1111")},
		{Address: p(strings.Repeat("ก", 500))},
		{Email: p(""), MobilePhone: p(""), Address: p("")},
	}
	for _, u := range ok {
		if err := u.Normalize(); err != nil {
			t.Errorf("want ok, got %v", err)
		}
	}
	bad := map[string]ContactUpdate{
		"email":        {Email: p("not-an-email")},
		"mobile_phone": {MobilePhone: p("abc12345678")},
		"address":      {Address: p(strings.Repeat("a", 501))},
	}
	for field, u := range bad {
		var v *ValidationError
		if err := u.Normalize(); !errors.As(err, &v) || v.Field != field {
			t.Errorf("%s: got %v", field, err)
		}
	}
	display := ContactUpdate{Email: p("A <a@example.com>")}
	if display.Normalize() == nil {
		t.Error("display-name form must be rejected")
	}
	if err := (&ContactUpdate{}).Normalize(); !errors.Is(err, ErrNoChanges) {
		t.Errorf("empty update: got %v", err)
	}
}

func TestApply(t *testing.T) {
	e := &Employee{FirstName: "A", LastName: "B", Email: "old@example.com", MobilePhone: "0811111111"}
	changes := e.Apply(ContactUpdate{Email: p("new@example.com"), MobilePhone: p("0811111111"), Address: p("")})
	if len(changes) != 1 || changes[0] != (FieldChange{"email", "old@example.com", "new@example.com"}) {
		t.Fatalf("only real changes expected, got %+v", changes)
	}
	if e.FirstName != "A" || e.LastName != "B" || e.Email != "new@example.com" {
		t.Fatalf("unexpected state: %+v", e)
	}
}
