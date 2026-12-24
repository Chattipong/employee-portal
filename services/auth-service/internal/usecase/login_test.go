package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/employee-portal/auth-service/internal/domain"
)

type fakeRepo struct {
	users map[string]*domain.User
	err   error
}

func (f *fakeRepo) FindByEmail(_ context.Context, email string) (*domain.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	if u, ok := f.users[email]; ok {
		return u, nil
	}
	return nil, domain.ErrUserNotFound
}

// fakeHasher: "hash(x)" is the stored form of password x.
type fakeHasher struct{}

func (fakeHasher) Hash(p string) (string, error) { return "hash(" + p + ")", nil }
func (fakeHasher) Compare(h, p string) error {
	if h == "hash("+p+")" {
		return nil
	}
	return errors.New("mismatch")
}

type fakeTokens struct{ err error }

func (f fakeTokens) Issue(id Identity) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return "tok:" + id.UserID + ":" + id.EmployeeID + ":" + id.Role, nil
}
func (fakeTokens) Parse(string) (*Identity, error) { return nil, domain.ErrInvalidToken }

func user(active bool) *domain.User {
	return &domain.User{ID: "u1", EmployeeID: "e1", Email: "a@example.com",
		PasswordHash: "hash(secret-pw)", Role: domain.RoleEmployee, IsActive: active}
}

func TestLogin(t *testing.T) {
	repo := &fakeRepo{users: map[string]*domain.User{
		"a@example.com":        user(true),
		"inactive@example.com": user(false),
	}}
	uc := NewLoginUseCase(repo, fakeHasher{}, fakeTokens{})

	tests := []struct {
		name, email, password string
		wantErr               error
	}{
		{"ok", "a@example.com", "secret-pw", nil},
		{"email is normalized", "  A@Example.COM ", "secret-pw", nil},
		{"wrong password", "a@example.com", "nope", domain.ErrInvalidCredentials},
		{"unknown email", "ghost@example.com", "secret-pw", domain.ErrInvalidCredentials},
		{"inactive account", "inactive@example.com", "secret-pw", domain.ErrInvalidCredentials},
		{"empty password", "a@example.com", "", domain.ErrInvalidCredentials},
		{"empty email", "", "secret-pw", domain.ErrInvalidCredentials},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			out, err := uc.Execute(context.Background(), tc.email, tc.password)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr == nil && (out == nil || out.AccessToken != "tok:u1:e1:employee") {
				t.Fatalf("unexpected output: %+v", out)
			}
			if tc.wantErr != nil && out != nil {
				t.Fatal("output must be nil on failure")
			}
		})
	}
}

func TestLoginPropagatesInfrastructureErrors(t *testing.T) {
	boom := errors.New("db down")
	_, err := NewLoginUseCase(&fakeRepo{err: boom}, fakeHasher{}, fakeTokens{}).Execute(context.Background(), "a@example.com", "x")
	if !errors.Is(err, boom) || errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("want raw db error, got %v", err)
	}

	repo := &fakeRepo{users: map[string]*domain.User{"a@example.com": user(true)}}
	_, err = NewLoginUseCase(repo, fakeHasher{}, fakeTokens{err: boom}).Execute(context.Background(), "a@example.com", "secret-pw")
	if !errors.Is(err, boom) {
		t.Fatalf("want token error, got %v", err)
	}
}
