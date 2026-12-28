// Package account owns the sole account, password verification, and session lifecycle.
package account

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"
	"time"
	_ "time/tzdata" // Include IANA timezone data in the minimal runtime image.
	"unicode"
	"unicode/utf8"

	"yomi/internal/database/dbsql"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
	"github.com/jackc/pgx/v5/pgxpool"
	"golang.org/x/crypto/bcrypt"
)

const (
	SessionLifetime = 30 * 24 * time.Hour
	LoginWindow     = 5 * time.Minute
	passwordCost    = 12
)

var (
	ErrSetupClosed  = errors.New("account setup is closed")
	ErrUnauthorized = errors.New("invalid credentials or session")
	ErrRateLimited  = errors.New("login attempt budget exhausted")
)

type Profile struct {
	Login    string `json:"login"`
	Timezone string `json:"timezone"`
}

type Session struct {
	Token     string
	ExpiresAt time.Time
	Profile   Profile
}

// Service shares the caller-owned pool. now must be safe for concurrent calls.
type Service struct {
	pool    *pgxpool.Pool
	queries *dbsql.Queries
	now     func() time.Time
}

func New(pool *pgxpool.Pool, now func() time.Time) *Service {
	return &Service{pool: pool, queries: dbsql.New(pool), now: now}
}

func ValidatePassword(password string) error {
	if len(password) < 12 || len(password) > 72 || !utf8.ValidString(password) {
		return errors.New("password must contain 12–72 UTF-8 bytes")
	}
	return nil
}

func ValidateTimezone(zone string) error {
	if zone == "" || zone == "Local" || len(zone) > 100 {
		return errors.New("timezone must be an IANA timezone name")
	}
	if _, err := time.LoadLocation(zone); err != nil {
		return errors.New("timezone must be an IANA timezone name")
	}
	return nil
}

func ValidateLogin(login string) error {
	if login == "" || len(login) > 100 || strings.TrimSpace(login) != login || strings.ContainsFunc(login, unicode.IsControl) {
		return errors.New("login must contain 1–100 bytes without outer whitespace or control characters")
	}
	return nil
}

func (s *Service) SetupClosed(ctx context.Context) (bool, error) {
	return s.queries.AccountExists(ctx)
}

func (s *Service) Setup(ctx context.Context, login, password, zone string) error {
	if err := ValidateLogin(login); err != nil {
		return err
	}
	if err := ValidateTimezone(zone); err != nil {
		return err
	}
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}

	// The fixed primary key is the invariant, not an earlier existence check.
	count, err := s.queries.CreateAccount(ctx, dbsql.CreateAccountParams{
		Login:        login,
		PasswordHash: hash,
		Timezone:     zone,
	})
	if err != nil {
		return fmt.Errorf("create sole account: %w", err)
	}
	if count == 0 {
		return ErrSetupClosed
	}
	return nil
}

