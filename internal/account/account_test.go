package account

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"yomi/internal/database"
	"yomi/internal/database/dbsql"
	"yomi/internal/testdb"

	"github.com/jackc/pgx/v5/pgxpool"
)

func TestCredentialValidation(t *testing.T) {
	for _, password := range []string{"", "short", strings.Repeat("a", 73)} {
		if ValidatePassword(password) == nil {
			t.Errorf("accepted password of %d bytes", len(password))
		}
	}
	for _, password := range []string{strings.Repeat("a", 12), strings.Repeat("a", 72), strings.Repeat("語", 4)} {
		if err := ValidatePassword(password); err != nil {
			t.Error(err)
		}
	}
	for _, zone := range []string{"", "Local", "../UTC", "imaginary/timezone"} {
		if ValidateTimezone(zone) == nil {
			t.Errorf("accepted timezone %q", zone)
		}
	}
	for _, zone := range []string{"UTC", "Asia/Tokyo", "America/New_York"} {
		if err := ValidateTimezone(zone); err != nil {
			t.Errorf("rejected timezone %q", zone)
		}
	}
	for _, login := range []string{"", " reader", "reader\n", strings.Repeat("a", 101)} {
		if ValidateLogin(login) == nil {
			t.Errorf("accepted login %q", login)
		}
	}
}

func TestRecoveryRollbackAndSoleAccountConstraint(t *testing.T) {
	s, pool := newServiceFixture(t)
	if err := s.RecoverPassword(t.Context(), "a valid recovery password"); err == nil {
		t.Fatal("recovery must not bootstrap an account")
	}
	const password = "original testing password"
	if err := s.Setup(t.Context(), "reader", password, "Asia/Tokyo"); err != nil {
		t.Fatal(err)
	}
	if _, err := pool.Exec(t.Context(), `INSERT INTO yomi.account (id, login, password_hash, timezone)
		VALUES (2, 'other', 'unused', 'UTC')`); err == nil {
		t.Fatal("database accepted a second account identity")
	}
	session, err := s.Login(t.Context(), "reader", password)
	if err != nil {
		t.Fatal(err)
	}
	// Make the second write fail: password replacement must roll back with it.
	_, err = pool.Exec(t.Context(), `CREATE FUNCTION yomi.reject_revocation() RETURNS trigger
		LANGUAGE plpgsql AS $$ BEGIN RAISE EXCEPTION 'test rejection'; END $$;
		CREATE TRIGGER reject_revocation BEFORE UPDATE ON yomi.session
		FOR EACH ROW EXECUTE FUNCTION yomi.reject_revocation()`)
	if err != nil {
		t.Fatal(err)
	}
	if err := s.RecoverPassword(t.Context(), "replacement testing password"); err == nil {
		t.Fatal("expected failed recovery")
	}
	if _, err := s.Authenticate(t.Context(), session.Token); err != nil {
		t.Fatalf("failed recovery revoked existing session: %v", err)
	}
	if _, err := s.Login(t.Context(), "reader", password); err != nil {
		t.Fatalf("failed recovery changed password: %v", err)
	}
	if _, err := pool.Exec(t.Context(), "DROP TRIGGER reject_revocation ON yomi.session"); err != nil {
		t.Fatal(err)
	}
	if err := s.RecoverPassword(t.Context(), "replacement testing password"); err != nil {
		t.Fatal(err)
	}
	if _, err := s.Authenticate(t.Context(), session.Token); !errors.Is(err, ErrUnauthorized) {
		t.Fatalf("successful recovery did not revoke session: %v", err)
	}
}

func TestLoginRejectsPasswordChangedBeforeSessionCommit(t *testing.T) {
	s, pool := newServiceFixture(t)
	const password = "original testing password"
	if err := s.Setup(t.Context(), "reader", password, "UTC"); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 15*time.Second)
	defer cancel()
	tx, err := pool.Begin(ctx)
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback(ctx)
	q := dbsql.New(tx)
	if _, err := q.LockAccount(ctx); err != nil {
		t.Fatal(err)
	}
	result := make(chan error, 1)
	go func() {
		_, err := s.Login(ctx, "reader", password)
		result <- err
	}()
	// Observe the actual blocked row lock after password verification; do not
	// guess how long bcrypt takes on the current machine.
	waitForLoginLock(t, ctx, pool)
	hash, err := hashPassword("replacement testing password")
	if err != nil {
		t.Fatal(err)
	}
	if err := q.SetPassword(ctx, hash); err != nil {
		t.Fatal(err)
	}
	if err := tx.Commit(ctx); err != nil {
		t.Fatal(err)
	}
	select {
	case err := <-result:
		if !errors.Is(err, ErrUnauthorized) {
			t.Fatalf("stale login result=%v", err)
		}
	case <-ctx.Done():
		t.Fatal("login did not finish")
	}
	var sessions int
	if err := pool.QueryRow(ctx, "SELECT count(*) FROM yomi.session").Scan(&sessions); err != nil || sessions != 0 {
		t.Fatal("stale login created a session")
	}
}

func TestLoginBudgetIsAtomic(t *testing.T) {
	s, _ := newServiceFixture(t)
	const callers = 20
	results := make(chan error, callers)
	for range callers {
		go func() { results <- s.TakeLoginAttempt(t.Context()) }()
	}
	allowed := 0
	for range callers {
		if err := <-results; err == nil {
			allowed++
		} else if !errors.Is(err, ErrRateLimited) {
			t.Errorf("unexpected limit failure: %v", err)
		}
	}
	if allowed != 10 {
		t.Fatalf("allowed %d simultaneous attempts, want 10", allowed)
	}
}

func newServiceFixture(t *testing.T) (*Service, *pgxpool.Pool) {
	t.Helper()
	url := testdb.New(t)
	if err := database.Migrate(t.Context(), url, "up"); err != nil {
		t.Fatal(err)
	}
	pool, err := database.Open(t.Context(), url, 3*time.Second)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(pool.Close)
	return New(pool, time.Now), pool
}

func waitForLoginLock(t *testing.T, ctx context.Context, pool *pgxpool.Pool) {
	t.Helper()
	ticker := time.NewTicker(10 * time.Millisecond)
	defer ticker.Stop()
	for {
		var blocked bool
		err := pool.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM pg_stat_activity
			WHERE datname = current_database() AND wait_event_type = 'Lock'
			AND query LIKE '-- name: LockAccount%')`).Scan(&blocked)
		if err != nil {
			t.Fatal(err)
		}
		if blocked {
			return
		}
		select {
		case <-ticker.C:
		case <-ctx.Done():
			t.Fatal("login never reached account lock")
		}
	}
}
