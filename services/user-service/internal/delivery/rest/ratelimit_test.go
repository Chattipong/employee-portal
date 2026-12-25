package rest

import (
	"testing"
	"time"
)

func TestRateLimiter(t *testing.T) {
	now := time.Date(2026, 12, 25, 8, 0, 0, 0, time.UTC)
	l := newRateLimiter(func() time.Time { return now })
	for i := range passwordBurst {
		if !l.allow("a") {
			t.Fatalf("attempt %d must pass", i+1)
		}
	}
	if l.allow("a") {
		t.Fatal("the attempt after the burst must be refused")
	}
	if !l.allow("b") {
		t.Fatal("another client is counted separately")
	}
	now = now.Add(passwordRefill)
	if !l.allow("a") || l.allow("a") {
		t.Fatal("one attempt comes back per refill")
	}
	now = now.Add(time.Hour)
	l.allow("c")
	if len(l.buckets) != 1 {
		t.Fatalf("idle clients must be forgotten: %d", len(l.buckets))
	}
}
