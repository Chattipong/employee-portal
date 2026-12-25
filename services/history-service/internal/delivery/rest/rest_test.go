package rest

import (
	"context"
	"encoding/json"
	"errors"
	"net/http/httptest"
	"strconv"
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
	page   string
	size   string
}

func (s *stubGet) Execute(_ context.Context, c usecase.Identity, page, size string) (*usecase.HistoryResult, error) {
	s.caller, s.page, s.size = c, page, size
	return s.res, s.err
}

type verifier struct{}

func (verifier) Execute(raw string) (*usecase.Identity, error) {
	if raw != "good" {
		return nil, domain.ErrInvalidToken
	}
	return &usecase.Identity{UserID: "u1"}, nil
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
	s := &stubGet{res: &usecase.HistoryResult{Days: 7, From: at.AddDate(0, 0, -7), Page: domain.Page{Number: 2, Size: 10}, Total: 21, Entries: []domain.Entry{
		{ID: "i1", FieldName: "mobile_phone", OldValue: "0811", NewValue: "0899", ChangedBy: "u1", ChangedAt: at},
		{ID: "i2", FieldName: "address", OldValue: "", NewValue: "New", ChangedBy: "u1", ChangedAt: at},
	}}}
	rec := do(s, "/api/v1/profile/me/history?page=2&pageSize=10", "good")
	if rec.Code != 200 || s.caller.UserID != "u1" || s.page != "2" || s.size != "10" {
		t.Fatalf("%d caller=%+v page=%q size=%q", rec.Code, s.caller, s.page, s.size)
	}
	var got struct {
		Code       string         `json:"code"`
		Data       []itemResponse `json:"data"`
		Pagination pagination     `json:"pagination"`
	}
	_ = json.Unmarshal(rec.Body.Bytes(), &got)
	if got.Code != "S200" || len(got.Data) != 2 || got.Data[0].FieldName != "mobile_phone" || *got.Data[0].NewValue != "0899" {
		t.Fatalf("%s", rec.Body)
	}
	if got.Pagination != (pagination{Page: 2, PageSize: 10, TotalPage: 3, TotalCount: 21}) {
		t.Fatalf("paging: %+v", got.Pagination)
	}
	if got.Data[1].OldValue != nil {
		t.Fatal("empty old_value must be null")
	}
	if rec.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("history must not be cached")
	}
}

func TestEmptyItemsIsArray(t *testing.T) {
	rec := do(&stubGet{res: &usecase.HistoryResult{Days: 7}}, "/api/v1/profile/me/history", "good")
	if !strings.Contains(rec.Body.String(), `"data":[]`) {
		t.Fatalf("%s", rec.Body)
	}
}

func TestErrors(t *testing.T) {
	for status, err := range map[int]error{
		400: &domain.ValidationError{Field: "page", Message: "must be a number"},
		500: errors.New("secret detail"),
	} {
		rec := do(&stubGet{err: err}, "/api/v1/profile/me/history", "good")
		if rec.Code != status || strings.Contains(rec.Body.String(), "secret") || !strings.Contains(rec.Body.String(), `"code":"E`+strconv.Itoa(status)+`"`) {
			t.Errorf("want %d got %d %s", status, rec.Code, rec.Body)
		}
	}
}
