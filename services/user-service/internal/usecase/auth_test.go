package usecase

import (
	"context"
	"errors"
	"strconv"
	"testing"
	"time"

	"github.com/employee-portal/user-service/internal/domain"
)

var t0 = time.Date(2026, 12, 24, 8, 0, 0, 0, time.UTC)

type fakeUsers struct {
	byEmail map[string]*domain.User
	err     error
	events  []domain.Event
}

func (f *fakeUsers) FindByEmail(_ context.Context, email string) (*domain.User, error) {
	if f.err != nil {
		return nil, f.err
	}
	if u, ok := f.byEmail[email]; ok {
		return u, nil
	}
	return nil, domain.ErrUserNotFound
}

func (f *fakeUsers) FindByID(_ context.Context, id string) (*domain.User, error) {
	for _, u := range f.byEmail {
		if u.ID == id {
			return u, nil
		}
	}
	return nil, domain.ErrUserNotFound
}

// Update mirrors the Postgres contract: row lock + mutate, an event is saved
// only when mutate returns one, and emails are unique.
func (f *fakeUsers) Update(_ context.Context, id string, mutate func(*domain.User) (*domain.Event, error)) (*domain.User, error) {
	var key string
	var cur *domain.User
	for k, u := range f.byEmail {
		if u.ID == id {
			key, cur = k, u
		}
	}
	if cur == nil {
		return nil, domain.ErrUserNotFound
	}
	work := *cur
	ev, err := mutate(&work)
	if err != nil || ev == nil {
		return &work, err
	}
	for k, u := range f.byEmail {
		if u.ID != id && u.Email == work.Email {
			_ = k
			return nil, domain.ErrEmailTaken
		}
	}
	delete(f.byEmail, key)
	f.byEmail[work.Email.String()] = &work
	f.events = append(f.events, *ev)
	return &work, nil
}

type fakeHasher struct{}

func (fakeHasher) Hash(p string) (string, error) { return "hash(" + p + ")", nil }
func (fakeHasher) Compare(h, p string) error {
	if h == "hash("+p+")" {
		return nil
	}
	return errors.New("mismatch")
}

type fakeAccess struct{ err error }

func (f fakeAccess) Issue(id Identity) (string, error) {
	if f.err != nil {
		return "", f.err
	}
	return "acc:" + id.UserID + ":" + id.Role, nil
}

// fakeGen: raw "r<n>", hash "h(r<n>)".
type fakeGen struct{ n int }

func (g *fakeGen) Generate() (string, string, error) {
	g.n++
	raw := "r" + strconv.Itoa(g.n)
	return raw, g.Hash(raw), nil
}
func (*fakeGen) Hash(raw string) string { return "h(" + raw + ")" }

type tokRow struct {
	rec     domain.RefreshToken
	revoked bool
}

// fakeStore mirrors the Postgres contract: rotation, expiry, replay detection.
type fakeStore struct {
	rows map[string]*tokRow // by hash
	err  error
}

func newStore() *fakeStore { return &fakeStore{rows: map[string]*tokRow{}} }

func (f *fakeStore) Create(_ context.Context, t domain.RefreshToken) error {
	if f.err != nil {
		return f.err
	}
	f.rows[t.TokenHash] = &tokRow{rec: t}
	return nil
}

func (f *fakeStore) Rotate(_ context.Context, old string, now time.Time, next domain.RefreshToken) (string, error) {
	r, ok := f.rows[old]
	if !ok {
		return "", domain.ErrInvalidRefreshToken
	}
	if r.revoked {
		for _, o := range f.rows {
			if o.rec.UserID == r.rec.UserID {
				o.revoked = true
			}
		}
		return "", domain.ErrInvalidRefreshToken
	}
	if !r.rec.ExpiresAt.After(now) {
		return "", domain.ErrInvalidRefreshToken
	}
	r.revoked = true
	next.UserID = r.rec.UserID
	f.rows[next.TokenHash] = &tokRow{rec: next}
	return r.rec.UserID, nil
}

func (f *fakeStore) Revoke(_ context.Context, hash string, _ time.Time) error {
	if r, ok := f.rows[hash]; ok {
		r.revoked = true
	}
	return nil
}

