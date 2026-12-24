package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/employee-portal/user-service/internal/domain"
)

type fakeRepo struct {
	employees map[string]*domain.Employee
	events    []*domain.Event
}

func (f *fakeRepo) FindByID(_ context.Context, id string) (*domain.Employee, error) {
	if e, ok := f.employees[id]; ok {
		return e, nil
	}
	return nil, domain.ErrEmployeeNotFound
}

func (f *fakeRepo) Update(ctx context.Context, id string, mutate func(*domain.Employee) (*domain.Event, error)) (*domain.Employee, error) {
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

type fixedID struct{}

func (fixedID) NewID() string { return "evt-1" }

var (
	at     = time.Date(2026, 12, 24, 8, 0, 0, 0, time.UTC)
	caller = Identity{UserID: "u1", EmployeeID: "e1", Role: "employee"}
)

func newRepo() *fakeRepo {
	return &fakeRepo{employees: map[string]*domain.Employee{
		"e1": {ID: "e1", FirstName: "Som", MobilePhone: "0811111111"},
		"e2": {ID: "e2", FirstName: "Other"},
	}}
}

func update(r *fakeRepo, c Identity, in domain.ContactUpdate) (*domain.Employee, error) {
	return NewUpdateProfileUseCase(r, fixedID{}, func() time.Time { return at }).Execute(context.Background(), c, in)
}

func TestGetUsesTokenEmployee(t *testing.T) {
	e, err := NewGetProfileUseCase(newRepo()).Execute(context.Background(), caller)
	if err != nil || e.ID != "e1" {
		t.Fatalf("got %+v %v", e, err)
	}
}

func TestUpdateRecordsEvent(t *testing.T) {
	r, phone := newRepo(), "0899999999"
	e, err := update(r, caller, domain.ContactUpdate{MobilePhone: &phone})
	if err != nil {
		t.Fatal(err)
	}
	if e.MobilePhone != phone || !e.UpdatedAt.Equal(at) || len(r.events) != 1 {
		t.Fatalf("employee=%+v events=%d", e, len(r.events))
	}
	ev := r.events[0]
	if ev.ID != "evt-1" || ev.Type != domain.EventProfileUpdated || ev.EmployeeID != "e1" || ev.ChangedBy != "u1" ||
		len(ev.Changes) != 1 || ev.Changes[0].OldValue != "0811111111" || ev.Changes[0].NewValue != phone {
		t.Fatalf("unexpected event: %+v", ev)
	}
}

func TestUpdateSameValueEmitsNothing(t *testing.T) {
	r, phone := newRepo(), " 0811111111 "
	if _, err := update(r, caller, domain.ContactUpdate{MobilePhone: &phone}); err != nil || len(r.events) != 0 {
		t.Fatalf("err=%v events=%d", err, len(r.events))
	}
}

func TestUpdateErrors(t *testing.T) {
	bad, good := "abc", "0812345678"
	var v *domain.ValidationError
	r := newRepo()
	if _, err := update(r, caller, domain.ContactUpdate{MobilePhone: &bad}); !errors.As(err, &v) || len(r.events) != 0 {
		t.Fatalf("want validation error, got %v", err)
	}
	if _, err := update(r, Identity{EmployeeID: "ghost"}, domain.ContactUpdate{MobilePhone: &good}); !errors.Is(err, domain.ErrEmployeeNotFound) {
		t.Fatalf("want not found, got %v", err)
	}
}
