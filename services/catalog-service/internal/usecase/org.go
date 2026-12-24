package usecase

import (
	"context"

	"github.com/employee-portal/catalog-service/internal/domain"
)

type ListDepartmentsUseCase struct{ org domain.OrgRepository }

func NewListDepartmentsUseCase(r domain.OrgRepository) *ListDepartmentsUseCase {
	return &ListDepartmentsUseCase{org: r}
}

func (uc *ListDepartmentsUseCase) Execute(ctx context.Context, includeInactive bool) ([]domain.Department, error) {
	return uc.org.ListDepartments(ctx, includeInactive)
}

type ListPositionsUseCase struct{ org domain.OrgRepository }

func NewListPositionsUseCase(r domain.OrgRepository) *ListPositionsUseCase {
	return &ListPositionsUseCase{org: r}
}

func (uc *ListPositionsUseCase) Execute(ctx context.Context, departmentID string, includeInactive bool) ([]domain.Position, error) {
	return uc.org.ListPositions(ctx, departmentID, includeInactive)
}
