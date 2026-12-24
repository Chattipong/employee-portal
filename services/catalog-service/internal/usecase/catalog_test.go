package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/employee-portal/catalog-service/internal/domain"
)

type fakeRepo struct {
	skills []domain.Skill
}

func (f *fakeRepo) List(_ context.Context, inc bool) ([]domain.Skill, error) {
	var out []domain.Skill
	for _, s := range f.skills {
		if s.IsActive || inc {
			out = append(out, s)
		}
	}
	return out, nil
}

func (f *fakeRepo) Create(_ context.Context, s *domain.Skill) error {
	for _, e := range f.skills {
		if strings.EqualFold(e.Name, s.Name) {
			return domain.ErrConflict
		}
	}
	f.skills = append(f.skills, *s)
	return nil
}

func (f *fakeRepo) Update(_ context.Context, id string, mutate func(*domain.Skill) error) (*domain.Skill, error) {
	for i := range f.skills {
		if f.skills[i].ID == id {
			c := f.skills[i]
			if err := mutate(&c); err != nil {
				return nil, err
			}
			f.skills[i] = c
			return &c, nil
		}
	}
	return nil, domain.ErrNotFound
}

type seq struct{ n int }

func (s *seq) NewID() string { s.n++; return "id-" + string(rune('0'+s.n)) }

func TestCreateAndList(t *testing.T) {
	r := &fakeRepo{}
	create := NewCreateSkillUseCase(r, &seq{})
	s, err := create.Execute(context.Background(), " Go ", "")
	if err != nil || s.ID != "id-1" || s.Name != "Go" || !s.IsActive {
		t.Fatalf("%+v %v", s, err)
	}
	if _, err := create.Execute(context.Background(), "go", ""); !errors.Is(err, domain.ErrConflict) {
		t.Fatalf("duplicate (case-insensitive): %v", err)
	}
	var v *domain.ValidationError
	if _, err := create.Execute(context.Background(), "", ""); !errors.As(err, &v) {
		t.Fatalf("empty name: %v", err)
	}
	list, _ := NewListSkillsUseCase(r).Execute(context.Background(), false)
	if len(list) != 1 {
		t.Fatalf("list: %+v", list)
	}
}

func TestUpdateSkill(t *testing.T) {
	r := &fakeRepo{skills: []domain.Skill{{ID: "a", Name: "Go", IsActive: true}}}
	uc := NewUpdateSkillUseCase(r)
	off := false
	s, err := uc.Execute(context.Background(), "a", domain.SkillUpdate{IsActive: &off})
	if err != nil || s.IsActive {
		t.Fatalf("%+v %v", s, err)
	}
	if active, _ := NewListSkillsUseCase(r).Execute(context.Background(), false); len(active) != 0 {
		t.Fatal("deactivated skill must be hidden by default")
	}
	if all, _ := NewListSkillsUseCase(r).Execute(context.Background(), true); len(all) != 1 {
		t.Fatal("include_inactive must show it")
	}
	if _, err := uc.Execute(context.Background(), "missing", domain.SkillUpdate{IsActive: &off}); !errors.Is(err, domain.ErrNotFound) {
		t.Fatalf("not found: %v", err)
	}
	var v *domain.ValidationError
	if _, err := uc.Execute(context.Background(), "a", domain.SkillUpdate{}); !errors.As(err, &v) {
		t.Fatalf("empty update: %v", err)
	}
}
