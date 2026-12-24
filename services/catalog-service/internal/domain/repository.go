package domain

import "context"

type SkillRepository interface {
	List(ctx context.Context, includeInactive bool) ([]Skill, error)
	// Create returns ErrConflict when the name exists (case-insensitive).
	Create(ctx context.Context, s *Skill) error
	// Update loads the skill under a row lock, calls mutate, and saves.
	// Returns ErrNotFound or ErrConflict.
	Update(ctx context.Context, id string, mutate func(*Skill) error) (*Skill, error)
}

type OrgRepository interface {
	ListDepartments(ctx context.Context, includeInactive bool) ([]Department, error)
	// departmentID "" = all departments.
	ListPositions(ctx context.Context, departmentID string, includeInactive bool) ([]Position, error)
}
