package usecase

import (
	"context"

	"github.com/employee-portal/user-service/internal/domain"
)

type GetProfileUseCase struct{ users domain.UserRepository }

func NewGetProfileUseCase(r domain.UserRepository) *GetProfileUseCase {
	return &GetProfileUseCase{users: r}
}

// Execute returns the caller's own profile; the id comes from the token.
func (uc *GetProfileUseCase) Execute(ctx context.Context, caller Identity) (*domain.User, error) {
	return uc.users.FindByID(ctx, caller.UserID)
}

// OrgCatalog reads departments and positions (catalog service).
type OrgCatalog interface {
	Org(ctx context.Context) (domain.OrgCatalog, error)
}

type UpdateProfileUseCase struct {
	users   domain.UserRepository
	catalog OrgCatalog
	ids     IDGenerator
	now     Clock
}

func NewUpdateProfileUseCase(r domain.UserRepository, c OrgCatalog, ids IDGenerator, now Clock) *UpdateProfileUseCase {
	return &UpdateProfileUseCase{users: r, catalog: c, ids: ids, now: now}
}

func (uc *UpdateProfileUseCase) Execute(ctx context.Context, caller Identity, in domain.ProfileUpdate) (*domain.User, error) {
	if err := in.Normalize(); err != nil {
		return nil, err
	}
	// Fetch before opening the DB transaction so no row lock is held during the HTTP call.
	var org domain.OrgCatalog
	if in.ChangesOrg() {
		var err error
		if org, err = uc.catalog.Org(ctx); err != nil {
			return nil, err
		}
	}
	return uc.users.Update(ctx, caller.UserID, func(u *domain.User) (*domain.Event, error) {
		orgChanges, err := u.ChangeOrg(in.DepartmentID, in.PositionID, org)
		if err != nil {
			return nil, err
		}
		changes := append(u.Apply(in), orgChanges...)
		if len(changes) == 0 {
			return nil, nil
		}
		return newEvent(uc.ids, uc.now, domain.EventProfileUpdated, u, caller, changes...), nil
	})
}

// newEvent stamps the user and builds the outbox event for the changes.
func newEvent(ids IDGenerator, clock Clock, typ string, u *domain.User, caller Identity, changes ...domain.FieldChange) *domain.Event {
	now := clock().UTC()
	u.UpdatedAt = now
	return &domain.Event{
		ID:         ids.NewID(),
		Type:       typ,
		UserID:     u.ID,
		ChangedBy:  caller.UserID,
		OccurredAt: now,
		Changes:    changes,
	}
}
