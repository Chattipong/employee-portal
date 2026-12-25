package usecase

import (
	"context"

	"github.com/employee-portal/user-service/internal/domain"
)

// SkillCatalog reads the skill catalog (catalog service).
type SkillCatalog interface {
	ListSkills(ctx context.Context) ([]domain.Skill, error)
}

type UpdateSkillsUseCase struct {
	users   domain.UserRepository
	catalog SkillCatalog
	ids     IDGenerator
	now     Clock
}

func NewUpdateSkillsUseCase(r domain.UserRepository, c SkillCatalog, ids IDGenerator, now Clock) *UpdateSkillsUseCase {
	return &UpdateSkillsUseCase{users: r, catalog: c, ids: ids, now: now}
}

// Execute replaces the caller's skill set.
func (uc *UpdateSkillsUseCase) Execute(ctx context.Context, caller Identity, skillIDs []string) (*domain.User, error) {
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
	return uc.users.Update(ctx, caller.UserID, func(u *domain.User) (*domain.Event, error) {
		change, err := u.ReplaceSkills(ids, catalog)
		if err != nil || change == nil {
			return nil, err
		}
		return newEvent(uc.ids, uc.now, domain.EventSkillsUpdated, u, caller, *change), nil
	})
}
