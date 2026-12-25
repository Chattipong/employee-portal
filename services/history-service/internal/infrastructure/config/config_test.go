package config

import "testing"

func base(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "a-long-enough-secret-value")
	t.Setenv("HISTORY_RETENTION_DAYS", "")
	t.Setenv("KAFKA_BROKERS", "")
}

func TestLoadDefaults(t *testing.T) {
	base(t)
	c, err := Load()
	if err != nil || c.Port != "8084" || c.RetentionDays != 7 || c.KafkaTopic != "employee.profile.updated" || c.KafkaGroupID != "history-service" || c.KafkaBrokers != "" {
		t.Fatalf("%+v %v", c, err)
	}
}

func TestLoadRetentionDays(t *testing.T) {
	base(t)
	t.Setenv("HISTORY_RETENTION_DAYS", "30")
	if c, err := Load(); err != nil || c.RetentionDays != 30 {
		t.Fatalf("30 is valid: %+v %v", c, err)
	}
	for _, bad := range []string{"0", "-7", "366", "abc"} {
		t.Setenv("HISTORY_RETENTION_DAYS", bad)
		if _, err := Load(); err == nil {
			t.Errorf("HISTORY_RETENTION_DAYS=%s must fail", bad)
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
