package usecase

import (
	"context"

	"github.com/employee-portal/catalog-service/internal/domain"
)

type ListSkillsUseCase struct{ skills domain.SkillRepository }

func NewListSkillsUseCase(r domain.SkillRepository) *ListSkillsUseCase {
	return &ListSkillsUseCase{skills: r}
}

func (uc *ListSkillsUseCase) Execute(ctx context.Context, includeInactive bool) ([]domain.Skill, error) {
	return uc.skills.List(ctx, includeInactive)
}

type ListSkillsPageUseCase struct{ skills domain.SkillRepository }

func NewListSkillsPageUseCase(r domain.SkillRepository) *ListSkillsPageUseCase {
	return &ListSkillsPageUseCase{skills: r}
}

// Execute returns the skills matching search (all when empty), newest first, one page at a time (admin screen).
func (uc *ListSkillsPageUseCase) Execute(ctx context.Context, page, pageSize int, search string) (*domain.SkillPage, error) {
	if err := domain.ValidatePaging(page, pageSize); err != nil {
		return nil, err
	}
	search, err := domain.CleanSearch(search)
	if err != nil {
		return nil, err
	}
	items, total, err := uc.skills.ListPage(ctx, search, (page-1)*pageSize, pageSize)
	if err != nil {
		return nil, err
	}
	return &domain.SkillPage{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

type CreateSkillUseCase struct {
	skills domain.SkillRepository
	ids    IDGenerator
}

func NewCreateSkillUseCase(r domain.SkillRepository, ids IDGenerator) *CreateSkillUseCase {
	return &CreateSkillUseCase{skills: r, ids: ids}
}

func (uc *CreateSkillUseCase) Execute(ctx context.Context, name, description string) (*domain.Skill, error) {
	s, err := domain.NewSkill(uc.ids.NewID(), name, description)
	if err != nil {
		return nil, err
	}
	if err := uc.skills.Create(ctx, s); err != nil {
		return nil, err
	}
	return s, nil
}

type UpdateSkillUseCase struct{ skills domain.SkillRepository }

func NewUpdateSkillUseCase(r domain.SkillRepository) *UpdateSkillUseCase {
	return &UpdateSkillUseCase{skills: r}
}

func (uc *UpdateSkillUseCase) Execute(ctx context.Context, id string, in domain.SkillUpdate) (*domain.Skill, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	return uc.skills.Update(ctx, id, func(s *domain.Skill) error { return s.Apply(in) })
}
