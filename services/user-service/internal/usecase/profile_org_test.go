package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/employee-portal/user-service/internal/domain"
)

const (
	eng      = "d0000000-0000-0000-0000-000000000001"
	hr       = "d0000000-0000-0000-0000-000000000002"
	dev      = "f0000000-0000-0000-0000-000000000001"
	hrLead   = "f0000000-0000-0000-0000-000000000002"
	retired  = "f0000000-0000-0000-0000-000000000003"
	notThere = "f0000000-0000-0000-0000-000000000009"
)

type fakeOrg struct{ err error }

func (f fakeOrg) Org(context.Context) (domain.OrgCatalog, error) {
	return domain.OrgCatalog{
		Departments: map[string]domain.Department{
			eng: {ID: eng, Name: "Engineering", Active: true},
			hr:  {ID: hr, Name: "HR", Active: true},
		},
		Positions: map[string]domain.Position{
			dev:     {ID: dev, DepartmentID: eng, Name: "Developer", Active: true},
			hrLead:  {ID: hrLead, DepartmentID: hr, Name: "HR Lead", Active: true},
			retired: {ID: retired, DepartmentID: eng, Name: "Old", Active: false},
		},
	}, f.err
}

func orgUpdate(r *fakeRepo, c fakeOrg, dept, pos string) error {
	r.users["u1"].DepartmentID, r.users["u1"].PositionID = eng, dev
	_, err := NewUpdateProfileUseCase(r, c, fixedID{}, func() time.Time { return at }).Execute(context.Background(), caller,
		domain.ProfileUpdate{DepartmentID: &dept, PositionID: &pos})
	return err
}

func TestChangeDepartmentAndPosition(t *testing.T) {
	r := newRepo()
	if err := orgUpdate(r, fakeOrg{}, hr, hrLead); err != nil {
		t.Fatal(err)
	}
	u := r.users["u1"]
	if u.DepartmentID != hr || u.PositionID != hrLead || len(r.events) != 1 {
		t.Fatalf("%+v events=%d", u, len(r.events))
	}
	got := r.events[0].Changes
	if len(got) != 2 || got[0] != (domain.FieldChange{Field: "department", OldValue: "Engineering", NewValue: "HR"}) ||
		got[1].NewValue != "HR Lead" {
		t.Fatalf("%+v", got)
	}
}

func TestChangeOrgRejections(t *testing.T) {
	for name, pair := range map[string][2]string{
		"position of another department": {eng, hrLead},
		"department without position":    {hr, dev},
		"inactive position":              {eng, retired},
		"unknown position":               {eng, notThere},
		"cleared":                        {"", ""},
	} {
		r := newRepo()
		var invalid *domain.ValidationError
		if err := orgUpdate(r, fakeOrg{}, pair[0], pair[1]); !errors.As(err, &invalid) || len(r.events) != 0 {
			t.Errorf("%s: %v", name, err)
		}
	}
	if err := orgUpdate(newRepo(), fakeOrg{err: domain.ErrCatalogUnavailable}, hr, hrLead); !errors.Is(err, domain.ErrCatalogUnavailable) {
		t.Errorf("catalog down: %v", err)
	}
}