func (f *fakeStore) active(userID string) int {
	n := 0
	for _, r := range f.rows {
		if r.rec.UserID == userID && !r.revoked {
			n++
		}
	}
	return n
}

type seqIDs struct{ n int }

func (s *seqIDs) NewID() string { s.n++; return "id" + strconv.Itoa(s.n) }

func user(active bool) *domain.User {
	return &domain.User{ID: "u1", Email: domain.MustEmail("a@example.com"), PasswordHash: "hash(secret-pw)",
		Role: domain.RoleEmployee, IsActive: active}
}

type env struct {
	users *fakeUsers
	store *fakeStore
	now   time.Time
	login *LoginUseCase
	ref   *RefreshUseCase
	out   *LogoutUseCase
}

func newEnv() *env {
	e := &env{users: &fakeUsers{byEmail: map[string]*domain.User{"a@example.com": user(true), "off@example.com": func() *domain.User { u := user(false); u.ID = "u2"; return u }()}},
		store: newStore(), now: t0}
	clock := func() time.Time { return e.now }
	gen, ids := &fakeGen{}, &seqIDs{}
	e.login = NewLoginUseCase(e.users, fakeHasher{}, fakeAccess{}, gen, e.store, ids, clock, 7*24*time.Hour)
	e.ref = NewRefreshUseCase(e.users, fakeAccess{}, gen, e.store, ids, clock, 7*24*time.Hour)
	e.out = NewLogoutUseCase(e.store, gen, clock)
	return e
}

func TestLogin(t *testing.T) {
	e := newEnv()
	tests := []struct {
		name, email, password string
		wantErr               error
	}{
		{"ok", "a@example.com", "secret-pw", nil},
		{"email is normalized", "  A@Example.COM ", "secret-pw", nil},
		{"wrong password", "a@example.com", "nope", domain.ErrInvalidCredentials},
		{"unknown email", "ghost@example.com", "secret-pw", domain.ErrInvalidCredentials},
		{"inactive account", "off@example.com", "secret-pw", domain.ErrInvalidCredentials},
		{"empty password", "a@example.com", "", domain.ErrInvalidCredentials},
		{"empty email", "", "secret-pw", domain.ErrInvalidCredentials},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			s, err := e.login.Execute(context.Background(), tc.email, tc.password)
			if !errors.Is(err, tc.wantErr) {
				t.Fatalf("err = %v, want %v", err, tc.wantErr)
			}
			if tc.wantErr == nil && (s == nil || s.AccessToken != "acc:u1:employee" || s.RefreshToken == "") {
				t.Fatalf("unexpected session: %+v", s)
			}
			if tc.wantErr != nil && s != nil {
				t.Fatal("no session on failure")
			}
		})
	}
}

func TestLoginStoresOnlyTheHash(t *testing.T) {
	e := newEnv()
	s, _ := e.login.Execute(context.Background(), "a@example.com", "secret-pw")
	if _, raw := e.store.rows[s.RefreshToken]; raw {
		t.Fatal("the raw refresh token must never be stored")
	}
	if r := e.store.rows["h("+s.RefreshToken+")"]; r == nil || !r.rec.ExpiresAt.Equal(t0.Add(7*24*time.Hour)) {
		t.Fatalf("hash row missing or wrong expiry: %+v", r)
	}
}

func TestLoginPropagatesInfrastructureErrors(t *testing.T) {
	boom := errors.New("db down")
	e := newEnv()
	e.users.err = boom
	if _, err := e.login.Execute(context.Background(), "a@example.com", "x"); !errors.Is(err, boom) || errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("want raw db error, got %v", err)
	}
	e = newEnv()
	e.store.err = boom
	if _, err := e.login.Execute(context.Background(), "a@example.com", "secret-pw"); !errors.Is(err, boom) {
		t.Fatalf("a failed token save must fail the login, got %v", err)
	}
}

