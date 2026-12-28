package config

import (
	"errors"
	"fmt"
	"log/slog"
	"net"
	"net/url"
	"strconv"
	"time"
)

// Config contains validated operator settings. DatabaseURL must never be logged.
type Config struct {
	HTTPAddr        string
	DatabaseURL     string
	LogLevel        slog.Level
	DatabaseTimeout time.Duration
	ShutdownTimeout time.Duration
	PublicOrigin    string
	SetupToken      string
}

// Parse validates an explicit environment snapshot without including its values in errors.
func Parse(env map[string]string) (Config, error) {
	cfg := Config{
		HTTPAddr:        ":8080",
		DatabaseURL:     env["DATABASE_URL"],
		LogLevel:        slog.LevelInfo,
		DatabaseTimeout: 3 * time.Second,
		ShutdownTimeout: 10 * time.Second,
		PublicOrigin:    "http://localhost:8080",
		SetupToken:      env["SETUP_TOKEN"],
	}

	if value, ok := env["HTTP_ADDR"]; ok {
		cfg.HTTPAddr = value
	}
	if err := validateHTTPAddr(cfg.HTTPAddr); err != nil {
		return Config{}, err
	}
	if err := validateDatabaseURL(cfg.DatabaseURL); err != nil {
		return Config{}, err
	}
	if value, ok := env["PUBLIC_ORIGIN"]; ok {
		cfg.PublicOrigin = value
	}
	if err := validatePublicOrigin(cfg.PublicOrigin); err != nil {
		return Config{}, err
	}
	if cfg.SetupToken != "" && (len(cfg.SetupToken) < 32 || len(cfg.SetupToken) > 256) {
		return Config{}, errors.New("SETUP_TOKEN must contain 32–256 bytes, or be empty to disable setup")
	}

	if value, ok := env["LOG_LEVEL"]; ok {
		level, err := parseLogLevel(value)
		if err != nil {
			return Config{}, err
		}
		cfg.LogLevel = level
	}

	if err := overrideTimeout(env, "DATABASE_TIMEOUT", &cfg.DatabaseTimeout); err != nil {
		return Config{}, err
	}
	if err := overrideTimeout(env, "SHUTDOWN_TIMEOUT", &cfg.ShutdownTimeout); err != nil {
		return Config{}, err
	}

	return cfg, nil
}

func validatePublicOrigin(raw string) error {
	u, err := url.Parse(raw)
	if err != nil || u.Hostname() == "" || (u.Scheme != "http" && u.Scheme != "https") ||
		u.User != nil || u.Path != "" || u.RawQuery != "" || u.ForceQuery || u.Fragment != "" || u.Opaque != "" {
		return errors.New("PUBLIC_ORIGIN must be an http(s) origin without credentials, path, query, or fragment")
	}
	return nil
}

func validateHTTPAddr(addr string) error {
	host, port, err := net.SplitHostPort(addr)
	if err != nil {
		return errors.New("HTTP_ADDR must be a host:port address (default :8080)")
	}
	if host != "" && host != "localhost" && net.ParseIP(host) == nil {
		return errors.New("HTTP_ADDR host must be an IP address or localhost")
	}

	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return errors.New("HTTP_ADDR port must be between 1 and 65535")
	}
	return nil
}

func validateDatabaseURL(raw string) error {
	invalid := errors.New("DATABASE_URL must be a postgres:// or postgresql:// URL with a host and database name")

	u, err := url.Parse(raw)
	if err != nil {
		// The parse error is dropped on purpose: it may contain credentials.
		return invalid
	}

	validScheme := u.Scheme == "postgres" || u.Scheme == "postgresql"
	hasDatabase := u.Path != "" && u.Path != "/"
	if !validScheme || u.Hostname() == "" || !hasDatabase || u.Fragment != "" {
		return invalid
	}
	return nil
}

func parseLogLevel(value string) (slog.Level, error) {
	switch value {
	case "debug":
		return slog.LevelDebug, nil
	case "info":
		return slog.LevelInfo, nil
	case "warn":
		return slog.LevelWarn, nil
	case "error":
		return slog.LevelError, nil
	default:
		return 0, errors.New("LOG_LEVEL must be debug, info, warn, or error")
	}
}

// overrideTimeout replaces target only when key is present in env.
func overrideTimeout(env map[string]string, key string, target *time.Duration) error {
	value, ok := env[key]
	if !ok {
		return nil
	}

	duration, err := time.ParseDuration(value)
	if err != nil || duration <= 0 || duration > time.Minute {
		return fmt.Errorf("%s must be a positive Go duration no greater than 1m (for example 3s)", key)
	}

	*target = duration
	return nil
}
