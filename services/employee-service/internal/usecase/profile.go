package usecase

import (
	"context"

	"github.com/employee-portal/employee-service/internal/domain"
)

type GetProfileUseCase struct{ employees domain.EmployeeRepository }

func NewGetProfileUseCase(r domain.EmployeeRepository) *GetProfileUseCase {
	return &GetProfileUseCase{employees: r}
}

// Execute returns the caller's own profile; the id comes from the token.
func (uc *GetProfileUseCase) Execute(ctx context.Context, caller Identity) (*domain.Employee, error) {
	return uc.employees.FindByID(ctx, caller.EmployeeID)
}

type UpdateProfileUseCase struct {
	employees domain.EmployeeRepository
	ids       IDGenerator
	now       Clock
}

func NewUpdateProfileUseCase(r domain.EmployeeRepository, ids IDGenerator, now Clock) *UpdateProfileUseCase {
	return &UpdateProfileUseCase{employees: r, ids: ids, now: now}
}

func (uc *UpdateProfileUseCase) Execute(ctx context.Context, caller Identity, in domain.ContactUpdate) (*domain.Employee, error) {
	if err := in.Normalize(); err != nil {
		return nil, err
	}
	return uc.employees.Update(ctx, caller.EmployeeID, func(e *domain.Employee) (*domain.Event, error) {
		changes := e.Apply(in)
		if len(changes) == 0 {
			return nil, nil
		}
		return newEvent(uc.ids, uc.now, domain.EventProfileUpdated, e, caller, changes...), nil
	})
}

// newEvent stamps the employee and builds the outbox event for the changes.
func newEvent(ids IDGenerator, clock Clock, typ string, e *domain.Employee, caller Identity, changes ...domain.FieldChange) *domain.Event {
	now := clock().UTC()
	e.UpdatedAt = now
	return &domain.Event{
		ID:         ids.NewID(),
		Type:       typ,
		EmployeeID: e.ID,
		ChangedBy:  caller.UserID,
		OccurredAt: now,
		Changes:    changes,
	}
}
