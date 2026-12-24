package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "a-long-enough-secret-value")
	t.Setenv("JWT_EXPIRES_MINUTES", "15")
	t.Setenv("ALLOWED_ORIGINS", "http://a.test, http://b.test")
	c, err := Load()
	if err != nil {
		t.Fatal(err)
	}
	if c.JWTTTL.Minutes() != 15 || len(c.AllowedOrigins) != 2 || c.Port != "8081" {
		t.Fatalf("unexpected config: %+v", c)
	}
}

func TestLoadValidation(t *testing.T) {
	cases := map[string]map[string]string{
		"missing db":       {"JWT_SECRET": "a-long-enough-secret-value"},
		"short secret":     {"DATABASE_URL": "postgres://x", "JWT_SECRET": "short"},
		"bad ttl":          {"DATABASE_URL": "postgres://x", "JWT_SECRET": "a-long-enough-secret-value", "JWT_EXPIRES_MINUTES": "abc"},
		"non-positive ttl": {"DATABASE_URL": "postgres://x", "JWT_SECRET": "a-long-enough-secret-value", "JWT_EXPIRES_MINUTES": "0"},
	}
	for name, env := range cases {
		t.Run(name, func(t *testing.T) {
			for _, k := range []string{"DATABASE_URL", "JWT_SECRET", "JWT_EXPIRES_MINUTES"} {
				t.Setenv(k, "")
			}
			for k, v := range env {
				t.Setenv(k, v)
			}
			if _, err := Load(); err == nil {
				t.Fatal("expected error")
			}
		})
	}
}
