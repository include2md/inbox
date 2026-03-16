package config

import (
	"os"
	"testing"
)

func TestLoad_WithEnvOverrides(t *testing.T) {
	t.Setenv("INBOX_NATS_URL", "nats://localhost:4222")
	t.Setenv("INBOX_MONGO_URI", "mongodb://localhost:27017")
	t.Setenv("INBOX_MONGO_DB", "inbox")
	t.Setenv("INBOX_REDIS_ADDR", "localhost:6379")
	t.Setenv("INBOX_NAMESPACE", "TW.XX")

	cfg := Load()

	if cfg.NATSURL != "nats://localhost:4222" {
		t.Fatalf("unexpected NATSURL: %s", cfg.NATSURL)
	}
	if cfg.MongoURI != "mongodb://localhost:27017" {
		t.Fatalf("unexpected MongoURI: %s", cfg.MongoURI)
	}
	if cfg.MongoDB != "inbox" {
		t.Fatalf("unexpected MongoDB: %s", cfg.MongoDB)
	}
	if cfg.RedisAddr != "localhost:6379" {
		t.Fatalf("unexpected RedisAddr: %s", cfg.RedisAddr)
	}
	if cfg.Namespace != "TW.XX" {
		t.Fatalf("unexpected Namespace: %s", cfg.Namespace)
	}
}

func TestLoad_Defaults(t *testing.T) {
	for _, k := range []string{"INBOX_NATS_URL", "INBOX_MONGO_URI", "INBOX_MONGO_DB", "INBOX_REDIS_ADDR", "INBOX_NAMESPACE"} {
		_ = os.Unsetenv(k)
	}

	cfg := Load()

	if cfg.NATSURL == "" || cfg.MongoURI == "" || cfg.MongoDB == "" || cfg.RedisAddr == "" || cfg.Namespace == "" {
		t.Fatalf("expected non-empty defaults: %#v", cfg)
	}
}
