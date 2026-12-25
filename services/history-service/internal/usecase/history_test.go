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

func (f *fakeRepo) ListSince(_ context.Context, userID string, since time.Time, page domain.Page) ([]domain.Entry, int, error) {
	f.since = since
	var out []domain.Entry
	for _, e := range f.entries {
		if e.UserID == userID && !e.ChangedAt.Before(since) {
			out = append(out, e)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i].ChangedAt.After(out[j].ChangedAt) })
	total := len(out)
	from := min(page.Offset(), total)
	return out[from:min(from+page.Size, total)], total, f.err
}

func (f *fakeRepo) DeleteBefore(_ context.Context, cutoff time.Time) (int64, error) {
	var kept []domain.Entry
	for _, e := range f.entries {
		if !e.ChangedAt.Before(cutoff) {
			kept = append(kept, e)
		}
	}
	n := int64(len(f.entries) - len(kept))
	f.entries = kept
	return n, f.err
}

type ids struct{ n int }

func (i *ids) NewID() string { i.n++; return string(rune('a' + i.n)) }

func event(at time.Time) domain.Event {
	return domain.Event{ID: evID, Type: domain.EventProfileUpdated, UserID: emp, ChangedBy: usr, OccurredAt: at,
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

func seeded() *fakeRepo {
	r := newRepo()
	rec := NewRecordEventUseCase(r, &ids{})
	_, _ = rec.Execute(context.Background(), event(now.AddDate(0, 0, -3)))
	old := event(now.AddDate(0, 0, -20))
	old.ID = "22222222-2222-2222-2222-222222222222"
	_, _ = rec.Execute(context.Background(), old)
	return r
}

func clock() time.Time { return now }

func TestGetHistoryWindowAndPaging(t *testing.T) {
	get := NewGetHistoryUseCase(seeded(), clock, 7)
	caller := Identity{UserID: emp}

	res, err := get.Execute(context.Background(), caller, "", "")
	if err != nil || res.Days != 7 || res.Total != 2 || len(res.Entries) != 2 ||
		res.Page != (domain.Page{Number: 1, Size: 10}) || !res.From.Equal(now.AddDate(0, 0, -7)) {
		t.Fatalf("defaults: %+v %v", res, err)
	}
	if res, _ := get.Execute(context.Background(), caller, "2", "1"); len(res.Entries) != 1 || res.Total != 2 {
		t.Fatalf("second page: %+v", res)
	}
	if res, _ := get.Execute(context.Background(), caller, "9", "10"); len(res.Entries) != 0 || res.Total != 2 {
		t.Fatalf("past the end: %+v", res)
	}
	var v *domain.ValidationError
	for _, bad := range [][2]string{{"0", ""}, {"x", ""}, {"", "0"}, {"", "101"}} {
		if _, err := get.Execute(context.Background(), caller, bad[0], bad[1]); !errors.As(err, &v) {
			t.Errorf("%v must be rejected: %v", bad, err)
		}
	}
	// only the caller's own history
	if res, _ := get.Execute(context.Background(), Identity{UserID: "someone-else"}, "", ""); res.Total != 0 {
		t.Fatalf("must not leak other users: %+v", res)
	}
}

func TestPurgeDeletesOnlyExpired(t *testing.T) {
	r := seeded()
	n, err := NewPurgeHistoryUseCase(r, clock, 7).Execute(context.Background())
	if err != nil || n != 2 || len(r.entries) != 2 {
		t.Fatalf("deleted=%d left=%d %v", n, len(r.entries), err)
	}
}
