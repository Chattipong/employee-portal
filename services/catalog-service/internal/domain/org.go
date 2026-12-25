package domain

import "strings"

// Departments and positions follow the same naming and activation rules as
// skills, so they reuse Skill's validation.

// NewDepartment validates input and builds an active department.
func NewDepartment(id, name, description string) (*Department, error) {
	s, err := NewSkill(id, name, description)
	if err != nil {
		return nil, err
	}
	return (*Department)(s), nil
}

// Apply validates and applies the update to d. d is untouched on error.
func (d *Department) Apply(u SkillUpdate) error { return (*Skill)(d).Apply(u) }

// NewPosition builds an active position inside a department.
func NewPosition(id, departmentID, name, description string) (*Position, error) {
	departmentID = strings.TrimSpace(departmentID)
	if departmentID == "" {
		return nil, &ValidationError{"departmentId", "is required"}
	}
	s, err := NewSkill(id, name, description)
	if err != nil {
		return nil, err
	}
	return &Position{ID: s.ID, DepartmentID: departmentID, Name: s.Name, Description: s.Description, IsActive: true}, nil
}

// Apply updates a position. Its department is fixed: employees hold the pair
// (department, position), so moving one would break their profiles.
func (p *Position) Apply(u SkillUpdate) error {
	s := Skill{ID: p.ID, Name: p.Name, Description: p.Description, IsActive: p.IsActive}
	if err := s.Apply(u); err != nil {
		return err
	}
	p.Name, p.Description, p.IsActive = s.Name, s.Description, s.IsActive
	return nil
}

// Page is one page of an admin list.
type Page[T any] struct {
	Items    []T
	Total    int
	Page     int
	PageSize int
}

// Kind names a catalog list.
type Kind string

const (
	KindSkill      Kind = "skills"
	KindDepartment Kind = "departments"
	KindPosition   Kind = "positions"
)
