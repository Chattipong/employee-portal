package usecase

import (
	"context"
	"errors"
	"testing"

	"github.com/employee-portal/catalog-service/internal/domain"
)

type fakeOrg struct {
	domain.OrgRepository // unused methods panic
	depts                []domain.Department
	positions            []domain.Position
}

func (f *fakeOrg) CreateDepartment(_ context.Context, d *domain.Department) error {
	f.depts = append(f.depts, *d)
	return nil
}
func (f *fakeOrg) CreatePosition(_ context.Context, p *domain.Position) error {
	f.positions = append(f.positions, *p)
	return nil
}
func (f *fakeOrg) UpdatePosition(_ context.Context, _ string, mutate func(*domain.Position) error) (*domain.Position, error) {
	p := f.positions[0]
	if err := mutate(&p); err != nil {
		return nil, err
	}
	f.positions[0] = p
	return &p, nil
}

func TestOrgAdmin(t *testing.T) {
	ctx, r := context.Background(), &fakeOrg{}
	uc := NewOrgAdminUseCase(r, &seq{})

	d, err := uc.CreateDepartment(ctx, " Finance ", "")
	if err != nil || d.Name != "Finance" || !d.IsActive {
		t.Fatalf("%+v %v", d, err)
	}
	var v *domain.ValidationError
	if _, err := uc.CreatePosition(ctx, "", "Accountant", ""); !errors.As(err, &v) || v.Field != "departmentId" {
		t.Fatalf("position without department: %v", err)
	}
	if _, err := uc.CreatePosition(ctx, d.ID, "Accountant", ""); err != nil {
		t.Fatal(err)
	}
	name, off := "Senior Accountant", false
	p, err := uc.UpdatePosition(ctx, "x", domain.SkillUpdate{Name: &name, IsActive: &off})
	if err != nil || p.Name != name || p.IsActive || p.DepartmentID != d.ID {
		t.Fatalf("%+v %v", p, err)
	}
	empty := "  "
	if _, err := uc.UpdatePosition(ctx, "x", domain.SkillUpdate{Name: &empty}); !errors.As(err, &v) || r.positions[0].Name != name {
		t.Fatalf("blank name must be rejected and change nothing: %v", err)
	}
	if _, err := uc.DepartmentPage(ctx, 0, 10, ""); !errors.As(err, &v) {
		t.Fatalf("bad page: %v", err)
	}
}

func (f *fakeOrg) Delete(context.Context, domain.Kind, string) error { return nil }
