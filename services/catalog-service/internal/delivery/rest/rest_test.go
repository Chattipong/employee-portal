package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strconv"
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
	gotPage   [2]int
	gotSearch string
}

type ls struct{ *stub }
type sp struct{ *stub }
type cs struct{ *stub }
type us struct{ *stub }
type ld struct{ *stub }
type lp struct{ *stub }

func (s ls) Execute(_ context.Context, inc bool) ([]domain.Skill, error) {
	s.stub.gotInc = inc
	return []domain.Skill{{ID: sid, Name: "Go", IsActive: true}}, s.err
}
func (s sp) Execute(_ context.Context, page, size int, search string) (*domain.SkillPage, error) {
	s.stub.gotPage = [2]int{page, size}
	s.stub.gotSearch = search
	return &domain.SkillPage{Items: []domain.Skill{{ID: sid, Name: "Go", IsActive: true}}, Total: 41, Page: page, PageSize: size}, s.err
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
		return &usecase.Identity{UserID: "u", Role: role}, nil
	}
	return nil, domain.ErrInvalidToken
}

func do(s *stub, method, path, body, token string) *httptest.ResponseRecorder {
	r := NewRouter(NewCatalogHandler(ls{s}, sp{s}, cs{s}, us{s}, ld{s}, lp{s}, nil), verifier{}, nil)
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

// envelopeOf decodes the common answer shape; data stays raw so each test can look at it.
func envelopeOf(t *testing.T, rec *httptest.ResponseRecorder) (code, message string, data json.RawMessage, page *pagination) {
	t.Helper()
	var e struct {
		Code       string          `json:"code"`
		Message    string          `json:"message"`
		Data       json.RawMessage `json:"data"`
		Pagination *pagination     `json:"pagination"`
	}
	if err := json.Unmarshal(rec.Body.Bytes(), &e); err != nil {
		t.Fatalf("not an envelope: %s", rec.Body)
	}
	return e.Code, e.Message, e.Data, e.Pagination
}

func TestReadsArePublicAndWrapArrays(t *testing.T) {
	for _, path := range []string{"/api/v1/skills", "/api/v1/departments", "/api/v1/positions"} {
		rec := do(&stub{}, "GET", path, "", "")
		code, msg, data, page := envelopeOf(t, rec)
		if rec.Code != 200 || code != "S200" || msg == "" || !strings.HasPrefix(string(data), "[") || page != nil {
			t.Errorf("%s: %d %s", path, rec.Code, rec.Body)
		}
	}
	_, _, data, _ := envelopeOf(t, do(&stub{}, "GET", "/api/v1/positions", "", ""))
	if strings.TrimSpace(string(data)) != "[]" {
		t.Errorf("empty list must be [] not null: %s", data)
	}
	var got []skillResponse
	_, _, raw, _ := envelopeOf(t, do(&stub{}, "GET", "/api/v1/skills", "", ""))
	_ = json.Unmarshal(raw, &got)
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
		{"PATCH", "/api/v1/skills/" + sid, `{"isActive":false}`},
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
	for _, body := range []string{`{`, `{"name":"X","isActive":false}`, `{"name":"X"}{"name":"Y"}`} {
		if rec := do(&stub{}, "POST", "/api/v1/skills", body, "admin"); rec.Code != 400 {
			t.Errorf("%s: %d", body, rec.Code)
		}
	}
}

func TestUpdateSkill(t *testing.T) {
	s := &stub{}
	if rec := do(s, "PATCH", "/api/v1/skills/"+sid, `{"isActive":false}`, "admin"); rec.Code != 200 || s.gotUpdate.IsActive == nil || *s.gotUpdate.IsActive {
		t.Fatalf("%d %+v", rec.Code, s.gotUpdate)
	}
	if rec := do(&stub{}, "PATCH", "/api/v1/skills/not-a-uuid", `{"isActive":false}`, "admin"); rec.Code != 400 {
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
		rec := do(&stub{err: err}, "PATCH", "/api/v1/skills/"+sid, `{"isActive":true}`, "admin")
		if rec.Code != status || strings.Contains(rec.Body.String(), "secret") {
			t.Errorf("want %d got %d %s", status, rec.Code, rec.Body)
		}
	}
}

func TestAdminSkillPage(t *testing.T) {
	if rec := do(&stub{}, "GET", "/api/v1/admin/skills", "", ""); rec.Code != 401 {
		t.Errorf("no token: %d", rec.Code)
	}
	if rec := do(&stub{}, "GET", "/api/v1/admin/skills", "", "emp"); rec.Code != 403 {
		t.Errorf("employee: %d", rec.Code)
	}

	s := &stub{}
	rec := do(s, "GET", "/api/v1/admin/skills?page=2&pageSize=5", "", "admin")
	code, _, data, page := envelopeOf(t, rec)
	var items []map[string]any
	if rec.Code != 200 || code != "S200" || json.Unmarshal(data, &items) != nil || len(items) != 1 ||
		page == nil || *page != (pagination{Page: 2, PageSize: 5, TotalPage: 9, TotalCount: 41}) {
		t.Fatalf("%d %s", rec.Code, rec.Body)
	}
	if s.gotPage != [2]int{2, 5} {
		t.Errorf("use case got %v", s.gotPage)
	}

	s = &stub{}
	do(s, "GET", "/api/v1/admin/skills?search=go+lang", "", "admin")
	if s.gotSearch != "go lang" {
		t.Errorf("search not passed on: %q", s.gotSearch)
	}

	s = &stub{}
	if do(s, "GET", "/api/v1/admin/skills", "", "admin"); s.gotPage != [2]int{1, domain.DefaultPageSize} {
		t.Errorf("defaults: %v", s.gotPage)
	}
	if rec := do(&stub{}, "GET", "/api/v1/admin/skills?page=abc", "", "admin"); rec.Code != 400 {
		t.Errorf("malformed page: %d", rec.Code)
	}
	if rec := do(&stub{err: &domain.ValidationError{Field: "pageSize", Message: "too big"}}, "GET", "/api/v1/admin/skills?pageSize=999", "", "admin"); rec.Code != 400 {
		t.Errorf("invalid size: %d", rec.Code)
	}
}

func TestOrgWritesNeedAdmin(t *testing.T) {
	for _, c := range [][2]string{
		{"GET", "/api/v1/admin/departments"}, {"POST", "/api/v1/departments"}, {"PATCH", "/api/v1/departments/" + sid},
		{"GET", "/api/v1/admin/positions"}, {"POST", "/api/v1/positions"}, {"PATCH", "/api/v1/positions/" + sid},
	} {
		if rec := do(&stub{}, c[0], c[1], `{}`, ""); rec.Code != 401 {
			t.Errorf("%v without token: %d", c, rec.Code)
		}
		if rec := do(&stub{}, c[0], c[1], `{}`, "emp"); rec.Code != 403 {
			t.Errorf("%v as employee: %d", c, rec.Code)
		}
	}
}

func TestErrorsUseTheSameEnvelope(t *testing.T) {
	for status, err := range map[int]error{400: &domain.ValidationError{Field: "name", Message: "is required"}, 404: domain.ErrNotFound, 409: domain.ErrConflict} {
		rec := do(&stub{err: err}, "PATCH", "/api/v1/skills/"+sid, `{"isActive":true}`, "admin")
		code, msg, data, _ := envelopeOf(t, rec)
		if rec.Code != status || code != "E"+strconv.Itoa(status) || msg == "" || string(data) != "null" {
			t.Errorf("%d: %s", status, rec.Body)
		}
	}
	// middleware errors too
	rec := do(&stub{}, "GET", "/api/v1/admin/skills", "", "")
	if code, _, _, _ := envelopeOf(t, rec); rec.Code != 401 || code != "E401" {
		t.Errorf("no token: %d %s", rec.Code, rec.Body)
	}
}
