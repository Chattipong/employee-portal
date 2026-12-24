package domain

import (
	"errors"
	"strings"
	"testing"
)

func TestNewEmail(t *testing.T) {
	for in, want := range map[string]string{
		"a@example.com":          "a@example.com",
		"  A@Example.COM ":       "a@example.com",
		"first.last+x@sub.co.th": "first.last+x@sub.co.th",
	} {
		e, err := NewEmail(in)
		if err != nil || e.String() != want {
			t.Errorf("%q: %q %v", in, e, err)
		}
	}
}

func TestNewEmailRejects(t *testing.T) {
	long := strings.Repeat("a", 250) + "@b.com"
	for _, in := range []string{"", "   ", "not-an-email", "a@", "@b.com", "A <a@example.com>", "a@b.com, c@d.com", long} {
		var v *ValidationError
		if _, err := NewEmail(in); !errors.As(err, &v) || v.Field != "email" {
			t.Errorf("%q must be rejected, got %v", in, err)
		}
	}
}

func TestEmailEquality(t *testing.T) {
	if MustEmail("A@b.com") != MustEmail("a@B.com") {
		t.Fatal("emails differing only in case must be equal")
	}
	if !(Email{}).IsZero() || MustEmail("a@b.com").IsZero() {
		t.Fatal("IsZero")
	}
}
