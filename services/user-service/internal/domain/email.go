package domain

import (
	"net/mail"
	"strings"
)

const maxEmailLen = 255

// Email is a value object: always trimmed, lower-case and valid. Two Emails
// are equal when their addresses are. The zero value means "no email".
type Email struct{ v string }

// NewEmail validates and normalizes raw input ("  A@Example.COM " -> a@example.com).
func NewEmail(raw string) (Email, error) {
	s := strings.ToLower(strings.TrimSpace(raw))
	if s == "" {
		return Email{}, &ValidationError{"email", "is required"}
	}
	a, err := mail.ParseAddress(s)
	// a.Address != s rejects display names ("A <a@b.com>") and other decoration
	if err != nil || a.Address != s || len(s) > maxEmailLen {
		return Email{}, &ValidationError{"email", "must be a valid email address"}
	}
	return Email{v: s}, nil
}

// MustEmail is for values known to be valid (seed data, tests).
func MustEmail(s string) Email {
	e, err := NewEmail(s)
	if err != nil {
		panic(err)
	}
	return e
}

func (e Email) String() string { return e.v }
func (e Email) IsZero() bool   { return e.v == "" }
