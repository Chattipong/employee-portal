package usecase

import (
	"context"

	"github.com/employee-portal/catalog-service/internal/domain"
)

// OrgAdminUseCase manages departments and positions (admin screen).
type OrgAdminUseCase struct {
	org domain.OrgRepository
	ids IDGenerator
}

func NewOrgAdminUseCase(r domain.OrgRepository, ids IDGenerator) *OrgAdminUseCase {
	return &OrgAdminUseCase{org: r, ids: ids}
}

func (uc *OrgAdminUseCase) DepartmentPage(ctx context.Context, page, pageSize int, search string) (*domain.Page[domain.Department], error) {
	if err := domain.ValidatePaging(page, pageSize); err != nil {
		return nil, err
	}
	search, err := domain.CleanSearch(search)
	if err != nil {
		return nil, err
	}
	items, total, err := uc.org.PageDepartments(ctx, search, (page-1)*pageSize, pageSize)
	if err != nil {
		return nil, err
	}
	return &domain.Page[domain.Department]{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

func (uc *OrgAdminUseCase) PositionPage(ctx context.Context, page, pageSize int, search string) (*domain.Page[domain.Position], error) {
	if err := domain.ValidatePaging(page, pageSize); err != nil {
		return nil, err
	}
	search, err := domain.CleanSearch(search)
	if err != nil {
		return nil, err
	}
	items, total, err := uc.org.PagePositions(ctx, search, (page-1)*pageSize, pageSize)
	if err != nil {
		return nil, err
	}
	return &domain.Page[domain.Position]{Items: items, Total: total, Page: page, PageSize: pageSize}, nil
}

func (uc *OrgAdminUseCase) CreateDepartment(ctx context.Context, name, description string) (*domain.Department, error) {
	d, err := domain.NewDepartment(uc.ids.NewID(), name, description)
	if err != nil {
		return nil, err
	}
	if err := uc.org.CreateDepartment(ctx, d); err != nil {
		return nil, err
	}
	return d, nil
}

func (uc *OrgAdminUseCase) CreatePosition(ctx context.Context, departmentID, name, description string) (*domain.Position, error) {
	p, err := domain.NewPosition(uc.ids.NewID(), departmentID, name, description)
	if err != nil {
		return nil, err
	}
	if err := uc.org.CreatePosition(ctx, p); err != nil {
		return nil, err
	}
	return p, nil
}

func (uc *OrgAdminUseCase) UpdateDepartment(ctx context.Context, id string, in domain.SkillUpdate) (*domain.Department, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	return uc.org.UpdateDepartment(ctx, id, func(d *domain.Department) error { return d.Apply(in) })
}

func (uc *OrgAdminUseCase) UpdatePosition(ctx context.Context, id string, in domain.SkillUpdate) (*domain.Position, error) {
	if err := in.Validate(); err != nil {
		return nil, err
	}
	return uc.org.UpdatePosition(ctx, id, func(p *domain.Position) error { return p.Apply(in) })
}

// Delete removes a catalog entry. Profiles live in another service, so an entry
// someone holds can be deleted; their profile then no longer shows it.
func (uc *OrgAdminUseCase) Delete(ctx context.Context, kind domain.Kind, id string) error {
	return uc.org.Delete(ctx, kind, id)
}