func TestRefreshRotates(t *testing.T) {
	e := newEnv()
	s1, _ := e.login.Execute(context.Background(), "a@example.com", "secret-pw")
	s2, err := e.ref.Execute(context.Background(), s1.RefreshToken)
	if err != nil || s2.RefreshToken == s1.RefreshToken || s2.AccessToken != "acc:u1:employee" {
		t.Fatalf("%+v %v", s2, err)
	}
	if e.store.active("u1") != 1 {
		t.Fatalf("only the newest token may stay active, got %d", e.store.active("u1"))
	}
	if _, err := e.ref.Execute(context.Background(), s2.RefreshToken); err != nil {
		t.Fatalf("the new token must work: %v", err)
	}
}

func TestRefreshReplayRevokesEverything(t *testing.T) {
	e := newEnv()
	s1, _ := e.login.Execute(context.Background(), "a@example.com", "secret-pw")
	s2, _ := e.ref.Execute(context.Background(), s1.RefreshToken)
	// the old token is used again (stolen copy): rejected, and the whole session ends
	if _, err := e.ref.Execute(context.Background(), s1.RefreshToken); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("replay: %v", err)
	}
	if _, err := e.ref.Execute(context.Background(), s2.RefreshToken); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("after a replay even the newest token must be dead: %v", err)
	}
}

func TestRefreshRejects(t *testing.T) {
	e := newEnv()
	if _, err := e.ref.Execute(context.Background(), ""); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("empty: %v", err)
	}
	if _, err := e.ref.Execute(context.Background(), "unknown"); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("unknown: %v", err)
	}
	s, _ := e.login.Execute(context.Background(), "a@example.com", "secret-pw")
	e.now = t0.Add(7*24*time.Hour + time.Second)
	if _, err := e.ref.Execute(context.Background(), s.RefreshToken); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("expired: %v", err)
	}
}

func TestRefreshDeactivatedUser(t *testing.T) {
	e := newEnv()
	s, _ := e.login.Execute(context.Background(), "a@example.com", "secret-pw")
	e.users.byEmail["a@example.com"].IsActive = false
	if _, err := e.ref.Execute(context.Background(), s.RefreshToken); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("a deactivated user must not refresh: %v", err)
	}
	if e.store.active("u1") != 0 {
		t.Fatal("no usable token may remain")
	}
}

func TestLogoutRevokesAndIsIdempotent(t *testing.T) {
	e := newEnv()
	s, _ := e.login.Execute(context.Background(), "a@example.com", "secret-pw")
	for i := 0; i < 2; i++ {
		if err := e.out.Execute(context.Background(), s.RefreshToken); err != nil {
			t.Fatalf("logout #%d: %v", i, err)
		}
	}
	if err := e.out.Execute(context.Background(), ""); err != nil {
		t.Fatal(err)
	}
	if err := e.out.Execute(context.Background(), "never-issued"); err != nil {
		t.Fatal(err)
	}
	if _, err := e.ref.Execute(context.Background(), s.RefreshToken); !errors.Is(err, domain.ErrInvalidRefreshToken) {
		t.Fatalf("a logged-out token must not refresh: %v", err)
	}
}

func TestGetMe(t *testing.T) {
	e := newEnv()
	u, err := NewGetMeUseCase(e.users).Execute(context.Background(), Identity{UserID: "u1"})
	if err != nil || u.Email.String() != "a@example.com" {
		t.Fatalf("%+v %v", u, err)
	}
	if _, err := NewGetMeUseCase(e.users).Execute(context.Background(), Identity{UserID: "gone"}); !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatal(err)
	}
}

func TestChangeEmail(t *testing.T) {
	e := newEnv()
	other := user(true)
	other.ID, other.Email = "u3", domain.MustEmail("taken@example.com")
	e.users.byEmail["taken@example.com"] = other
	uc := NewChangeEmailUseCase(e.users, fakeHasher{}, newStore(), &fakeGen{}, &seqIDs{}, func() time.Time { return t0 })
	me := Identity{UserID: "u1"}
	ctx := context.Background()

	u, err := uc.Execute(ctx, me, "  New@Example.com ", "secret-pw", "")
	if err != nil || u.Email.String() != "new@example.com" {
		t.Fatalf("%+v %v", u, err)
	}
	if len(e.users.events) != 1 {
		t.Fatalf("want one event, got %d", len(e.users.events))
	}
	ev := e.users.events[0]
	if ev.Type != domain.EventUserEmailChange || ev.UserID != "u1" || ev.ChangedBy != "u1" || !ev.OccurredAt.Equal(t0) ||
		len(ev.Changes) != 1 || ev.Changes[0] != (domain.FieldChange{Field: "email", OldValue: "a@example.com", NewValue: "new@example.com"}) {
		t.Fatalf("unexpected event: %+v", ev)
	}

	// the new address is now the sign-in address, the old one no longer works
	if _, err := e.login.Execute(ctx, "NEW@example.com", "secret-pw"); err != nil {
		t.Fatalf("login with the new email: %v", err)
	}
	if _, err := e.login.Execute(ctx, "a@example.com", "secret-pw"); !errors.Is(err, domain.ErrInvalidCredentials) {
		t.Fatalf("login with the old email must fail: %v", err)
	}
}

