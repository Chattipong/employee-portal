package usecase

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/employee-portal/catalog-service/internal/domain"
)

type fakeRepo struct {
	skills    []domain.Skill
	gotSearch string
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

// newest first, like the real repository: the last skill added comes first
func (f *fakeRepo) ListPage(_ context.Context, search string, offset, limit int) ([]domain.Skill, int, error) {
	f.gotSearch = search
	var all []domain.Skill
	for i := len(f.skills) - 1; i >= 0; i-- {
		s := f.skills[i]
		if strings.Contains(strings.ToLower(s.Name+" "+s.Description), strings.ToLower(search)) {
			all = append(all, s)
		}
	}
	if offset > len(all) {
		offset = len(all)
	}
	end := min(offset+limit, len(all))
	return all[offset:end], len(all), nil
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

func TestListSkillsPage(t *testing.T) {
	r := &fakeRepo{skills: []domain.Skill{
		{ID: "1", Name: "A"}, {ID: "2", Name: "B", IsActive: true}, {ID: "3", Name: "C"}, {ID: "4", Name: "D", IsActive: true}, {ID: "5", Name: "E"},
	}}
	uc := NewListSkillsPageUseCase(r)
	p, err := uc.Execute(context.Background(), 1, 2, "")
	if err != nil || p.Total != 5 || p.Page != 1 || p.PageSize != 2 || len(p.Items) != 2 || p.Items[0].ID != "5" || p.Items[1].ID != "4" {
		t.Fatalf("page 1 (newest first, inactive included): %+v %v", p, err)
	}
	if p, _ = uc.Execute(context.Background(), 3, 2, ""); len(p.Items) != 1 || p.Items[0].ID != "1" {
		t.Fatalf("last page: %+v", p)
	}
	if p, _ = uc.Execute(context.Background(), 9, 2, ""); len(p.Items) != 0 || p.Total != 5 {
		t.Fatalf("past the end: %+v", p)
	}
	var v *domain.ValidationError
	for _, c := range [][2]int{{0, 10}, {-1, 10}, {1, 0}, {1, domain.MaxPageSize + 1}} {
		if _, err := uc.Execute(context.Background(), c[0], c[1], ""); !errors.As(err, &v) {
			t.Errorf("page=%d size=%d: want a validation error, got %v", c[0], c[1], err)
		}
	}
}

func TestListSkillsPageSearch(t *testing.T) {
	r := &fakeRepo{skills: []domain.Skill{
		{ID: "1", Name: "Go", Description: "Backend"}, {ID: "2", Name: "React", Description: "UI"}, {ID: "3", Name: "Django", Description: "Backend"},
	}}
	uc := NewListSkillsPageUseCase(r)
	p, err := uc.Execute(context.Background(), 1, 10, "  backend ")
	if err != nil || r.gotSearch != "backend" || p.Total != 2 || p.Items[0].ID != "3" || p.Items[1].ID != "1" {
		t.Fatalf("search is trimmed and filters (newest first): %q %+v %v", r.gotSearch, p, err)
	}
	if p, _ = uc.Execute(context.Background(), 1, 10, "zzz"); p.Total != 0 || len(p.Items) != 0 {
		t.Fatalf("no match: %+v", p)
	}
	var v *domain.ValidationError
	if _, err := uc.Execute(context.Background(), 1, 10, strings.Repeat("a", domain.MaxSearchLen+1)); !errors.As(err, &v) || v.Field != "search" {
		t.Fatalf("too long: %v", err)
	}
}
