package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/employee-portal/user-service/internal/domain"
	"github.com/employee-portal/user-service/internal/usecase"
)

type stubAuth struct {
	sess    *usecase.Session
	err     error
	logout  string
	me      *domain.User
	meErr   error
	gotArgs []string
}

func (s *stubAuth) Execute(_ context.Context, a, b string) (*usecase.Session, error) {
	s.gotArgs = []string{a, b}
	return s.sess, s.err
}

type refresher struct{ *stubAuth }

func (r refresher) Execute(_ context.Context, raw string) (*usecase.Session, error) {
	r.gotArgs = []string{raw}
	return r.sess, r.err
}

type logouter struct{ *stubAuth }

func (l logouter) Execute(_ context.Context, raw string) error { l.logout = raw; return l.err }

type emailChanger struct{ *stubAuth }

func (e emailChanger) Execute(_ context.Context, _ usecase.Identity, email, pw, _ string) (*domain.User, error) {
	e.gotArgs = []string{email, pw}
	return e.me, e.err
}

type meGetter struct{ *stubAuth }

func (m meGetter) Execute(context.Context, usecase.Identity) (*domain.User, error) {
	return m.me, m.meErr
}

func authCall(s *stubAuth, method, path, body, authz string) *httptest.ResponseRecorder {
	ah := NewAuthHandler(s, refresher{s}, logouter{s}, meGetter{s}, emailChanger{s}, 900)
	r := NewRouter(NewProfileHandler(nil, nil, nil, nil, nil), ah, stubVerifier{}, nil, nil, 0)
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if authz != "" {
		req.Header.Set("Authorization", authz)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

var okSession = &usecase.Session{AccessToken: "acc", RefreshToken: "ref"}

func TestLoginOK(t *testing.T) {
	s := &stubAuth{sess: okSession}
	rec := authCall(s, "POST", "/api/v1/auth/login", `{"email":"a@b.com","password":"pw"}`, "")
	var body struct {
		Code    string          `json:"code"`
		Message string          `json:"message"`
		Data    sessionResponse `json:"data"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &body)
	got := body.Data
	if body.Code != "S200" || body.Message == "" || rec.Code != 200 || got.AccessToken != "acc" || got.RefreshToken != "ref" || got.TokenType != "Bearer" || got.ExpiresIn != 900 {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("tokens must not be cached")
	}
}

func TestLoginErrors(t *testing.T) {
	cases := []struct {
		body string
		err  error
		code int
	}{
		{`{"email":"a@b.com"}`, nil, 400},
		{`not json`, nil, 400},
		{`{"email":"a@b.com","password":"x"}`, domain.ErrInvalidCredentials, 401},
		{`{"email":"a@b.com","password":"x"}`, errors.New("db secret"), 500},
	}
	for _, c := range cases {
		rec := authCall(&stubAuth{err: c.err}, "POST", "/api/v1/auth/login", c.body, "")
		if rec.Code != c.code || strings.Contains(rec.Body.String(), "secret") {
			t.Errorf("%s: want %d got %d %s", c.body, c.code, rec.Code, rec.Body)
		}
	}
}

func TestRefresh(t *testing.T) {
	if rec := authCall(&stubAuth{sess: okSession}, "POST", "/api/v1/auth/refresh", `{"refreshToken":"r"}`, ""); rec.Code != 200 || !strings.Contains(rec.Body.String(), `"refreshToken":"ref"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := authCall(&stubAuth{}, "POST", "/api/v1/auth/refresh", `{}`, ""); rec.Code != 400 {
		t.Fatalf("missing token: %d", rec.Code)
	}
	if rec := authCall(&stubAuth{err: domain.ErrInvalidRefreshToken}, "POST", "/api/v1/auth/refresh", `{"refreshToken":"r"}`, ""); rec.Code != 401 {
		t.Fatalf("invalid token: %d", rec.Code)
	}
}

func TestLogoutAlways204(t *testing.T) {
	for _, body := range []string{`{"refreshToken":"r"}`, `{}`, `garbage`} {
		if rec := authCall(&stubAuth{}, "POST", "/api/v1/auth/logout", body, ""); rec.Code != 204 {
			t.Errorf("%q: %d", body, rec.Code)
		}
	}
	if rec := authCall(&stubAuth{err: errors.New("db")}, "POST", "/api/v1/auth/logout", `{"refreshToken":"r"}`, ""); rec.Code != 500 {
		t.Fatalf("a failed revoke must not pretend success: %d", rec.Code)
	}
}

func TestMe(t *testing.T) {
	s := &stubAuth{me: &domain.User{ID: "u1", Role: "employee", Email: domain.MustEmail("a@b.com")}}
	rec := authCall(s, "GET", "/api/v1/auth/me", "", "Bearer good")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"email":"a@b.com"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if rec := authCall(s, "GET", "/api/v1/auth/me", "", ""); rec.Code != 401 {
		t.Fatalf("no token: %d", rec.Code)
	}
	if rec := authCall(&stubAuth{meErr: domain.ErrUserNotFound}, "GET", "/api/v1/auth/me", "", "Bearer good"); rec.Code != 401 {
		t.Fatalf("deleted user: %d", rec.Code)
	}
}

func TestChangeEmailEndpoint(t *testing.T) {
	me := &domain.User{ID: "u1", Role: "employee", Email: domain.MustEmail("new@b.com")}
	body := `{"email":"new@b.com","currentPassword":"pw"}`
	rec := authCall(&stubAuth{me: me}, "PATCH", "/api/v1/auth/me/email", body, "Bearer good")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"email":"new@b.com"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	cases := []struct {
		name, body, authz string
		err               error
		code              int
	}{
		{"no token", body, "", nil, 401},
		{"missing password", `{"email":"x@b.com"}`, "Bearer good", nil, 400},
		{"missing email", `{"currentPassword":"pw"}`, "Bearer good", nil, 400},
		{"invalid email", body, "Bearer good", &domain.ValidationError{Field: "email", Message: "must be a valid email address"}, 400},
		// 403, not 401: a 401 would make the client think the session expired
		{"wrong password", body, "Bearer good", domain.ErrIncorrectPassword, 403},
		{"taken", body, "Bearer good", domain.ErrEmailTaken, 409},
		{"deleted user", body, "Bearer good", domain.ErrUserNotFound, 401},
		{"db error", body, "Bearer good", errors.New("secret detail"), 500},
	}
	for _, c := range cases {
		rec := authCall(&stubAuth{err: c.err}, "PATCH", "/api/v1/auth/me/email", c.body, c.authz)
		if rec.Code != c.code || strings.Contains(rec.Body.String(), "secret") {
			t.Errorf("%s: want %d got %d %s", c.name, c.code, rec.Code, rec.Body)
		}
	}
}

func TestErrorsUseTheSameEnvelope(t *testing.T) {
	rec := authCall(&stubAuth{err: domain.ErrInvalidCredentials}, "POST", "/api/v1/auth/login", `{"email":"a@b.com","password":"pw"}`, "")
	var body struct {
		Code    string `json:"code"`
		Message string `json:"message"`
		Data    any    `json:"data"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &body); err != nil || rec.Code != 401 || body.Code != "E401" || body.Message == "" || body.Data != nil {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
}
