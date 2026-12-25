package domain

import "context"

type SkillRepository interface {
	List(ctx context.Context, includeInactive bool) ([]Skill, error)
	// ListPage returns one page of all skills (inactive included), newest first, and how many there are in total.
	ListPage(ctx context.Context, offset, limit int) ([]Skill, int, error)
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
	// Page* return one page of everything (inactive included), newest first, and the total.
	PageDepartments(ctx context.Context, offset, limit int) ([]Department, int, error)
	PagePositions(ctx context.Context, offset, limit int) ([]Position, int, error)
	// Create* and Update* return ErrConflict when the name is taken (ignoring case).
	CreateDepartment(ctx context.Context, d *Department) error
	CreatePosition(ctx context.Context, p *Position) error
	UpdateDepartment(ctx context.Context, id string, mutate func(*Department) error) (*Department, error)
	UpdatePosition(ctx context.Context, id string, mutate func(*Position) error) (*Position, error)
}
