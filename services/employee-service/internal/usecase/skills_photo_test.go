package usecase

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/employee-portal/employee-service/internal/domain"
)

const (
	sk1 = "a0000000-0000-0000-0000-000000000001"
	sk2 = "a0000000-0000-0000-0000-000000000002"
	sk3 = "a0000000-0000-0000-0000-000000000003"
)

type fakeCatalog struct {
	skills []domain.Skill
	err    error
}

func (f fakeCatalog) ListSkills(context.Context) ([]domain.Skill, error) { return f.skills, f.err }

var goodCatalog = fakeCatalog{skills: []domain.Skill{{ID: sk1, Name: "Go", Active: true}, {ID: sk2, Name: "React", Active: true}, {ID: sk3, Name: "Old", Active: false}}}

func skillRepo() *fakeRepo {
	return &fakeRepo{employees: map[string]*domain.Employee{"e1": {ID: "e1", SkillIDs: []string{sk1}}}}
}

func TestUpdateSkills(t *testing.T) {
	r := skillRepo()
	uc := NewUpdateSkillsUseCase(r, goodCatalog, fixedID{}, func() time.Time { return at })
	e, err := uc.Execute(context.Background(), caller, []string{sk1, sk2})
	if err != nil || len(e.SkillIDs) != 2 || len(r.events) != 1 {
		t.Fatalf("%+v %v events=%d", e, err, len(r.events))
	}
	ev := r.events[0]
	if ev.Type != domain.EventSkillsUpdated || ev.Changes[0].OldValue != "Go" || ev.Changes[0].NewValue != "Go, React" {
		t.Fatalf("unexpected event %+v", ev)
	}
	// same set again: no event
	if _, err := uc.Execute(context.Background(), caller, []string{sk2, sk1}); err != nil || len(r.events) != 1 {
		t.Fatalf("no-op: %v events=%d", err, len(r.events))
	}
}

func TestUpdateSkillsRejections(t *testing.T) {
	var v *domain.ValidationError
	r := skillRepo()
	uc := NewUpdateSkillsUseCase(r, goodCatalog, fixedID{}, func() time.Time { return at })
	if _, err := uc.Execute(context.Background(), caller, []string{sk3}); !errors.As(err, &v) {
		t.Fatalf("inactive: %v", err)
	}
	if _, err := uc.Execute(context.Background(), caller, []string{"bad"}); !errors.As(err, &v) {
		t.Fatalf("invalid id: %v", err)
	}
	down := NewUpdateSkillsUseCase(r, fakeCatalog{err: domain.ErrCatalogUnavailable}, fixedID{}, func() time.Time { return at })
	if _, err := down.Execute(context.Background(), caller, []string{sk1}); !errors.Is(err, domain.ErrCatalogUnavailable) {
		t.Fatalf("catalog down: %v", err)
	}
	if len(r.events) != 0 {
		t.Fatal("rejected updates must not emit events")
	}
}

type fakeStorage struct {
	files  map[string]bool
	putErr error
}

func (f *fakeStorage) Put(_ context.Context, key string, _ []byte, _ string) error {
	if f.putErr != nil {
		return f.putErr
	}
	f.files[key] = true
	return nil
}
func (f *fakeStorage) Delete(_ context.Context, key string) error { delete(f.files, key); return nil }

var png = []byte("\x89PNG\r\n\x1a\ndata")

func TestUploadPhoto(t *testing.T) {
	r := &fakeRepo{employees: map[string]*domain.Employee{"e1": {ID: "e1", PhotoURL: "profile-photos/e1/old.png"}}}
	st := &fakeStorage{files: map[string]bool{"profile-photos/e1/old.png": true}}
	e, err := NewUploadPhotoUseCase(r, st, fixedID{}, func() time.Time { return at }).Execute(context.Background(), caller, png)
	if err != nil || e.PhotoURL != "profile-photos/e1/evt-1.png" {
		t.Fatalf("%+v %v", e, err)
	}
	if !st.files[e.PhotoURL] || st.files["profile-photos/e1/old.png"] {
		t.Fatalf("new file stored and old one removed, files=%v", st.files)
	}
	if len(r.events) != 1 || r.events[0].Changes[0].Field != "photo_url" {
		t.Fatalf("events: %+v", r.events)
	}
}

func TestUploadPhotoRejectsAndCleansUp(t *testing.T) {
	var v *domain.ValidationError
	st := &fakeStorage{files: map[string]bool{}}
	uc := NewUploadPhotoUseCase(skillRepo(), st, fixedID{}, func() time.Time { return at })
	if _, err := uc.Execute(context.Background(), caller, []byte("<html>")); !errors.As(err, &v) || len(st.files) != 0 {
		t.Fatalf("non-image: %v files=%v", err, st.files)
	}
	// DB failure after upload: the new file must be removed
	ghost := Identity{UserID: "u", EmployeeID: "ghost"}
	if _, err := uc.Execute(context.Background(), ghost, png); !errors.Is(err, domain.ErrEmployeeNotFound) || len(st.files) != 0 {
		t.Fatalf("orphan file left behind: %v files=%v", err, st.files)
	}
	broken := NewUploadPhotoUseCase(skillRepo(), &fakeStorage{files: map[string]bool{}, putErr: errors.New("disk full")}, fixedID{}, func() time.Time { return at })
	if _, err := broken.Execute(context.Background(), caller, png); err == nil {
		t.Fatal("storage error must surface")
	}
}
