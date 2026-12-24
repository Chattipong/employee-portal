package domain

import "testing"

func TestChangeEmail(t *testing.T) {
	u := &User{Email: MustEmail("old@example.com")}
	c, changed := u.ChangeEmail(MustEmail("new@example.com"))
	if !changed || c != (FieldChange{"email", "old@example.com", "new@example.com"}) || u.Email.String() != "new@example.com" {
		t.Fatalf("%+v %v %v", c, changed, u.Email)
	}
	if _, changed := u.ChangeEmail(MustEmail("NEW@example.com")); changed {
		t.Fatal("the same address (any case) is not a change")
	}
}

func TestCanLogin(t *testing.T) {
	if !(&User{IsActive: true}).CanLogin() || (&User{}).CanLogin() {
		t.Fatal("only active users can sign in")
	}
}
