package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/employee-portal/user-service/internal/domain"
)

type fakeRepo struct {
	users  map[string]*domain.User
	events []*domain.Event
}

func (f *fakeRepo) FindByID(_ context.Context, id string) (*domain.User, error) {
	if e, ok := f.users[id]; ok {
		return e, nil
	}
	return nil, domain.ErrUserNotFound
}

func (f *fakeRepo) Update(ctx context.Context, id string, mutate func(*domain.User) (*domain.Event, error)) (*domain.User, error) {
	e, err := f.FindByID(ctx, id)
	if err != nil {
		return nil, err
	}
	ev, err := mutate(e)
	if err == nil && ev != nil {
		f.events = append(f.events, ev)
	}
	return e, err
}

func (f *fakeRepo) FindByEmail(context.Context, string) (*domain.User, error) {
	return nil, domain.ErrUserNotFound
}

type fixedID struct{}

func (fixedID) NewID() string { return "evt-1" }

var (
	at     = time.Date(2026, 12, 24, 8, 0, 0, 0, time.UTC)
	caller = Identity{UserID: "u1", Role: "employee"}
)

func newRepo() *fakeRepo {
	return &fakeRepo{users: map[string]*domain.User{
		"u1": {ID: "u1", FirstName: "Som", MobilePhone: "0811111111"},
		"u2": {ID: "u2", FirstName: "Other"},
	}}
}

func update(r *fakeRepo, c Identity, in domain.ProfileUpdate) (*domain.User, error) {
	return NewUpdateProfileUseCase(r, fakeOrg{}, fixedID{}, func() time.Time { return at }).Execute(context.Background(), c, in)
}

func TestGetUsesTokenUser(t *testing.T) {
	e, err := NewGetProfileUseCase(newRepo()).Execute(context.Background(), caller)
	if err != nil || e.ID != "u1" {
		t.Fatalf("got %+v %v", e, err)
	}
}

func TestUpdateRecordsEvent(t *testing.T) {
	r, phone := newRepo(), "0899999999"
	e, err := update(r, caller, domain.ProfileUpdate{MobilePhone: &phone})
	if err != nil {
		t.Fatal(err)
	}
	if e.MobilePhone != phone || !e.UpdatedAt.Equal(at) || len(r.events) != 1 {
		t.Fatalf("employee=%+v events=%d", e, len(r.events))
	}
	ev := r.events[0]
	if ev.ID != "evt-1" || ev.Type != domain.EventProfileUpdated || ev.UserID != "u1" || ev.ChangedBy != "u1" ||
		len(ev.Changes) != 1 || ev.Changes[0].OldValue != "0811111111" || ev.Changes[0].NewValue != phone {
		t.Fatalf("unexpected event: %+v", ev)
	}
}

func TestUpdateSameValueEmitsNothing(t *testing.T) {
	r, phone := newRepo(), " 0811111111 "
	if _, err := update(r, caller, domain.ProfileUpdate{MobilePhone: &phone}); err != nil || len(r.events) != 0 {
		t.Fatalf("err=%v events=%d", err, len(r.events))
	}
}

func TestUpdateErrors(t *testing.T) {
	bad, good := "abc", "0812345678"
	var v *domain.ValidationError
	r := newRepo()
	if _, err := update(r, caller, domain.ProfileUpdate{MobilePhone: &bad}); !errors.As(err, &v) || len(r.events) != 0 {
		t.Fatalf("want validation error, got %v", err)
	}
	if _, err := update(r, Identity{UserID: "ghost"}, domain.ProfileUpdate{MobilePhone: &good}); !errors.Is(err, domain.ErrUserNotFound) {
		t.Fatalf("want not found, got %v", err)
	}
}
