package config

import (
	"strings"
	"testing"
	"time"
)

func TestParseDefaultsAndOverrides(t *testing.T) {
	cfg, err := Parse(map[string]string{"DATABASE_URL": "postgres://localhost/yomi"})
	if err != nil {
		t.Fatal(err)
	}
	if cfg.HTTPAddr != ":8080" || cfg.DatabaseTimeout != 3*time.Second || cfg.ShutdownTimeout != 10*time.Second {
		t.Fatalf("unexpected non-secret defaults: address=%s db_timeout=%s shutdown=%s", cfg.HTTPAddr, cfg.DatabaseTimeout, cfg.ShutdownTimeout)
	}
	cfg, err = Parse(map[string]string{
		"DATABASE_URL":     "postgresql://localhost/yomi",
		"HTTP_ADDR":        "127.0.0.1:9000",
		"DATABASE_TIMEOUT": "500ms",
		"SHUTDOWN_TIMEOUT": "1m",
		"LOG_LEVEL":        "debug",
	})
	if err != nil || cfg.HTTPAddr != "127.0.0.1:9000" || cfg.DatabaseTimeout != 500*time.Millisecond || cfg.ShutdownTimeout != time.Minute || cfg.LogLevel.String() != "DEBUG" {
		t.Fatalf("overrides not applied, err=%v", err)
	}
}

func TestParseRejectsInvalidSettingsWithoutEchoingValues(t *testing.T) {
	for _, test := range []struct{ key, value string }{
		{"DATABASE_URL", ""},
		{"DATABASE_URL", "postgres://user:secret-marker@%/db"},
		{"DATABASE_URL", "https://secret-marker/db"},
		{"DATABASE_URL", "postgres://localhost/"},
		{"HTTP_ADDR", "secret-marker"},
		{"HTTP_ADDR", ":0"},
		{"HTTP_ADDR", ":65536"},
		{"LOG_LEVEL", "secret-marker"},
		{"DATABASE_TIMEOUT", "secret-marker"},
		{"DATABASE_TIMEOUT", "0s"},
		{"SHUTDOWN_TIMEOUT", "-1s"},
		{"SHUTDOWN_TIMEOUT", "61s"},
	} {
		t.Run(test.key+"/"+test.value, func(t *testing.T) {
			env := map[string]string{"DATABASE_URL": "postgres://localhost/yomi"}
			env[test.key] = test.value
			_, err := Parse(env)
			if err == nil || !strings.Contains(err.Error(), test.key) || strings.Contains(err.Error(), "secret-marker") {
				t.Fatalf("expected actionable redacted error for %s, got %v", test.key, err)
			}
		})
	}
}

func TestLoad(t *testing.T) {
	t.Setenv("DATABASE_URL", "postgres://localhost/yomi")
	t.Setenv("HTTP_ADDR", "localhost:8090")
	t.Setenv("LOG_LEVEL", "warn")
	t.Setenv("DATABASE_TIMEOUT", "2s")
	t.Setenv("SHUTDOWN_TIMEOUT", "4s")
	cfg, err := Load()
	if err != nil || cfg.HTTPAddr != "localhost:8090" || cfg.DatabaseTimeout != 2*time.Second || cfg.ShutdownTimeout != 4*time.Second || cfg.LogLevel.String() != "WARN" {
		t.Fatalf("environment settings not loaded, err=%v", err)
	}
}
