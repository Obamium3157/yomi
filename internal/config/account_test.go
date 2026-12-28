package config

import (
	"strings"
	"testing"
)

func TestAccountConfiguration(t *testing.T) {
	for _, origin := range []string{"https://yomi.home.arpa", "http://localhost:8080", "http://127.0.0.1:8080"} {
		cfg, err := Parse(map[string]string{
			"DATABASE_URL":  "postgres://localhost/yomi",
			"PUBLIC_ORIGIN": origin,
			"SETUP_TOKEN":   strings.Repeat("x", 32),
		})
		if err != nil || cfg.PublicOrigin != origin || len(cfg.SetupToken) != 32 {
			t.Fatalf("valid account configuration failed: %v", err)
		}
	}
	for _, origin := range []string{"", "secret-marker", "ftp://secret-marker", "https://secret-marker/", "https://user:secret-marker@host", "https://host?secret-marker", "https://host#secret-marker"} {
		_, err := Parse(map[string]string{"DATABASE_URL": "postgres://localhost/yomi", "PUBLIC_ORIGIN": origin})
		if err == nil || strings.Contains(err.Error(), "secret-marker") {
			t.Fatal("invalid origin accepted or leaked")
		}
	}
	for _, token := range []string{"secret-marker", strings.Repeat("x", 257)} {
		_, err := Parse(map[string]string{"DATABASE_URL": "postgres://localhost/yomi", "SETUP_TOKEN": token})
		if err == nil || strings.Contains(err.Error(), token) {
			t.Fatal("invalid setup token accepted or leaked")
		}
	}
}