func TestChangeEmailRejects(t *testing.T) {
	ctx, me := context.Background(), Identity{UserID: "u1"}
	other := user(true)
	other.ID, other.Email = "u3", domain.MustEmail("taken@example.com")

	cases := []struct {
		name, email, pw string
		wantErr         error
		validation      bool
	}{
		{"wrong password", "x@example.com", "nope", domain.ErrIncorrectPassword, false},
		{"empty password", "x@example.com", "", domain.ErrIncorrectPassword, false},
		{"already used by someone else", "Taken@Example.com", "secret-pw", domain.ErrEmailTaken, false},
		{"invalid email", "not-an-email", "secret-pw", nil, true},
		{"empty email", "", "secret-pw", nil, true},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			e := newEnv()
			e.users.byEmail["taken@example.com"] = other
			uc := NewChangeEmailUseCase(e.users, fakeHasher{}, newStore(), &fakeGen{}, &seqIDs{}, func() time.Time { return t0 })
			_, err := uc.Execute(ctx, me, tc.email, tc.pw, "")
			var v *domain.ValidationError
			if tc.validation && !errors.As(err, &v) || !tc.validation && !errors.Is(err, tc.wantErr) {
				t.Fatalf("got %v", err)
			}
			if len(e.users.events) != 0 || e.users.byEmail["a@example.com"].Email.String() != "a@example.com" {
				t.Fatal("a rejected change must not alter anything or emit an event")
			}
		})
	}
}

func TestChangeEmailToTheSameAddressIsANoOp(t *testing.T) {
	e := newEnv()
	uc := NewChangeEmailUseCase(e.users, fakeHasher{}, newStore(), &fakeGen{}, &seqIDs{}, func() time.Time { return t0 })
	if _, err := uc.Execute(context.Background(), Identity{UserID: "u1"}, "A@Example.com", "secret-pw", ""); err != nil || len(e.users.events) != 0 {
		t.Fatalf("err=%v events=%d", err, len(e.users.events))
	}
}

func (f *fakeStore) DeleteOthers(_ context.Context, userID, keepHash string) error {
	for h, r := range f.rows {
		if r.rec.UserID == userID && h != keepHash && !r.revoked {
			delete(f.rows, h)
		}
	}
	return f.err
}

func TestChangeEmailEndsOtherSessions(t *testing.T) {
	e := newEnv()
	ctx, store, gen := context.Background(), newStore(), &fakeGen{}
	for raw, user := range map[string]string{"mine": "u1", "other-device": "u1", "someone-else": "u2"} {
		_ = store.Create(ctx, domain.RefreshToken{UserID: user, TokenHash: gen.Hash(raw)})
	}
	uc := NewChangeEmailUseCase(e.users, fakeHasher{}, store, gen, &seqIDs{}, func() time.Time { return t0 })

	if _, err := uc.Execute(ctx, Identity{UserID: "u1"}, "new@example.com", "wrong", "mine"); err == nil || len(store.rows) != 3 {
		t.Fatalf("a rejected change must keep every session: %v %d", err, len(store.rows))
	}
	if _, err := uc.Execute(ctx, Identity{UserID: "u1"}, "new@example.com", "secret-pw", "mine"); err != nil {
		t.Fatal(err)
	}
	if store.rows[gen.Hash("mine")] == nil || store.rows[gen.Hash("someone-else")] == nil || store.rows[gen.Hash("other-device")] != nil {
		t.Fatalf("wrong sessions ended: %v", store.rows)
	}
}
