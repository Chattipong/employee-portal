package domain

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

func p(s string) *string { return &s }

func TestNormalize(t *testing.T) {
	ok := []ProfileUpdate{
		{MobilePhone: p("0811111111")},
		{Address: p(strings.Repeat("ก", 500))},
		{MobilePhone: p(""), Address: p("")},
	}
	for _, u := range ok {
		if err := u.Normalize(); err != nil {
			t.Errorf("want ok, got %v", err)
		}
	}
	for _, phone := range []string{"081-111-1111", "+66811111111", "081111111", "08111111111"} {
		u := ProfileUpdate{MobilePhone: p(phone)}
		var v *ValidationError
		if err := u.Normalize(); !errors.As(err, &v) || v.Field != "mobilePhone" {
			t.Errorf("%q: want mobilePhone error, got %v", phone, err)
		}
	}
	bad := map[string]ProfileUpdate{
		"mobilePhone": {MobilePhone: p("abc1234567")},
		"address":     {Address: p(strings.Repeat("a", 501))},
	}
	for field, u := range bad {
		var v *ValidationError
		if err := u.Normalize(); !errors.As(err, &v) || v.Field != field {
			t.Errorf("%s: got %v", field, err)
		}
	}
	if err := (&ProfileUpdate{}).Normalize(); !errors.Is(err, ErrNoChanges) {
		t.Errorf("empty update: got %v", err)
	}
}

func TestApply(t *testing.T) {
	e := &User{FirstName: "A", LastName: "B", MobilePhone: "0811111111", Address: "old"}
	changes := e.Apply(ProfileUpdate{MobilePhone: p("0811111111"), Address: p("new")})
	if len(changes) != 1 || changes[0] != (FieldChange{"address", "old", "new"}) {
		t.Fatalf("only real changes expected, got %+v", changes)
	}
	if e.FirstName != "A" || e.LastName != "B" || e.Address != "new" {
		t.Fatalf("unexpected state: %+v", e)
	}
}

// Contact updates must not be able to touch the sign-in email.
func TestProfileUpdateHasNoEmail(t *testing.T) {
	if _, has := reflect.TypeOf(ProfileUpdate{}).FieldByName("Email"); has {
		t.Fatal("ProfileUpdate must not carry an email")
	}
}
