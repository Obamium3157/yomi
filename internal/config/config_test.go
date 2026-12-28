package config

import (
	"log/slog"
	"strings"
	"testing"
	"time"
)

func TestParseDefaultsAndOverrides(t *testing.T) {
	cfg, err := Parse(map[string]string{"DATABASE_URL": "postgres://localhost/yomi"})
	if err != nil {
		t.Fatal(err)
	}
	assertConfig(t, cfg, Config{
		HTTPAddr:        ":8080",
		DatabaseURL:     "postgres://localhost/yomi",
		LogLevel:        slog.LevelInfo,
		DatabaseTimeout: 3 * time.Second,
		ShutdownTimeout: 10 * time.Second,
	})

	cfg, err = Parse(map[string]string{
		"DATABASE_URL":     "postgresql://localhost/yomi",
		"HTTP_ADDR":        "127.0.0.1:9000",
		"DATABASE_TIMEOUT": "500ms",
		"SHUTDOWN_TIMEOUT": "1m",
		"LOG_LEVEL":        "debug",
	})
	if err != nil {
		t.Fatal(err)
	}
	assertConfig(t, cfg, Config{
		HTTPAddr:        "127.0.0.1:9000",
		DatabaseURL:     "postgresql://localhost/yomi",
		LogLevel:        slog.LevelDebug,
		DatabaseTimeout: 500 * time.Millisecond,
		ShutdownTimeout: time.Minute,
	})
}

func TestParseRejectsInvalidSettingsWithoutEchoingValues(t *testing.T) {
	for _, test := range []struct{ key, value string }{
		{"DATABASE_URL", ""},
		{"DATABASE_URL", "postgres://user:secret-marker@%/db"},
		{"DATABASE_URL", "https://secret-marker/db"},
		{"DATABASE_URL", "postgres://localhost/"},
		{"DATABASE_URL", "postgres:///yomi"},
		{"DATABASE_URL", "postgres://localhost"},
		{"DATABASE_URL", "postgres://localhost/yomi#secret-marker"},
		{"HTTP_ADDR", ""},
		{"HTTP_ADDR", "secret-marker"},
		{"HTTP_ADDR", "example.com:8080"},
		{"HTTP_ADDR", "localhost:abc"},
		{"HTTP_ADDR", ":0"},
		{"HTTP_ADDR", ":65536"},
		{"LOG_LEVEL", "secret-marker"},
		{"LOG_LEVEL", ""},
		{"DATABASE_TIMEOUT", ""},
		{"DATABASE_TIMEOUT", "secret-marker"},
		{"DATABASE_TIMEOUT", "0s"},
		{"DATABASE_TIMEOUT", "-1s"},
		{"DATABASE_TIMEOUT", "61s"},
		{"SHUTDOWN_TIMEOUT", ""},
		{"SHUTDOWN_TIMEOUT", "secret-marker"},
		{"SHUTDOWN_TIMEOUT", "0s"},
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

func TestParseAcceptsAddressBoundaries(t *testing.T) {
	for _, addr := range []string{":1", ":65535", "localhost:8080", "127.0.0.1:8080", "[::1]:8080", "[::]:8080"} {
		t.Run(addr, func(t *testing.T) {
			cfg, err := Parse(map[string]string{
				"DATABASE_URL": "postgres://localhost/yomi",
				"HTTP_ADDR":    addr,
			})
			if err != nil || cfg.HTTPAddr != addr {
				t.Fatalf("valid HTTP address rejected or changed: %v", err)
			}
		})
	}
}

func TestParseAcceptsTimeoutBoundaries(t *testing.T) {
	for _, key := range []string{"DATABASE_TIMEOUT", "SHUTDOWN_TIMEOUT"} {
		for _, value := range []string{"1ns", "1m"} {
			t.Run(key+"/"+value, func(t *testing.T) {
				env := map[string]string{"DATABASE_URL": "postgres://localhost/yomi", key: value}
				cfg, err := Parse(env)
				if err != nil {
					t.Fatal(err)
				}
				got := cfg.DatabaseTimeout
				if key == "SHUTDOWN_TIMEOUT" {
					got = cfg.ShutdownTimeout
				}
				want, err := time.ParseDuration(value)
				if err != nil || got != want {
					t.Fatalf("timeout=%s, want %s", got, value)
				}
			})
		}
	}
}

func TestParseAcceptsLogLevels(t *testing.T) {
	for value, want := range map[string]slog.Level{
		"debug": slog.LevelDebug,
		"info":  slog.LevelInfo,
		"warn":  slog.LevelWarn,
		"error": slog.LevelError,
	} {
		t.Run(value, func(t *testing.T) {
			cfg, err := Parse(map[string]string{"DATABASE_URL": "postgres://localhost/yomi", "LOG_LEVEL": value})
			if err != nil || cfg.LogLevel != want {
				t.Fatalf("log level=%s, want %s, err=%v", cfg.LogLevel, want, err)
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
	if err != nil {
		t.Fatal(err)
	}
	assertConfig(t, cfg, Config{
		HTTPAddr:        "localhost:8090",
		DatabaseURL:     "postgres://localhost/yomi",
		LogLevel:        slog.LevelWarn,
		DatabaseTimeout: 2 * time.Second,
		ShutdownTimeout: 4 * time.Second,
	})
}

func assertConfig(t *testing.T, got, want Config) {
	t.Helper()
	if got.HTTPAddr != want.HTTPAddr {
		t.Errorf("HTTP address=%q, want %q", got.HTTPAddr, want.HTTPAddr)
	}
	if got.DatabaseURL != want.DatabaseURL {
		t.Error("database URL was not preserved")
	}
	if got.LogLevel != want.LogLevel {
		t.Errorf("log level=%s, want %s", got.LogLevel, want.LogLevel)
	}
	if got.DatabaseTimeout != want.DatabaseTimeout {
		t.Errorf("database timeout=%s, want %s", got.DatabaseTimeout, want.DatabaseTimeout)
	}
	if got.ShutdownTimeout != want.ShutdownTimeout {
		t.Errorf("shutdown timeout=%s, want %s", got.ShutdownTimeout, want.ShutdownTimeout)
	}
}
