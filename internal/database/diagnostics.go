package database

import (
	"context"
	"crypto/tls"
	"crypto/x509"
	"errors"
	"log/slog"
	"net"
	"syscall"

	"github.com/jackc/pgx/v5/pgconn"
)

// ErrorAttributes classifies a database failure for operator logs without copying
// error messages, connection settings, SQL, or server-provided detail. It performs
// no I/O; callers retain responsibility for logging and the original error chain.
func ErrorAttributes(err error) []slog.Attr {
	if err == nil {
		return nil
	}

	attrs := []slog.Attr{slog.String("error_kind", errorKind(err))}
	var postgresError *pgconn.PgError
	if errors.As(err, &postgresError) && validSQLState(postgresError.Code) {
		attrs = append(attrs, slog.String("sqlstate", postgresError.Code))
	}
	return attrs
}

func errorKind(err error) string {
	var configError *pgconn.ParseConfigError
	var postgresError *pgconn.PgError
	var dnsError *net.DNSError
	var networkError net.Error
	var tlsError *tls.CertificateVerificationError
	var unknownAuthority x509.UnknownAuthorityError
	var invalidCertificate x509.CertificateInvalidError
	var hostnameError x509.HostnameError

	switch {
	case errors.As(err, &configError):
		return "invalid_configuration"
	case errors.Is(err, context.Canceled):
		return "canceled"
	case errors.Is(err, context.DeadlineExceeded):
		return "timeout"
	case errors.As(err, &postgresError):
		return "postgres"
	case errors.As(err, &networkError) && networkError.Timeout():
		return "timeout"
	case errors.As(err, &dnsError):
		return "dns"
	case errors.Is(err, syscall.ECONNREFUSED):
		return "connection_refused"
	case errors.As(err, &tlsError), errors.As(err, &unknownAuthority),
		errors.As(err, &invalidCertificate), errors.As(err, &hostnameError):
		return "tls_certificate"
	case errors.As(err, &networkError):
		return "network"
	default:
		return "unknown"
	}
}

func validSQLState(code string) bool {
	if len(code) != 5 {
		return false
	}
	for _, char := range code {
		if (char < '0' || char > '9') && (char < 'A' || char > 'Z') {
			return false
		}
	}
	return true
}
