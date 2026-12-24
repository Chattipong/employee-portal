package domain

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func p(s string) *string { return &s }

func TestNormalize(t *testing.T) {
	ok := []ContactUpdate{
		{MobilePhone: p("081-111-1111")},
		{MobilePhone: p("+66 81 111 1111")},
		{Address: p(strings.Repeat("ก", 500))},
		{MobilePhone: p(""), Address: p("")},
	}
	for _, u := range ok {
		if err := u.Normalize(); err != nil {
			t.Errorf("want ok, got %v", err)
		}
	}
	bad := map[string]ContactUpdate{
		"mobile_phone": {MobilePhone: p("abc12345678")},
		"address":      {Address: p(strings.Repeat("a", 501))},
	}
	for field, u := range bad {
		var v *ValidationError
		if err := u.Normalize(); !errors.As(err, &v) || v.Field != field {
			t.Errorf("%s: got %v", field, err)
		}
	}
	if err := (&ContactUpdate{}).Normalize(); !errors.Is(err, ErrNoChanges) {
		t.Errorf("empty update: got %v", err)
	}
}

func TestApply(t *testing.T) {
	e := &Employee{FirstName: "A", LastName: "B", MobilePhone: "0811111111", Address: "old"}
	changes := e.Apply(ContactUpdate{MobilePhone: p("0811111111"), Address: p("new")})
	if len(changes) != 1 || changes[0] != (FieldChange{"address", "old", "new"}) {
		t.Fatalf("only real changes expected, got %+v", changes)
	}
	if e.FirstName != "A" || e.LastName != "B" || e.Address != "new" {
		t.Fatalf("unexpected state: %+v", e)
	}
}

// The email is not part of the profile any more: it belongs to the User.
func TestContactUpdateHasNoEmail(t *testing.T) {
	if _, has := reflect.TypeOf(ContactUpdate{}).FieldByName("Email"); has {
		t.Fatal("ContactUpdate must not carry an email")
	}
	if _, has := reflect.TypeOf(Employee{}).FieldByName("Email"); has {
		t.Fatal("Employee must not carry an email")
	}
}
