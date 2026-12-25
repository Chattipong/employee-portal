package catalog

import (
	"context"
	"errors"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/employee-portal/user-service/internal/domain"
)

func TestListSkills(t *testing.T) {
	srv := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/api/v1/skills" {
			t.Errorf("path %s", r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"code":"S200","message":"Success.","data":[{"id":"A0000000-0000-0000-0000-000000000001","name":"Go","isActive":true},{"id":"b","name":"X","isActive":false}]}`))
	}))
	defer srv.Close()
	got, err := NewClient(srv.URL + "/").ListSkills(context.Background())
	if err != nil || len(got) != 2 || got[0].ID != "a0000000-0000-0000-0000-000000000001" || !got[0].Active || got[1].Active {
		t.Fatalf("%+v %v", got, err)
	}
}

func TestListSkillsFailures(t *testing.T) {
	bad := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { w.WriteHeader(500) }))
	defer bad.Close()
	junk := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) { _, _ = w.Write([]byte("<html>")) }))
	defer junk.Close()
	for name, url := range map[string]string{"500": bad.URL, "junk": junk.URL, "unreachable": "http://127.0.0.1:1"} {
		if _, err := NewClient(url).ListSkills(context.Background()); !errors.Is(err, domain.ErrCatalogUnavailable) {
			t.Errorf("%s: %v", name, err)
		}
	}
}
