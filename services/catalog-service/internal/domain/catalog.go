// Package domain contains entities, business rules and repository ports.
// It imports nothing outside the standard library.
package domain

import (
	"errors"
	"fmt"
	"strings"
	"unicode/utf8"
)

const RoleAdmin = "admin"

var (
	ErrNotFound     = errors.New("resource not found")
	ErrConflict     = errors.New("skill name already exists")
	ErrInvalidToken = errors.New("invalid or expired token")
)

// ValidationError describes a rejected input; the message is safe to show.
type ValidationError struct{ Field, Message string }

func (e *ValidationError) Error() string { return fmt.Sprintf("%s: %s", e.Field, e.Message) }

const (
	maxNameLen        = 100
	maxDescriptionLen = 500
)

type Skill struct {
	ID          string
	Name        string
	Description string // "" = none
	IsActive    bool
}

type Department struct {
	ID          string
	Name        string
	Description string
	IsActive    bool
}

type Position struct {
	ID           string
	DepartmentID string
	Name         string
	Description  string
	IsActive     bool
}

func cleanName(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" {
		return "", &ValidationError{"name", "is required"}
	}
	if utf8.RuneCountInString(v) > maxNameLen {
		return "", &ValidationError{"name", fmt.Sprintf("must be at most %d characters", maxNameLen)}
	}
	return v, nil
}

func cleanDescription(v string) (string, error) {
	v = strings.TrimSpace(v)
	if utf8.RuneCountInString(v) > maxDescriptionLen {
		return "", &ValidationError{"description", fmt.Sprintf("must be at most %d characters", maxDescriptionLen)}
	}
	return v, nil
}

// NewSkill validates input and builds an active skill.
func NewSkill(id, name, description string) (*Skill, error) {
	n, err := cleanName(name)
	if err != nil {
		return nil, err
	}
	d, err := cleanDescription(description)
	if err != nil {
		return nil, err
	}
	return &Skill{ID: id, Name: n, Description: d, IsActive: true}, nil
}

// SkillUpdate: nil = leave unchanged. An empty description clears it.
type SkillUpdate struct {
	Name        *string
	Description *string
	IsActive    *bool
}

func (u SkillUpdate) Validate() error {
	if u.Name == nil && u.Description == nil && u.IsActive == nil {
		return &ValidationError{"body", "no fields to update"}
	}
	return nil
}

// Apply validates and applies the update to s. s is untouched on error.
func (s *Skill) Apply(u SkillUpdate) error {
	if err := u.Validate(); err != nil {
		return err
	}
	next := *s
	if u.Name != nil {
		n, err := cleanName(*u.Name)
		if err != nil {
			return err
		}
		next.Name = n
	}
	if u.Description != nil {
		d, err := cleanDescription(*u.Description)
		if err != nil {
			return err
		}
		next.Description = d
	}
	if u.IsActive != nil {
		next.IsActive = *u.IsActive
	}
	*s = next
	return nil
}
