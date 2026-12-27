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
}

// Parse validates an explicit environment snapshot without including its values in errors.
func Parse(env map[string]string) (Config, error) {
	cfg := Config{
		HTTPAddr:        ":8080",
		DatabaseURL:     env["DATABASE_URL"],
		LogLevel:        slog.LevelInfo,
		DatabaseTimeout: 3 * time.Second,
		ShutdownTimeout: 10 * time.Second,
	}
	if value, ok := env["HTTP_ADDR"]; ok {
		cfg.HTTPAddr = value
	}
	host, port, err := net.SplitHostPort(cfg.HTTPAddr)
	if err != nil {
		return Config{}, errors.New("HTTP_ADDR must be a host:port address (default :8080)")
	}
	if host != "" && net.ParseIP(host) == nil && host != "localhost" {
		return Config{}, errors.New("HTTP_ADDR host must be an IP address or localhost")
	}
	number, err := strconv.Atoi(port)
	if err != nil || number < 1 || number > 65535 {
		return Config{}, errors.New("HTTP_ADDR port must be between 1 and 65535")
	}

	u, err := url.Parse(cfg.DatabaseURL)
	if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" || u.Path == "" || u.Path == "/" || u.Fragment != "" {
		return Config{}, errors.New("DATABASE_URL must be a postgres:// or postgresql:// URL with a host and database name")
	}
	if value, ok := env["LOG_LEVEL"]; ok {
		switch value {
		case "debug":
			cfg.LogLevel = slog.LevelDebug
		case "info":
			cfg.LogLevel = slog.LevelInfo
		case "warn":
			cfg.LogLevel = slog.LevelWarn
		case "error":
			cfg.LogLevel = slog.LevelError
		default:
			return Config{}, errors.New("LOG_LEVEL must be debug, info, warn, or error")
		}
	}

	for key, target := range map[string]*time.Duration{
		"DATABASE_TIMEOUT": &cfg.DatabaseTimeout,
		"SHUTDOWN_TIMEOUT": &cfg.ShutdownTimeout,
	} {
		value, ok := env[key]
		if !ok {
			continue
		}
		duration, err := time.ParseDuration(value)
		if err != nil || duration <= 0 || duration > time.Minute {
			return Config{}, fmt.Errorf("%s must be a positive Go duration no greater than 1m (for example 3s)", key)
		}
		*target = duration
	}

	return cfg, nil
}
