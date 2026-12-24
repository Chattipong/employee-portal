package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strings"
	"testing"
	"time"

	"github.com/employee-portal/history-service/internal/domain"
	"github.com/employee-portal/history-service/internal/usecase"
	"github.com/gin-gonic/gin"
)

func init() { gin.SetMode(gin.TestMode) }

type stubGet struct {
	res    *usecase.HistoryResult
	err    error
	caller usecase.Identity
	days   string
}

func (s *stubGet) Execute(_ context.Context, c usecase.Identity, days string) (*usecase.HistoryResult, error) {
	s.caller, s.days = c, days
	return s.res, s.err
}

type verifier struct{}

func (verifier) Execute(raw string) (*usecase.Identity, error) {
	if raw != "good" {
		return nil, domain.ErrInvalidToken
	}
	return &usecase.Identity{UserID: "u1", EmployeeID: "e1"}, nil
}

func do(s *stubGet, path, token string) *httptest.ResponseRecorder {
	r := NewRouter(NewHistoryHandler(s), verifier{}, nil)
	req := httptest.NewRequest("GET", path, nil)
	if token != "" {
		req.Header.Set("Authorization", "Bearer "+token)
	}
	rec := httptest.NewRecorder()
	r.ServeHTTP(rec, req)
	return rec
}

var at = time.Date(2026, 12, 24, 8, 0, 0, 0, time.UTC)

func TestAuthRequired(t *testing.T) {
	for _, tok := range []string{"", "bad"} {
		if rec := do(&stubGet{}, "/api/v1/profile/me/history", tok); rec.Code != 401 {
			t.Errorf("token=%q: %d", tok, rec.Code)
		}
	}
}

func TestGetHistory(t *testing.T) {
	s := &stubGet{res: &usecase.HistoryResult{Days: 7, From: at.AddDate(0, 0, -7), Entries: []domain.Entry{
		{ID: "i1", FieldName: "mobile_phone", OldValue: "0811", NewValue: "0899", ChangedBy: "u1", ChangedAt: at},
		{ID: "i2", FieldName: "address", OldValue: "", NewValue: "New", ChangedBy: "u1", ChangedAt: at},
	}}}
	rec := do(s, "/api/v1/profile/me/history?days=30", "good")
	if rec.Code != 200 || s.caller.EmployeeID != "e1" || s.days != "30" {
		t.Fatalf("%d caller=%+v days=%q", rec.Code, s.caller, s.days)
	}
	var got historyResponse
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if got.Days != 7 || len(got.Items) != 2 || got.Items[0].FieldName != "mobile_phone" || *got.Items[0].NewValue != "0899" {
		t.Fatalf("%+v", got)
	}
	if got.Items[1].OldValue != nil {
		t.Fatal("empty old_value must be null")
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("history must not be cached")
	}
}

func TestEmptyItemsIsArray(t *testing.T) {
	rec := do(&stubGet{res: &usecase.HistoryResult{Days: 7}}, "/api/v1/profile/me/history", "good")
	if !strings.Contains(rec.Body.String(), `"items":[]`) {
		t.Fatalf("%s", rec.Body)
	}
}

func TestErrors(t *testing.T) {
	for status, err := range map[int]error{
		400: &domain.ValidationError{Field: "days", Message: "must be one of 7, 30, 90"},
		500: errors.New("secret detail"),
	} {
		rec := do(&stubGet{err: err}, "/api/v1/profile/me/history", "good")
		if rec.Code != status || strings.Contains(rec.Body.String(), "secret") {
			t.Errorf("want %d got %d %s", status, rec.Code, rec.Body)
		}
	}
}
