package rest

import (
	"bytes"
	"context"
	"errors"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/employee-portal/user-service/internal/domain"
	"github.com/employee-portal/user-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

func init() { gin.SetMode(gin.TestMode) }

type stubProfiles struct {
	err    error
	calls  int
	caller usecase.Identity
}

type getter struct{ *stubProfiles }
type updater struct{ *stubProfiles }

func (s getter) Execute(_ context.Context, c usecase.Identity) (*domain.Employee, error) {
	s.caller = c
	return &domain.Employee{ID: c.EmployeeID, FirstName: "Som"}, s.err
}

func (s updater) Execute(_ context.Context, c usecase.Identity, _ domain.ContactUpdate) (*domain.Employee, error) {
	s.calls++
	s.caller = c
	return &domain.Employee{ID: c.EmployeeID}, s.err
}

type skills struct{ *stubProfiles }
type photos struct{ *stubProfiles }

func (s skills) Execute(_ context.Context, c usecase.Identity, ids []string) (*domain.Employee, error) {
	s.calls++
	return &domain.Employee{ID: c.EmployeeID, SkillIDs: ids}, s.err
}

func (s photos) Execute(_ context.Context, c usecase.Identity, data []byte) (*domain.Employee, error) {
	s.calls++
	return &domain.Employee{ID: c.EmployeeID, PhotoURL: "profile-photos/e1/p.png"}, s.err
}

type stubVerifier struct{}

func (stubVerifier) Execute(raw string) (*usecase.Identity, error) {
	if raw != "good" {
		return nil, domain.ErrInvalidToken
	}
	return &usecase.Identity{UserID: "u1", EmployeeID: "e1", Role: "employee"}, nil
}

func call(s *stubProfiles, method, body, authz string) *httptest.ResponseRecorder {
	return callPath(s, method, "/api/v1/profile/me", body, "", authz)
}

func callPath(s *stubProfiles, method, path, body, contentType, authz string) *httptest.ResponseRecorder {
	r := NewRouter(NewProfileHandler(getter{s}, updater{s}, skills{s}, photos{s}, func(k string) string { return "http://x/files/" + k }, accountMe{}), NewAuthHandler(nil, nil, nil, nil, nil, 0), stubVerifier{}, nil, "")
	req := httptest.NewRequest(method, path, strings.NewReader(body))
	if contentType != "" {
		req.Header.Set("Content-Type", contentType)
	}
	if authz != "" {
		req.Header.Set("Authorization", authz)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

func TestAuthRequired(t *testing.T) {
	for _, method := range []string{http.MethodGet, http.MethodPatch} {
		for _, h := range []string{"", "Bearer bad"} {
			s := &stubProfiles{}
			if rec := call(s, method, `{"address":"x"}`, h); rec.Code != 401 || s.calls != 0 {
				t.Errorf("%s %q: status=%d calls=%d", method, h, rec.Code, s.calls)
			}
		}
	}
}

func TestGet(t *testing.T) {
	s := &stubProfiles{}
	rec := call(s, http.MethodGet, "", "Bearer good")
	if rec.Code != 200 || s.caller.EmployeeID != "e1" || !strings.Contains(rec.Body.String(), `"skill_ids":[]`) {
		t.Fatalf("status=%d body=%s", rec.Code, rec.Body)
	}
}

func TestPatchRejectsReadOnlyAndUnknownFields(t *testing.T) {
	bodies := []string{
		`{"first_name":"X"}`, `{"last_name":"X"}`, `{"First_Name":"X"}`,
		`{"address":"ok","first_name":"X"}`, `{"id":"e2","address":"x"}`, `{"employee_code":"X"}`,
		`{`, `{"address":"a"}{"address":"b"}`, `{"address":5}`,
	}
	for _, body := range bodies {
		s := &stubProfiles{}
		if rec := call(s, http.MethodPatch, body, "Bearer good"); rec.Code != 400 || s.calls != 0 {
			t.Errorf("%s: status=%d calls=%d", body, rec.Code, s.calls)
		}
	}
}

func TestPatchErrorMapping(t *testing.T) {
	cases := map[int]error{
		200: nil,
		400: &domain.ValidationError{Field: "email", Message: "bad"},
		404: domain.ErrEmployeeNotFound,
		500: errors.New("secret detail"),
	}
	for status, err := range cases {
		rec := call(&stubProfiles{err: err}, http.MethodPatch, `{"address":"x"}`, "Bearer good")
		if rec.Code != status || strings.Contains(rec.Body.String(), "secret") {
			t.Errorf("want %d, got %d %s", status, rec.Code, rec.Body)
		}
	}
}

func TestPutSkills(t *testing.T) {
	const id = "a0000000-0000-0000-0000-000000000001"
	s := &stubProfiles{}
	rec := callPath(s, http.MethodPut, "/api/v1/profile/me/skills", `{"skill_ids":["`+id+`"]}`, "", "Bearer good")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), id) {
		t.Fatalf("status=%d %s", rec.Code, rec.Body)
	}
	if rec := callPath(s, http.MethodPut, "/api/v1/profile/me/skills", `{"skill_ids":[]}`, "", "Bearer good"); rec.Code != 200 {
		t.Fatalf("clearing skills: %d", rec.Code)
	}
	for _, body := range []string{`{}`, `{"skill_ids":null}`, `{"skill_ids":"x"}`, `{"skill_ids":[],"first_name":"X"}`, `{`} {
		if rec := callPath(&stubProfiles{}, http.MethodPut, "/api/v1/profile/me/skills", body, "", "Bearer good"); rec.Code != 400 {
			t.Errorf("%s: status=%d", body, rec.Code)
		}
	}
	errs := map[int]error{400: &domain.ValidationError{Field: "skill_ids", Message: "bad"}, 503: domain.ErrCatalogUnavailable}
	for status, err := range errs {
		rec := callPath(&stubProfiles{err: err}, http.MethodPut, "/api/v1/profile/me/skills", `{"skill_ids":[]}`, "", "Bearer good")
		if rec.Code != status {
			t.Errorf("want %d, got %d", status, rec.Code)
		}
	}
	if rec := callPath(&stubProfiles{}, http.MethodPut, "/api/v1/profile/me/skills", `{"skill_ids":[]}`, "", ""); rec.Code != 401 {
		t.Errorf("anonymous: %d", rec.Code)
	}
}

func multipartBody(field string, data []byte) (string, string) {
	var buf bytes.Buffer
	w := multipart.NewWriter(&buf)
	part, _ := w.CreateFormFile(field, "me.png")
	_, _ = part.Write(data)
	_ = w.Close()
	return buf.String(), w.FormDataContentType()
}

func TestPutPhoto(t *testing.T) {
	body, ct := multipartBody("photo", []byte("\x89PNG\r\n\x1a\nrest"))
	rec := callPath(&stubProfiles{}, http.MethodPut, "/api/v1/profile/me/photo", body, ct, "Bearer good")
	if rec.Code != 200 || !strings.Contains(rec.Body.String(), `"photo_url":"http://x/files/profile-photos/e1/p.png"`) {
		t.Fatalf("status=%d %s", rec.Code, rec.Body)
	}
	wrong, ct2 := multipartBody("avatar", []byte("x"))
	if rec := callPath(&stubProfiles{}, http.MethodPut, "/api/v1/profile/me/photo", wrong, ct2, "Bearer good"); rec.Code != 400 {
		t.Errorf("wrong field: %d", rec.Code)
	}
	if rec := callPath(&stubProfiles{}, http.MethodPut, "/api/v1/profile/me/photo", `{"a":1}`, "application/json", "Bearer good"); rec.Code != 400 {
		t.Errorf("not multipart: %d", rec.Code)
	}
	big, ct3 := multipartBody("photo", make([]byte, domain.MaxPhotoBytes+(128<<10)))
	if rec := callPath(&stubProfiles{}, http.MethodPut, "/api/v1/profile/me/photo", big, ct3, "Bearer good"); rec.Code != 413 {
		t.Errorf("oversized: %d", rec.Code)
	}
	invalid := &stubProfiles{err: &domain.ValidationError{Field: "photo", Message: "bad type"}}
	if rec := callPath(invalid, http.MethodPut, "/api/v1/profile/me/photo", body, ct, "Bearer good"); rec.Code != 400 {
		t.Errorf("invalid image: %d", rec.Code)
	}
	if rec := callPath(&stubProfiles{}, http.MethodPut, "/api/v1/profile/me/photo", body, ct, ""); rec.Code != 401 {
		t.Errorf("anonymous: %d", rec.Code)
	}
}

// accountMe supplies the account email shown on the profile.
type accountMe struct{}

func (accountMe) Execute(context.Context, usecase.Identity) (*domain.User, error) {
	return &domain.User{Email: domain.MustEmail("somchai@example.com")}, nil
}
