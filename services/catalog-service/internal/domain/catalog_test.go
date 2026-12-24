package domain

import (
	"errors"
	"strings"
	"testing"
)

func p(s string) *string { return &s }
func b(v bool) *bool     { return &v }

func TestNewSkill(t *testing.T) {
	s, err := NewSkill("id1", "  Go  ", "  fast  ")
	if err != nil || s.Name != "Go" || s.Description != "fast" || !s.IsActive || s.ID != "id1" {
		t.Fatalf("%+v %v", s, err)
	}
	var v *ValidationError
	for name, args := range map[string][2]string{
		"empty name": {"   ", ""},
		"long name":  {strings.Repeat("ก", 101), ""},
		"long desc":  {"Go", strings.Repeat("a", 501)},
	} {
		if _, err := NewSkill("id", args[0], args[1]); !errors.As(err, &v) {
			t.Errorf("%s must be rejected, got %v", name, err)
		}
	}
	if _, err := NewSkill("id", strings.Repeat("ก", 100), ""); err != nil {
		t.Errorf("100 runes is allowed: %v", err)
	}
}

func TestApply(t *testing.T) {
	s := &Skill{ID: "1", Name: "Go", Description: "old", IsActive: true}
	if err := s.Apply(SkillUpdate{IsActive: b(false)}); err != nil || s.IsActive || s.Name != "Go" || s.Description != "old" {
		t.Fatalf("deactivate only: %+v %v", s, err)
	}
	if err := s.Apply(SkillUpdate{Name: p(" Golang "), Description: p("")}); err != nil || s.Name != "Golang" || s.Description != "" {
		t.Fatalf("rename and clear description: %+v %v", s, err)
	}
	before := *s
	var v *ValidationError
	if err := s.Apply(SkillUpdate{Name: p("OK"), Description: p(strings.Repeat("a", 501))}); !errors.As(err, &v) || *s != before {
		t.Fatalf("a failed update must leave the skill untouched: %+v %v", s, err)
	}
	if err := s.Apply(SkillUpdate{Name: p("  ")}); !errors.As(err, &v) {
		t.Fatalf("blank name: %v", err)
	}
	if err := s.Apply(SkillUpdate{}); !errors.As(err, &v) {
		t.Fatalf("empty update: %v", err)
	}
}
