package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/employee-portal/auth-service/internal/domain"
	"github.com/employee-portal/auth-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

func init() { gin.SetMode(gin.TestMode) }

type stubLogin struct {
	out *usecase.LoginOutput
	err error
}

func (s stubLogin) Execute(context.Context, string, string) (*usecase.LoginOutput, error) {
	return s.out, s.err
}

// stubVerifier accepts only the token "good".
type stubVerifier struct{ role string }

func (s stubVerifier) Execute(raw string) (*usecase.Identity, error) {
	if raw != "good" {
		return nil, domain.ErrInvalidToken
	}
	return &usecase.Identity{UserID: "u1", EmployeeID: "e1", Role: s.role}, nil
}

func router(l Loginer, role string) *gin.Engine {
	return NewRouter(NewAuthHandler(l, 3600), stubVerifier{role: role}, []string{"http://localhost:5173"})
}

func call(h http.Handler, method, path, body, authz string) *httptest.ResponseRecorder {
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if authz != "" {
		req.Header.Set("Authorization", authz)
	}
	rec := httptest.NewRecorder()
	h.ServeHTTP(rec, req)
	return rec
}

func TestLoginSuccess(t *testing.T) {
	r := router(stubLogin{out: &usecase.LoginOutput{AccessToken: "abc"}}, "employee")
	rec := call(r, "POST", "/api/v1/auth/login", `{"email":"a@example.com","password":"pw"}`, "")
	if rec.Code != 200 {
		t.Fatalf("status %d: %s", rec.Code, rec.Body)
	}
	var got loginResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if got.AccessToken != "abc" || got.TokenType != "Bearer" || got.ExpiresIn != 3600 {
		t.Fatalf("unexpected body: %+v", got)
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("login response must not be cacheable")
	}
}

func TestLoginErrors(t *testing.T) {
	tests := []struct {
		name   string
		login  stubLogin
		body   string
		status int
	}{
		{"bad json", stubLogin{}, `{`, 400},
		{"missing password", stubLogin{}, `{"email":"a@example.com"}`, 400},
		{"missing email", stubLogin{}, `{"password":"pw"}`, 400},
		{"invalid credentials", stubLogin{err: domain.ErrInvalidCredentials}, `{"email":"a@example.com","password":"x"}`, 401},
		{"internal error hides details", stubLogin{err: errors.New("db password leaked")}, `{"email":"a@example.com","password":"x"}`, 500},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			rec := call(router(tc.login, "employee"), "POST", "/api/v1/auth/login", tc.body, "")
			if rec.Code != tc.status {
				t.Fatalf("status = %d, want %d", rec.Code, tc.status)
			}
			if strings.Contains(rec.Body.String(), "leaked") {
				t.Fatal("internal error details must not reach the client")
			}
		})
	}
}

func TestMe(t *testing.T) {
	r := router(stubLogin{}, "employee")
	rec := call(r, "GET", "/api/v1/auth/me", "", "Bearer good")
	if rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
	var got meResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if got.UserID != "u1" || got.EmployeeID != "e1" || got.Role != "employee" {
		t.Fatalf("unexpected body: %+v", got)
	}
}

func TestAuthenticate(t *testing.T) {
	r := router(stubLogin{}, "employee")
	tests := []struct {
		name, header string
		status       int
	}{
		{"scheme is case-insensitive", "bearer good", 200},
		{"missing header", "", 401},
		{"wrong scheme", "Basic good", 401},
		{"empty token", "Bearer ", 401},
		{"bad token", "Bearer nope", 401},
	}
	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			if got := call(r, "GET", "/api/v1/auth/me", "", tc.header).Code; got != tc.status {
				t.Fatalf("status = %d, want %d", got, tc.status)
			}
		})
	}
}

func TestRequireRole(t *testing.T) {
	build := func(role string) *gin.Engine {
		e := gin.New()
		e.GET("/admin", Authenticate(stubVerifier{role: role}), RequireRole(domain.RoleAdmin),
			func(c *gin.Context) { c.Status(200) })
		return e
	}
	if got := call(build("employee"), "GET", "/admin", "", "Bearer good").Code; got != 403 {
		t.Fatalf("employee on admin route = %d, want 403", got)
	}
	if got := call(build("admin"), "GET", "/admin", "", "Bearer good").Code; got != 200 {
		t.Fatalf("admin on admin route = %d, want 200", got)
	}
	if got := call(build("admin"), "GET", "/admin", "", "").Code; got != 401 {
		t.Fatalf("anonymous = %d, want 401", got)
	}
	e := gin.New()
	e.GET("/x", RequireRole("admin"), func(c *gin.Context) { c.Status(200) })
	if got := call(e, "GET", "/x", "", "").Code; got != 401 {
		t.Fatalf("RequireRole without Authenticate = %d, want 401", got)
	}
}

func TestCORS(t *testing.T) {
	r := router(stubLogin{}, "employee")
	for origin, wantAllowed := range map[string]bool{"http://localhost:5173": true, "http://evil.example": false} {
		req := httptest.NewRequest(http.MethodOptions, "/api/v1/auth/login", nil)
		req.Header.Set("Origin", origin)
		rec := httptest.NewRecorder()
		r.ServeHTTP(rec, req)
		got := rec.Header().Get("Access-Control-Allow-Origin") == origin
		if got != wantAllowed {
			t.Fatalf("origin %s allowed=%v, want %v", origin, got, wantAllowed)
		}
	}
}

func TestHealth(t *testing.T) {
	if rec := call(router(stubLogin{}, "employee"), "GET", "/healthz", "", ""); rec.Code != 200 {
		t.Fatalf("status %d", rec.Code)
	}
}
