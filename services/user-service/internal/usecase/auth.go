package usecase

import (
	"context"
	"errors"
	"strings"
	"time"

	"github.com/employee-portal/user-service/internal/domain"
)

// Session is what a successful login or refresh hands to the client.
type Session struct {
	AccessToken  string
	RefreshToken string
	Identity     Identity
}

// sessionIssuer creates the token pair; shared by login and refresh.
type sessionIssuer struct {
	access     TokenIssuer
	refresh    RefreshTokenGenerator
	store      domain.RefreshTokenRepository
	ids        IDGenerator
	now        Clock
	refreshTTL time.Duration
}

func (s sessionIssuer) accessToken(u *domain.User) (Identity, string, error) {
	id := Identity{UserID: u.ID, EmployeeID: u.EmployeeID, Role: u.Role}
	tok, err := s.access.Issue(id)
	return id, tok, err
}

func (s sessionIssuer) newRefresh(userID string) (raw string, rec domain.RefreshToken, err error) {
	raw, hash, err := s.refresh.Generate()
	if err != nil {
		return "", domain.RefreshToken{}, err
	}
	now := s.now()
	return raw, domain.RefreshToken{ID: s.ids.NewID(), UserID: userID, TokenHash: hash,
		ExpiresAt: now.Add(s.refreshTTL), CreatedAt: now}, nil
}

func NormalizeEmail(e string) string { return strings.ToLower(strings.TrimSpace(e)) }

// ---- login ----

type LoginUseCase struct {
	users     domain.UserRepository
	hasher    PasswordHasher
	dummyHash string // compared when the email is unknown, to equalise timing
	sessions  sessionIssuer
}

func NewLoginUseCase(users domain.UserRepository, hasher PasswordHasher, access TokenIssuer,
	refresh RefreshTokenGenerator, store domain.RefreshTokenRepository, ids IDGenerator, now Clock, refreshTTL time.Duration) *LoginUseCase {
	dummy, _ := hasher.Hash("dummy-password")
	return &LoginUseCase{users: users, hasher: hasher, dummyHash: dummy,
		sessions: sessionIssuer{access, refresh, store, ids, now, refreshTTL}}
}

// Execute fails with ErrInvalidCredentials for an unknown email, a wrong
// password and an inactive account alike, so callers cannot tell them apart.
func (uc *LoginUseCase) Execute(ctx context.Context, email, password string) (*Session, error) {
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
	id, access, err := uc.sessions.accessToken(u)
	if err != nil {
		return nil, err
	}
	raw, rec, err := uc.sessions.newRefresh(u.ID)
	if err != nil {
		return nil, err
	}
	if err := uc.sessions.store.Create(ctx, rec); err != nil {
		return nil, err
	}
	return &Session{AccessToken: access, RefreshToken: raw, Identity: id}, nil
}

// ---- refresh ----

type RefreshUseCase struct {
	users    domain.UserRepository
	sessions sessionIssuer
}

func NewRefreshUseCase(users domain.UserRepository, access TokenIssuer, refresh RefreshTokenGenerator,
	store domain.RefreshTokenRepository, ids IDGenerator, now Clock, refreshTTL time.Duration) *RefreshUseCase {
	return &RefreshUseCase{users: users, sessions: sessionIssuer{access, refresh, store, ids, now, refreshTTL}}
}

// Execute exchanges a refresh token for a new pair. Each refresh token works
// once (rotation); a replayed one revokes the user's whole session set.
func (uc *RefreshUseCase) Execute(ctx context.Context, rawRefresh string) (*Session, error) {
	if rawRefresh == "" {
		return nil, domain.ErrInvalidRefreshToken
	}
	raw, next, err := uc.sessions.newRefresh("") // user id is filled in by Rotate
	if err != nil {
		return nil, err
	}
	userID, err := uc.sessions.store.Rotate(ctx, uc.sessions.refresh.Hash(rawRefresh), uc.sessions.now(), next)
	if err != nil {
		return nil, err
	}
	u, err := uc.users.FindByID(ctx, userID)
	if errors.Is(err, domain.ErrUserNotFound) || (err == nil && !u.CanLogin()) {
		_ = uc.sessions.store.Revoke(ctx, next.TokenHash, uc.sessions.now())
		return nil, domain.ErrInvalidRefreshToken
	}
	if err != nil {
		return nil, err
	}
	id, access, err := uc.sessions.accessToken(u)
	if err != nil {
		return nil, err
	}
	return &Session{AccessToken: access, RefreshToken: raw, Identity: id}, nil
}

// ---- logout ----

type LogoutUseCase struct {
	store   domain.RefreshTokenRepository
	refresh RefreshTokenGenerator
	now     Clock
}

func NewLogoutUseCase(store domain.RefreshTokenRepository, refresh RefreshTokenGenerator, now Clock) *LogoutUseCase {
	return &LogoutUseCase{store: store, refresh: refresh, now: now}
}

// Execute revokes the refresh token. It is idempotent: logging out twice, or
// with an unknown token, succeeds.
func (uc *LogoutUseCase) Execute(ctx context.Context, rawRefresh string) error {
	if rawRefresh == "" {
		return nil
	}
	return uc.store.Revoke(ctx, uc.refresh.Hash(rawRefresh), uc.now())
}

// ---- me ----

type GetMeUseCase struct{ users domain.UserRepository }

func NewGetMeUseCase(u domain.UserRepository) *GetMeUseCase { return &GetMeUseCase{users: u} }

func (uc *GetMeUseCase) Execute(ctx context.Context, caller Identity) (*domain.User, error) {
	return uc.users.FindByID(ctx, caller.UserID)
}
