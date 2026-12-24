package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "a-long-enough-secret-value")
	t.Setenv("PORT", "")
	c, err := Load()
	if err != nil || c.Port != "8083" {
		t.Fatalf("%+v %v", c, err)
	}
	t.Setenv("JWT_SECRET", "short")
	if _, err := Load(); err == nil {
		t.Fatal("short secret must fail")
	}
	t.Setenv("JWT_SECRET", "a-long-enough-secret-value")
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("missing database url must fail")
	}
}
