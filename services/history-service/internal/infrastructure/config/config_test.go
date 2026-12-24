package config

import "testing"

func base(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "a-long-enough-secret-value")
	t.Setenv("HISTORY_DEFAULT_DAYS", "")
	t.Setenv("KAFKA_BROKERS", "")
}

func TestLoadDefaults(t *testing.T) {
	base(t)
	c, err := Load()
	if err != nil || c.Port != "8084" || c.DefaultDays != 7 || c.KafkaTopic != "employee.profile.updated" || c.KafkaGroupID != "history-service" || c.KafkaBrokers != "" {
		t.Fatalf("%+v %v", c, err)
	}
}

func TestLoadDefaultDays(t *testing.T) {
	base(t)
	t.Setenv("HISTORY_DEFAULT_DAYS", "30")
	if c, err := Load(); err != nil || c.DefaultDays != 30 {
		t.Fatalf("30 is allowed: %+v %v", c, err)
	}
	for _, bad := range []string{"5", "0", "-7", "abc"} {
		t.Setenv("HISTORY_DEFAULT_DAYS", bad)
		if _, err := Load(); err == nil {
			t.Errorf("HISTORY_DEFAULT_DAYS=%s must fail", bad)
		}
	}
}

func TestLoadRequired(t *testing.T) {
	base(t)
	t.Setenv("JWT_SECRET", "short")
	if _, err := Load(); err == nil {
		t.Fatal("short secret must fail")
	}
	base(t)
	t.Setenv("DATABASE_URL", "")
	if _, err := Load(); err == nil {
		t.Fatal("missing database url must fail")
	}
}
