package usecase

import (
	"context"
	"errors"
	"sort"
	"testing"
	"time"

	"github.com/employee-portal/history-service/internal/domain"
)

const (
	evID = "11111111-1111-1111-1111-111111111111"
	emp  = "e0000000-0000-0000-0000-000000000001"
	usr  = "c0000000-0000-0000-0000-000000000001"
)

var now = time.Date(2026, 12, 24, 8, 0, 0, 0, time.UTC)

// fakeRepo mimics the real repository: Record is exactly-once per event id.
type fakeRepo struct {
	processed map[string]bool
	entries   []domain.Entry
	err       error
	since     time.Time
}

func newRepo() *fakeRepo { return &fakeRepo{processed: map[string]bool{}} }

func (f *fakeRepo) Record(_ context.Context, id string, es []domain.Entry) (bool, error) {
	if f.err != nil {
		return false, f.err
	}
	if f.processed[id] {
		return false, nil
	}
	f.processed[id] = true
	f.entries = append(f.entries, es...)
	return true, nil
}

func (f *fakeRepo) ListSince(_ context.Context, employeeID string, since time.Time) ([]domain.Entry, error) {
	f.since = since
	var out []domain.Entry
	for _, e := range f.entries {
		if e.EmployeeID == employeeID && !e.ChangedAt.Before(since) {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ChangedAt.After(out[j].ChangedAt) })
	return out, f.err
}

type ids struct{ n int }

func (i *ids) NewID() string { i.n++; return string(rune('a' + i.n)) }

func event(at time.Time) domain.Event {
	return domain.Event{ID: evID, Type: domain.EventProfileUpdated, EmployeeID: emp, ChangedBy: usr, OccurredAt: at,
		Changes: []domain.Change{{Field: "email", OldValue: "a", NewValue: "b"}, {Field: "address", NewValue: "x"}}}
}

func TestRecordIsIdempotent(t *testing.T) {
	r := newRepo()
	uc := NewRecordEventUseCase(r, &ids{})
	if ok, err := uc.Execute(context.Background(), event(now)); !ok || err != nil || len(r.entries) != 2 {
		t.Fatalf("first: %v %v entries=%d", ok, err, len(r.entries))
	}
	// Kafka delivers at-least-once: the same event again must not duplicate rows.
	if ok, err := uc.Execute(context.Background(), event(now)); ok || err != nil || len(r.entries) != 2 {
		t.Fatalf("duplicate: %v %v entries=%d", ok, err, len(r.entries))
	}
}

func TestRecordErrors(t *testing.T) {
	var v *domain.ValidationError
	r := newRepo()
	bad := event(now)
	bad.Changes = nil
	if _, err := NewRecordEventUseCase(r, &ids{}).Execute(context.Background(), bad); !errors.As(err, &v) || len(r.entries) != 0 {
		t.Fatalf("invalid event: %v", err)
	}
	r.err = errors.New("db down")
	_, err := NewRecordEventUseCase(r, &ids{}).Execute(context.Background(), event(now))
	if err == nil || errors.As(err, &v) {
		t.Fatalf("a db error must stay transient (not a ValidationError): %v", err)
	}
}

func TestGetHistoryWindow(t *testing.T) {
	r := newRepo()
	rec := NewRecordEventUseCase(r, &ids{})
	_, _ = rec.Execute(context.Background(), event(now.AddDate(0, 0, -3)))
	old := event(now.AddDate(0, 0, -20))
	old.ID = "22222222-2222-2222-2222-222222222222"
	_, _ = rec.Execute(context.Background(), old)

	get := NewGetHistoryUseCase(r, func() time.Time { return now }, 7)
	caller := Identity{UserID: usr, EmployeeID: emp}

	res, err := get.Execute(context.Background(), caller, "")
	if err != nil || res.Days != 7 || len(res.Entries) != 2 || !res.From.Equal(now.AddDate(0, 0, -7)) {
		t.Fatalf("default 7 days: %+v %v", res, err)
	}
	if res, _ := get.Execute(context.Background(), caller, "30"); len(res.Entries) != 4 || res.Days != 30 {
		t.Fatalf("30 days: %+v", res)
	}
	var v *domain.ValidationError
	if _, err := get.Execute(context.Background(), caller, "5"); !errors.As(err, &v) {
		t.Fatalf("5 days: %v", err)
	}
	// only the caller's own history
	if res, _ := get.Execute(context.Background(), Identity{EmployeeID: "someone-else"}, "90"); len(res.Entries) != 0 {
		t.Fatalf("must not leak other employees: %+v", res)
	}
}

func TestGetHistoryUsesConfiguredDefault(t *testing.T) {
	res, err := NewGetHistoryUseCase(newRepo(), func() time.Time { return now }, 30).Execute(context.Background(), Identity{EmployeeID: emp}, "")
	if err != nil || res.Days != 30 {
		t.Fatalf("%+v %v", res, err)
	}
}
