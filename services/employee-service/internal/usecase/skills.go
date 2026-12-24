package usecase

import (
	"context"

	"github.com/employee-portal/employee-service/internal/domain"
)

// SkillCatalog reads the skill catalog (catalog service).
type SkillCatalog interface {
	ListSkills(ctx context.Context) ([]domain.Skill, error)
}

type UpdateSkillsUseCase struct {
	employees domain.EmployeeRepository
	catalog   SkillCatalog
	ids       IDGenerator
	now       Clock
}

func NewUpdateSkillsUseCase(r domain.EmployeeRepository, c SkillCatalog, ids IDGenerator, now Clock) *UpdateSkillsUseCase {
	return &UpdateSkillsUseCase{employees: r, catalog: c, ids: ids, now: now}
}

// Execute replaces the caller's skill set.
func (uc *UpdateSkillsUseCase) Execute(ctx context.Context, caller Identity, skillIDs []string) (*domain.Employee, error) {
	ids, err := domain.NormalizeSkillIDs(skillIDs)
	if err != nil {
		return nil, err
	}
	// Fetch before opening the DB transaction so no row lock is held during the HTTP call.
	list, err := uc.catalog.ListSkills(ctx)
	if err != nil {
		return nil, err
	}
	catalog := make(map[string]domain.Skill, len(list))
	for _, s := range list {
		catalog[s.ID] = s
	}
	return uc.employees.Update(ctx, caller.EmployeeID, func(e *domain.Employee) (*domain.Event, error) {
		change, err := e.ReplaceSkills(ids, catalog)
		if err != nil || change == nil {
			return nil, err
		}
		return newEvent(uc.ids, uc.now, domain.EventSkillsUpdated, e, caller, *change), nil
	})
}
