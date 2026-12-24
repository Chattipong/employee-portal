package storage

import (
	"context"
	"os"
	"path/filepath"
	"testing"
)

func TestLocalStorage(t *testing.T) {
	s, err := NewLocalStorage(t.TempDir())
	if err != nil {
		t.Fatal(err)
	}
	ctx := context.Background()
	if err := s.Put(ctx, "profile-photos/e1/a.png", []byte("x"), "image/png"); err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(s.Root(), "profile-photos/e1/a.png")); string(b) != "x" {
		t.Fatal("file not written")
	}
	if err := s.Delete(ctx, "profile-photos/e1/a.png"); err != nil {
		t.Fatal(err)
	}
	if err := s.Delete(ctx, "profile-photos/e1/missing.png"); err != nil {
		t.Fatalf("deleting a missing file is not an error: %v", err)
	}
	for _, key := range []string{"", "../escape.png", "a/../../escape.png", "/etc/passwd"} {
		if err := s.Put(ctx, key, []byte("x"), ""); err == nil {
			t.Errorf("key %q must be rejected", key)
		}
	}
}
