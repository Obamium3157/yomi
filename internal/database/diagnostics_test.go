package database

import (
	"bytes"
	"context"
	"crypto/tls"
	"crypto/x509"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"net"
	"syscall"
	"testing"

	"github.com/jackc/pgx/v5/pgconn"
)

func TestErrorAttributesPreserveClassificationWithoutSensitiveDetails(t *testing.T) {
	for _, test := range []struct {
		name     string
		err      error
		kind     string
		sqlstate string
	}{
		{
			name: "driver configuration",
			err: pgconn.NewParseConfigError(
				"postgres://user:secret-marker@host/database",
				"secret-marker",
				errors.New("secret-marker"),
			),
			kind: "invalid_configuration",
		},
		{
			name: "cancellation",
			err:  context.Canceled,
			kind: "canceled",
		},
		{
			name: "deadline",
			err:  context.DeadlineExceeded,
			kind: "timeout",
		},
		{
			name: "PostgreSQL permission failure",
			err: &pgconn.PgError{
				Code:    "42501",
				Message: "secret-marker",
				Detail:  "secret-marker",
				Hint:    "secret-marker",
				Where:   "secret-marker",
			},
			kind:     "postgres",
			sqlstate: "42501",
		},
		{
			name: "invalid SQLSTATE length",
			err:  &pgconn.PgError{Code: "secret-marker", Message: "secret-marker"},
			kind: "postgres",
		},
		{
			name: "invalid SQLSTATE characters",
			err:  &pgconn.PgError{Code: "42\n01", Message: "secret-marker"},
			kind: "postgres",
		},
		{
			name: "lowercase SQLSTATE",
			err:  &pgconn.PgError{Code: "abcde", Message: "secret-marker"},
			kind: "postgres",
		},
		{
			name: "DNS timeout",
			err:  &net.DNSError{Name: "secret-marker", Err: "secret-marker", IsTimeout: true},
			kind: "timeout",
		},
		{
			name: "DNS failure",
			err:  &net.DNSError{Name: "secret-marker", Err: "secret-marker"},
			kind: "dns",
		},
		{
			name: "connection refused",
			err:  &net.OpError{Op: "secret-marker", Net: "tcp", Err: syscall.ECONNREFUSED},
			kind: "connection_refused",
		},
		{
			name: "TLS verification",
			err:  &tls.CertificateVerificationError{Err: errors.New("secret-marker")},
			kind: "tls_certificate",
		},
		{
			name: "unknown certificate authority",
			err:  x509.UnknownAuthorityError{},
			kind: "tls_certificate",
		},
		{
			name: "invalid certificate",
			err:  x509.CertificateInvalidError{Detail: "secret-marker"},
			kind: "tls_certificate",
		},
		{
			name: "certificate hostname",
			err:  x509.HostnameError{Host: "secret-marker"},
			kind: "tls_certificate",
		},
		{
			name: "other network failure",
			err:  &net.OpError{Op: "secret-marker", Net: "tcp", Err: errors.New("secret-marker")},
			kind: "network",
		},
		{
			name: "unknown errors are not classified by message",
			err:  errors.New("secret-marker timeout connection refused"),
			kind: "unknown",
		},
	} {
		t.Run(test.name, func(t *testing.T) {
			err := fmt.Errorf("operation secret-marker: %w", test.err)
			var logs bytes.Buffer
			logger := slog.New(slog.NewJSONHandler(&logs, nil))

			logger.LogAttrs(t.Context(), slog.LevelError, "database operation failed", ErrorAttributes(err)...)

			if bytes.Contains(logs.Bytes(), []byte("secret-marker")) {
				t.Fatal("database diagnostics leaked sensitive error fields")
			}
			var entry struct {
				Kind     string `json:"error_kind"`
				SQLState string `json:"sqlstate"`
			}
			if err := json.Unmarshal(logs.Bytes(), &entry); err != nil {
				t.Fatal(err)
			}
			if entry.Kind != test.kind || entry.SQLState != test.sqlstate {
				t.Fatalf("diagnostic=%+v, want kind=%q sqlstate=%q", entry, test.kind, test.sqlstate)
			}
		})
	}
}

func TestErrorAttributesWithoutFailure(t *testing.T) {
	if attrs := ErrorAttributes(nil); len(attrs) != 0 {
		t.Fatalf("successful operation has error attributes: %v", attrs)
	}
}
