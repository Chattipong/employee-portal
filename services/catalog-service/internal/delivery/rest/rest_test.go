package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/employee-portal/catalog-service/internal/domain"
	"github.com/employee-portal/catalog-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

func init() { gin.SetMode(gin.TestMode) }

const sid = "a0000000-0000-0000-0000-000000000001"

type stub struct {
	err       error
	gotInc    bool
	gotDept   string
	gotUpdate domain.SkillUpdate
	creates   int
}

type ls struct{ *stub }
type cs struct{ *stub }
type us struct{ *stub }
type ld struct{ *stub }
type lp struct{ *stub }

func (s ls) Execute(_ context.Context, inc bool) ([]domain.Skill, error) {
	s.stub.gotInc = inc
	return []domain.Skill{{ID: sid, Name: "Go", IsActive: true}}, s.err
}
func (s cs) Execute(_ context.Context, name, desc string) (*domain.Skill, error) {
	s.stub.creates++
	return &domain.Skill{ID: sid, Name: name, Description: desc, IsActive: true}, s.err
}
func (s us) Execute(_ context.Context, id string, in domain.SkillUpdate) (*domain.Skill, error) {
	s.stub.gotUpdate = in
	return &domain.Skill{ID: id, Name: "Go", IsActive: true}, s.err
}
func (s ld) Execute(_ context.Context, inc bool) ([]domain.Department, error) {
	return []domain.Department{{ID: "d", Name: "Eng", IsActive: true}}, s.err
}
func (s lp) Execute(_ context.Context, dept string, inc bool) ([]domain.Position, error) {
	s.stub.gotDept = dept
	return nil, s.err
}

type verifier struct{}

// "admin" and "emp" are valid tokens with the matching role.
func (verifier) Execute(raw string) (*usecase.Identity, error) {
	if raw == "admin" || raw == "emp" {
		role := map[string]string{"admin": "admin", "emp": "employee"}[raw]
		return &usecase.Identity{UserID: "u", EmployeeID: "e", Role: role}, nil
	}
	return nil, domain.ErrInvalidToken
}

func do(s *stub, method, path, body, token string) *httptest.ResponseRecorder {
	r := NewRouter(NewCatalogHandler(ls{s}, cs{s}, us{s}, ld{s}, lp{s}), verifier{}, nil)
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestReadsArePublicAndReturnArrays(t *testing.T) {
	for _, path := range []string{"/api/v1/skills", "/api/v1/departments", "/api/v1/positions"} {
		rec := do(&stub{}, "GET", path, "", "")
		if rec.Code != 200 || !strings.HasPrefix(rec.Body.String(), "[") {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body)
		}
	}
	if body := do(&stub{}, "GET", "/api/v1/positions", "", "").Body.String(); strings.TrimSpace(body) != "[]" {
		t.Errorf("empty list must be [] not null: %s", body)
	}
	var got []skillResponse
	_ = json.Unmarshal(do(&stub{}, "GET", "/api/v1/skills", "", "").Body.Bytes(), &got)
	if got[0].Description != nil || got[0].Name != "Go" {
		t.Fatalf("description must be null when empty: %+v", got)
	}
}

func TestQueryParams(t *testing.T) {
	s := &stub{}
	do(s, "GET", "/api/v1/skills?include_inactive=true", "", "")
	if !s.gotInc {
		t.Fatal("include_inactive=true not passed")
	}
	if rec := do(&stub{}, "GET", "/api/v1/skills?include_inactive=maybe", "", ""); rec.Code != 400 {
		t.Fatalf("bad bool: %d", rec.Code)
	}
	do(s, "GET", "/api/v1/positions?department_id="+strings.ToUpper(sid), "", "")
	if s.gotDept != sid {
		t.Fatalf("department id must be lower-cased, got %q", s.gotDept)
	}
	if rec := do(&stub{}, "GET", "/api/v1/positions?department_id=x'--", "", ""); rec.Code != 400 {
		t.Fatalf("bad department id: %d", rec.Code)
	}
}

func TestWritesRequireAdmin(t *testing.T) {
	for _, tc := range []struct{ method, path, body string }{
		{"POST", "/api/v1/skills", `{"name":"X"}`},
		{"PATCH", "/api/v1/skills/" + sid, `{"is_active":false}`},
	} {
		for token, want := range map[string]int{"": 401, "bad": 401, "emp": 403, "admin": 200} {
			s := &stub{}
			rec := do(s, tc.method, tc.path, tc.body, token)
			if tc.method == "POST" && want == 200 {
				want = 201
			}
			if rec.Code != want {
				t.Errorf("%s token=%q: got %d want %d", tc.method, token, rec.Code, want)
			}
			if want != 200 && want != 201 && s.creates != 0 {
				t.Errorf("handler must not run for token=%q", token)
			}
		}
	}
}

func TestCreateSkill(t *testing.T) {
	rec := do(&stub{}, "POST", "/api/v1/skills", `{"name":"Rust","description":"fast"}`, "admin")
	if rec.Code != 201 || !strings.Contains(rec.Body.String(), `"name":"Rust"`) || !strings.Contains(rec.Body.String(), `"description":"fast"`) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	for _, body := range []string{`{`, `{"name":"X","is_active":false}`, `{"name":"X"}{"name":"Y"}`} {
		if rec := do(&stub{}, "POST", "/api/v1/skills", body, "admin"); rec.Code != 400 {
			t.Errorf("%s: %d", body, rec.Code)
		}
	}
}

func TestUpdateSkill(t *testing.T) {
	s := &stub{}
	if rec := do(s, "PATCH", "/api/v1/skills/"+sid, `{"is_active":false}`, "admin"); rec.Code != 200 || s.gotUpdate.IsActive == nil || *s.gotUpdate.IsActive {
		t.Fatalf("%d %+v", rec.Code, s.gotUpdate)
	}
	if rec := do(&stub{}, "PATCH", "/api/v1/skills/not-a-uuid", `{"is_active":false}`, "admin"); rec.Code != 400 {
		t.Fatalf("bad id: %d", rec.Code)
	}
	if rec := do(&stub{}, "PATCH", "/api/v1/skills/"+sid, `{"id":"other"}`, "admin"); rec.Code != 400 {
		t.Fatalf("unknown field: %d", rec.Code)
	}
}

func TestErrorMapping(t *testing.T) {
	for status, err := range map[int]error{
		400: &domain.ValidationError{Field: "name", Message: "is required"},
		404: domain.ErrNotFound,
		409: domain.ErrConflict,
		500: errors.New("secret detail"),
	} {
		rec := do(&stub{err: err}, "PATCH", "/api/v1/skills/"+sid, `{"is_active":true}`, "admin")
		if rec.Code != status || strings.Contains(rec.Body.String(), "secret") {
			t.Errorf("want %d got %d %s", status, rec.Code, rec.Body)
		}
	}
}
