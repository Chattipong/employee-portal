package domain

import (
	"bytes"
	"errors"
	"fmt"
	"strings"
	"testing"
)

const (
	s1 = "a0000000-0000-0000-0000-000000000001"
	s2 = "a0000000-0000-0000-0000-000000000002"
	s3 = "a0000000-0000-0000-0000-000000000003"
)

var cat = map[string]Skill{
	s1: {s1, "Go", true}, s2: {s2, "React", true}, s3: {s3, "Legacy", false},
}

func TestNormalizeSkillIDs(t *testing.T) {
	got, err := NormalizeSkillIDs([]string{strings.ToUpper(s1), " " + s2 + " ", s1})
	if err != nil || len(got) != 2 || got[0] != s1 || got[1] != s2 {
		t.Fatalf("got %v %v", got, err)
	}
	var v *ValidationError
	for _, bad := range [][]string{{"nope"}, {""}, {"1; DROP TABLE"}} {
		if _, err := NormalizeSkillIDs(bad); !errors.As(err, &v) {
			t.Errorf("%v must be rejected", bad)
		}
	}
	many := make([]string, MaxSkills+1)
	for i := range many {
		many[i] = fmt.Sprintf("a0000000-0000-0000-0000-%012d", i)
	}
	if _, err := NormalizeSkillIDs(many); err == nil {
		t.Error("more than MaxSkills must be rejected")
	}
}

func TestReplaceSkills(t *testing.T) {
	e := &Employee{SkillIDs: []string{s1}}
	c, err := e.ReplaceSkills([]string{s1, s2}, cat)
	if err != nil || c == nil || c.Field != "skills" || c.OldValue != "Go" || c.NewValue != "Go, React" {
		t.Fatalf("add: %+v %v", c, err)
	}
	if c, err := e.ReplaceSkills([]string{s2, s1}, cat); c != nil || err != nil {
		t.Fatalf("same set in other order must be a no-op: %+v %v", c, err)
	}
	var v *ValidationError
	if _, err := e.ReplaceSkills([]string{s1, s2, s3}, cat); !errors.As(err, &v) {
		t.Fatalf("inactive skill must be rejected: %v", err)
	}
	if _, err := e.ReplaceSkills([]string{"b0000000-0000-0000-0000-000000000009"}, cat); !errors.As(err, &v) {
		t.Fatalf("unknown skill must be rejected: %v", err)
	}
	if len(e.SkillIDs) != 2 {
		t.Fatalf("failed updates must not mutate: %v", e.SkillIDs)
	}
	// an already-held skill stays even after the catalog deactivates it
	holder := &Employee{SkillIDs: []string{s3}}
	if c, err := holder.ReplaceSkills([]string{s3, s1}, cat); err != nil || c == nil {
		t.Fatalf("keep deactivated skill: %+v %v", c, err)
	}
	clear := &Employee{SkillIDs: []string{s1}}
	if c, err := clear.ReplaceSkills([]string{}, cat); err != nil || c == nil || c.NewValue != "" {
		t.Fatalf("clear: %+v %v", c, err)
	}
}

func TestDetectImage(t *testing.T) {
	ok := map[string][]byte{
		"jpg":  {0xFF, 0xD8, 0xFF, 0xE0, 0x00},
		"png":  []byte("\x89PNG\r\n\x1a\nxxxx"),
		"webp": []byte("RIFF\x10\x00\x00\x00WEBPVP8 "),
	}
	for ext, data := range ok {
		if img, err := DetectImage(data); err != nil || img.Ext != ext {
			t.Errorf("%s: %+v %v", ext, img, err)
		}
	}
	bad := map[string][]byte{
		"empty": nil, "gif": []byte("GIF89a...."), "html": []byte("<html><script>alert(1)</script>"),
		"svg": []byte("<svg xmlns=...>"), "riff-not-webp": []byte("RIFF\x10\x00\x00\x00WAVEfmt "),
		"too big": append([]byte{0xFF, 0xD8, 0xFF}, bytes.Repeat([]byte{0}, MaxPhotoBytes)...),
	}
	for name, data := range bad {
		var v *ValidationError
		if _, err := DetectImage(data); !errors.As(err, &v) {
			t.Errorf("%s must be rejected, got %v", name, err)
		}
	}
}

func TestChangePhotoAndKey(t *testing.T) {
	e := &Employee{PhotoURL: "old"}
	if c := e.ChangePhoto("old"); c != nil {
		t.Fatal("same key is a no-op")
	}
	if c := e.ChangePhoto("new"); c == nil || c.OldValue != "old" || e.PhotoURL != "new" {
		t.Fatalf("%+v %+v", c, e)
	}
	if k := PhotoKey("e1", "id1", Image{Ext: "png"}); k != "profile-photos/e1/id1.png" {
		t.Fatalf("key = %s", k)
	}
}
