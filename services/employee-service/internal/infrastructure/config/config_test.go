package config

import "testing"

func TestLoad(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "a-long-enough-secret-value")
	t.Setenv("PORT", "")
	c, err := Load()
	if err != nil || c.Port != "8082" {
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

func TestLoadOutboxSettings(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://x")
	t.Setenv("JWT_SECRET", "a-long-enough-secret-value")
	t.Setenv("KAFKA_BROKERS", "")
	c, err := Load()
	if err != nil || c.KafkaBrokers != "" || c.KafkaTopic != "employee.profile.updated" || c.OutboxBatch != 50 || c.OutboxInterval.Milliseconds() != 1000 {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	t.Setenv("OUTBOX_BATCH_SIZE", "0")
	if _, err := Load(); err == nil {
		t.Fatal("batch size 0 must fail")
	}
	t.Setenv("OUTBOX_BATCH_SIZE", "10")
	t.Setenv("OUTBOX_POLL_INTERVAL_MS", "abc")
	if _, err := Load(); err == nil {
		t.Fatal("bad interval must fail")
	}
}
