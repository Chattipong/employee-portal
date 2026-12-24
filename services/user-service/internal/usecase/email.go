package usecase

import (
	"context"

	"github.com/employee-portal/user-service/internal/domain"
)

// ChangeEmailUseCase changes the account's email: the address used to sign in
// and shown on the profile. It is a command on the User aggregate, so the
// employee profile is not touched.
type ChangeEmailUseCase struct {
	users  domain.UserRepository
	hasher PasswordHasher
	ids    IDGenerator
	now    Clock
}

func NewChangeEmailUseCase(u domain.UserRepository, h PasswordHasher, ids IDGenerator, now Clock) *ChangeEmailUseCase {
	return &ChangeEmailUseCase{users: u, hasher: h, ids: ids, now: now}
}

// Execute requires the current password: this changes how the user signs in.
// Possible errors: *ValidationError, ErrIncorrectPassword, ErrEmailTaken,
// ErrUserNotFound. Setting the same email again succeeds without an event.
func (uc *ChangeEmailUseCase) Execute(ctx context.Context, caller Identity, newEmail, currentPassword string) (*domain.User, error) {
	email, err := domain.NewEmail(newEmail)
	if err != nil {
		return nil, err
	}
	return uc.users.Update(ctx, caller.UserID, func(u *domain.User) (*domain.Event, error) {
		if currentPassword == "" || uc.hasher.Compare(u.PasswordHash, currentPassword) != nil {
			return nil, domain.ErrIncorrectPassword
		}
		change, changed := u.ChangeEmail(email)
		if !changed {
			return nil, nil
		}
		now := uc.now().UTC()
		return &domain.Event{
			ID:         uc.ids.NewID(),
			Type:       domain.EventUserEmailChange,
			EmployeeID: u.EmployeeID, // History is keyed by employee
			ChangedBy:  u.ID,
			OccurredAt: now,
			Changes:    []domain.FieldChange{change},
		}, nil
	})
}
