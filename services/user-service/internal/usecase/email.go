package usecase

import (
	"context"

	"github.com/employee-portal/user-service/internal/domain"
)

// ChangeEmailUseCase changes the account's email: the address used to sign in
// and shown on the profile. It is separate from the profile update because it
// needs the current password.
type ChangeEmailUseCase struct {
	users    domain.UserRepository
	hasher   PasswordHasher
	sessions domain.RefreshTokenRepository
	refresh  RefreshTokenGenerator
	ids      IDGenerator
	now      Clock
}

func NewChangeEmailUseCase(u domain.UserRepository, h PasswordHasher, sessions domain.RefreshTokenRepository,
	refresh RefreshTokenGenerator, ids IDGenerator, now Clock) *ChangeEmailUseCase {
	return &ChangeEmailUseCase{users: u, hasher: h, sessions: sessions, refresh: refresh, ids: ids, now: now}
}

// Execute requires the current password: this changes how the user signs in.
// Possible errors: *ValidationError, ErrIncorrectPassword, ErrEmailTaken,
// ErrUserNotFound. Setting the same email again succeeds without an event.
//
// On success every other session of the user is ended; keepRefresh is the
// caller's own refresh token, which stays valid. Access tokens already handed
// out work until they expire.
func (uc *ChangeEmailUseCase) Execute(ctx context.Context, caller Identity, newEmail, currentPassword, keepRefresh string) (*domain.User, error) {
	email, err := domain.NewEmail(newEmail)
	if err != nil {
		return nil, err
	}
	u, err := uc.users.Update(ctx, caller.UserID, func(u *domain.User) (*domain.Event, error) {
		if currentPassword == "" || uc.hasher.Compare(u.PasswordHash, currentPassword) != nil {
			return nil, domain.ErrIncorrectPassword
		}
		change, changed := u.ChangeEmail(email)
		if !changed {
			return nil, nil
		}
		return newEvent(uc.ids, uc.now, domain.EventUserEmailChange, u, caller, change), nil
	})
	if err != nil {
		return nil, err
	}
	keepHash := ""
	if keepRefresh != "" {
		keepHash = uc.refresh.Hash(keepRefresh)
	}
	// Also runs when the address is unchanged, so a retry after a failure here
	// still ends the other sessions.
	if err := uc.sessions.DeleteOthers(ctx, caller.UserID, keepHash); err != nil {
		return nil, err
	}
	return u, nil
}
