package usecase

import (
	"context"
	"errors"
	"strings"

	"github.com/employee-portal/auth-service/internal/domain"
)

type LoginOutput struct {
	AccessToken string
	Identity    Identity
}

type LoginUseCase struct {
	users  domain.UserRepository
	hasher PasswordHasher
	tokens TokenService
	// dummyHash is compared when the email is unknown so response time does
	// not reveal whether an account exists.
	dummyHash string
}

func NewLoginUseCase(users domain.UserRepository, hasher PasswordHasher, tokens TokenService) *LoginUseCase {
	dummy, _ := hasher.Hash("dummy-password")
	return &LoginUseCase{users: users, hasher: hasher, tokens: tokens, dummyHash: dummy}
}

func NormalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

func (uc *LoginUseCase) Execute(ctx context.Context, email, password string) (*LoginOutput, error) {
	email = NormalizeEmail(email)
	if email == "" || password == "" {
		return nil, domain.ErrInvalidCredentials
	}

	u, err := uc.users.FindByEmail(ctx, email)
	if errors.Is(err, domain.ErrUserNotFound) {
		_ = uc.hasher.Compare(uc.dummyHash, password)
		return nil, domain.ErrInvalidCredentials
	}
	if err != nil {
		return nil, err
	}

	if uc.hasher.Compare(u.PasswordHash, password) != nil || !u.CanLogin() {
		return nil, domain.ErrInvalidCredentials
	}

	id := Identity{UserID: u.ID, EmployeeID: u.EmployeeID, Role: u.Role}
	tok, err := uc.tokens.Issue(id)
	if err != nil {
		return nil, err
	}
	return &LoginOutput{AccessToken: tok, Identity: id}, nil
}
