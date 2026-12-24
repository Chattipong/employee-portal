package security

import "testing"

func TestBcryptHasher(t *testing.T) {
	h := NewBcryptHasher(4)
	hash, err := h.Hash("pw")
	if err != nil || hash == "pw" {
		t.Fatalf("hash: %q %v", hash, err)
	}
	if h.Compare(hash, "pw") != nil {
		t.Fatal("correct password must match")
	}
	if h.Compare(hash, "other") == nil {
		t.Fatal("wrong password must not match")
	}
}