// TakeLoginAttempt atomically consumes the shared persistent budget before hashing.
// Successful attempts also count; source/proxy headers cannot bypass this limit.
func (s *Service) TakeLoginAttempt(ctx context.Context) error {
	now := s.now()
	_, err := s.queries.TakeLoginAttempt(ctx, dbsql.TakeLoginAttemptParams{
		Now:          timestamp(now),
		WindowCutoff: timestamp(now.Add(-LoginWindow)),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrRateLimited
	}
	if err != nil {
		return fmt.Errorf("consume login attempt: %w", err)
	}
	return nil
}

func (s *Service) Login(ctx context.Context, login, password string) (Session, error) {
	verified, err := s.verifyCredentials(ctx, login, password)
	if err != nil {
		return Session{}, err
	}
	return s.openSession(ctx, verified)
}

func (s *Service) Authenticate(ctx context.Context, token string) (Profile, error) {
	decoded, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(decoded) != 32 || base64.RawURLEncoding.EncodeToString(decoded) != token {
		return Profile{}, ErrUnauthorized
	}
	a, err := s.queries.AuthenticateSession(ctx, dbsql.AuthenticateSessionParams{
		TokenHash: tokenHash(token),
		ExpiresAt: timestamp(s.now()),
	})
	if errors.Is(err, pgx.ErrNoRows) {
		return Profile{}, ErrUnauthorized
	}
	if err != nil {
		return Profile{}, fmt.Errorf("authenticate session: %w", err)
	}
	return profile(a), nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if err := s.queries.RevokeSession(ctx, dbsql.RevokeSessionParams{
		TokenHash: tokenHash(token),
		RevokedAt: timestamp(s.now()),
	}); err != nil {
		return fmt.Errorf("revoke session: %w", err)
	}
	return nil
}

func (s *Service) SetTimezone(ctx context.Context, zone string) (Profile, error) {
	if err := ValidateTimezone(zone); err != nil {
		return Profile{}, err
	}
	a, err := s.queries.SetTimezone(ctx, zone)
	if err != nil {
		return Profile{}, fmt.Errorf("save timezone: %w", err)
	}
	return profile(a), nil
}

// RecoverPassword atomically replaces the password and revokes every session.
// It never creates an account or changes its identity or preferences.
func (s *Service) RecoverPassword(ctx context.Context, password string) error {
	hash, err := hashPassword(password)
	if err != nil {
		return err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return fmt.Errorf("begin password recovery: %w", err)
	}
	defer tx.Rollback(ctx)
	q := s.queries.WithTx(tx)
	if _, err := q.LockAccount(ctx); err != nil {
		return fmt.Errorf("lock recovery account (setup must be complete): %w", err)
	}
	if err := q.SetPassword(ctx, hash); err != nil {
		return fmt.Errorf("replace password: %w", err)
	}
	if err := q.RevokeAllSessions(ctx, timestamp(s.now())); err != nil {
		return fmt.Errorf("revoke recovered account sessions: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return fmt.Errorf("commit password recovery: %w", err)
	}
	return nil
}

// verifyCredentials runs bcrypt outside any transaction.
func (s *Service) verifyCredentials(ctx context.Context, login, password string) (dbsql.YomiAccount, error) {
	var none dbsql.YomiAccount
	if ValidatePassword(password) != nil || ValidateLogin(login) != nil {
		return none, ErrUnauthorized
	}
	a, err := s.queries.GetAccount(ctx)
	if errors.Is(err, pgx.ErrNoRows) {
		return none, ErrUnauthorized
	}
	if err != nil {
		return none, fmt.Errorf("load login account: %w", err)
	}
	// Verify even for an incorrect login; never disclose which credential failed.
	passwordErr := bcrypt.CompareHashAndPassword([]byte(a.PasswordHash), []byte(password))
	if passwordErr != nil || a.Login != login {
		return none, ErrUnauthorized
	}
	return a, nil
}

// openSession stores a session unless the password changed after verification.
func (s *Service) openSession(ctx context.Context, verified dbsql.YomiAccount) (Session, error) {
	session, err := newSession(profile(verified), s.now())
	if err != nil {
		return Session{}, err
	}
	tx, err := s.pool.Begin(ctx)
	if err != nil {
		return Session{}, fmt.Errorf("begin login: %w", err)
	}
	defer tx.Rollback(ctx)

	q := s.queries.WithTx(tx)
	current, err := q.LockAccount(ctx)
	if err != nil {
		return Session{}, fmt.Errorf("lock login account: %w", err)
	}
	// Recovery may have completed while bcrypt ran outside the transaction.
	if current.PasswordHash != verified.PasswordHash {
		return Session{}, ErrUnauthorized
	}
	session.Profile = profile(current)

	if err := q.CreateSession(ctx, dbsql.CreateSessionParams{
		TokenHash: tokenHash(session.Token),
		ExpiresAt: timestamp(session.ExpiresAt),
	}); err != nil {
		return Session{}, fmt.Errorf("create session: %w", err)
	}
	if err := tx.Commit(ctx); err != nil {
		return Session{}, fmt.Errorf("commit login: %w", err)
	}
	return session, nil
}

func hashPassword(password string) (string, error) {
	if err := ValidatePassword(password); err != nil {
		return "", err
	}
	hash, err := bcrypt.GenerateFromPassword([]byte(password), passwordCost)
	if err != nil {
		return "", fmt.Errorf("hash password: %w", err)
	}
	return string(hash), nil
}

func newSession(p Profile, now time.Time) (Session, error) {
	var token [32]byte
	if _, err := rand.Read(token[:]); err != nil {
		return Session{}, fmt.Errorf("generate session token: %w", err)
	}
	return Session{
		Token:     base64.RawURLEncoding.EncodeToString(token[:]),
		ExpiresAt: now.Add(SessionLifetime),
		Profile:   p,
	}, nil
}

func tokenHash(token string) []byte {
	hash := sha256.Sum256([]byte(token))
	return hash[:]
}

// CSRFToken derives a separate token from the unpersisted session secret. Only
// same-origin authenticated responses expose it; the cookie stays HttpOnly.
func CSRFToken(token string) string {
	hash := sha256.Sum256([]byte("yomi-csrf:" + token))
	return base64.RawURLEncoding.EncodeToString(hash[:])
}

func timestamp(t time.Time) pgtype.Timestamptz {
	return pgtype.Timestamptz{Time: t, Valid: true}
}

func profile(a dbsql.YomiAccount) Profile {
	return Profile{Login: a.Login, Timezone: a.Timezone}
}
