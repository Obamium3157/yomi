package httpapi

import (
	"context"
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"net/http/cookiejar"
	"net/http/httptest"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"yomi/internal/account"
	"yomi/internal/database"
	"yomi/internal/database/dbsql"
	"yomi/internal/testdb"

	"github.com/getkin/kin-openapi/openapi3"
	"github.com/jackc/pgx/v5/pgxpool"
)

const (
	testOrigin     = "https://yomi.home.arpa"
	testSetupToken = "test-only-setup-secret-at-least-32-bytes"
	testPassword   = "original password for testing"
)

type accountFixture struct {
	handler  http.Handler
	service  *account.Service
	pool     *pgxpool.Pool
	clock    atomic.Int64
	contract *openapi3.T
}

func TestAccountSetupHTTP(t *testing.T) {
	f := newAccountFixture(t)
	f.request(t, "GET", "/api/setup", "", nil, nil, 200)
	f.request(t, "POST", "/api/setup", setupJSON, nil, nil, 403)
	f.request(t, "POST", "/api/setup", setupJSON, nil, map[string]string{"Origin": testOrigin}, 403)
	f.request(t, "POST", "/api/setup", setupJSON, nil, map[string]string{
		"Origin": "https://attacker.invalid", "X-Setup-Token": testSetupToken,
	}, 403)

	// Start all requests together; only the database constraint chooses a winner.
	const callers = 4
	start := make(chan struct{})
	results := make(chan int, callers)
	for range callers {
		go func() {
			<-start
			r := httptest.NewRequest("POST", "/api/setup", strings.NewReader(setupJSON))
			r.Header.Set("Origin", testOrigin)
			r.Header.Set("Content-Type", "application/json")
			r.Header.Set("X-Setup-Token", testSetupToken)
			w := httptest.NewRecorder()
			f.handler.ServeHTTP(w, r)
			results <- w.Code
		}()
	}
	close(start)
	created := 0
	for range callers {
		select {
		case status := <-results:
			if status == 201 {
				created++
			} else if status != 409 {
				t.Errorf("concurrent setup status=%d", status)
			}
		case <-time.After(15 * time.Second):
			t.Fatal("concurrent setup did not finish")
		}
	}
	if created != 1 {
		t.Fatalf("created %d accounts", created)
	}
	var count int
	if err := f.pool.QueryRow(t.Context(), "SELECT count(*) FROM yomi.account").Scan(&count); err != nil || count != 1 {
		t.Fatalf("account count=%d, err=%v", count, err)
	}
	status := f.request(t, "GET", "/api/setup", "", nil, nil, 200)
	if strings.TrimSpace(status.Body.String()) != `{"setup_required":false}` {
		t.Fatalf("setup remained open: %s", status.Body)
	}
	f.request(t, "POST", "/api/setup", setupJSON, nil, setupHeaders(), 409)
	var hash, zone string
	if err := f.pool.QueryRow(t.Context(), "SELECT password_hash, timezone FROM yomi.account").Scan(&hash, &zone); err != nil {
		t.Fatal(err)
	}
	if hash == testPassword || !strings.HasPrefix(hash, "$2a$12$") || zone != "Asia/Tokyo" {
		t.Fatal("setup did not persist a cost-12 password hash and browser-supplied timezone")
	}
}

const setupJSON = `{"login":"reader","password":"original password for testing","timezone":"Asia/Tokyo"}`

func TestAccountAuthenticationAndCSRFHTTP(t *testing.T) {
	f := newAccountFixture(t)
	f.setup(t)
	for _, path := range []string{"/api/session", "/api/preferences", "/api/languages", "/api/future"} {
		f.request(t, "GET", path, "", nil, nil, 401)
	}
	f.request(t, "POST", "/api/login", loginJSON("reader", testPassword), nil, nil, 403)
	f.request(t, "POST", "/api/login", loginJSON("reader", "wrong password"), nil, originHeaders(), 401)
	f.request(t, "POST", "/api/login", loginJSON("other", testPassword), nil, originHeaders(), 401)
	cookie, csrf := f.login(t, testPassword)
	if !cookie.HttpOnly || !cookie.Secure || cookie.SameSite != http.SameSiteStrictMode || cookie.Path != "/" || cookie.Domain != "" || cookie.MaxAge != int(account.SessionLifetime.Seconds()) {
		t.Fatalf("unsafe session cookie attributes: %+v", cookie)
	}
	f.request(t, "GET", "/api/session", "", cookie, nil, 200)
	f.request(t, "GET", "/api/session", "", &http.Cookie{Name: sessionCookie, Value: "invalid"}, nil, 401)
	f.request(t, "GET", "/api/session", "", &http.Cookie{Name: sessionCookie, Value: strings.Repeat("A", 43)}, nil, 401)

	for _, headers := range []map[string]string{
		nil,
		{"Origin": testOrigin},
		{"Origin": testOrigin, "X-CSRF-Token": "wrong"},
		{"X-CSRF-Token": csrf},
		{"Origin": "null", "X-CSRF-Token": csrf},
		{"Origin": "https://attacker.invalid", "X-CSRF-Token": csrf},
		{"Origin": testOrigin, "X-CSRF-Token": csrf, "Sec-Fetch-Site": "cross-site"},
	} {
		f.request(t, "PUT", "/api/preferences", `{"timezone":"Europe/Berlin"}`, cookie, headers, 403)
		f.request(t, "POST", "/api/logout", "", cookie, headers, 403)
	}
	f.request(t, "GET", "/api/session", "", cookie, nil, 200)
	headers := map[string]string{"Origin": testOrigin, "X-CSRF-Token": csrf}
	f.request(t, "PUT", "/api/preferences", `{"timezone":"Local"}`, cookie, headers, 400)
	f.request(t, "PUT", "/api/preferences", `{"timezone":"not/a/timezone"}`, cookie, headers, 400)
	f.request(t, "PUT", "/api/preferences", `{"timezone":"Europe/Berlin"}`, cookie, headers, 200)
	p := f.request(t, "GET", "/api/preferences", "", cookie, nil, 200)
	if strings.TrimSpace(p.Body.String()) != `{"timezone":"Europe/Berlin"}` {
		t.Fatalf("timezone not saved: %s", p.Body)
	}
	logout := f.request(t, "POST", "/api/logout", "", cookie, headers, 204)
	if cookies := logout.Result().Cookies(); len(cookies) != 1 || cookies[0].MaxAge != -1 {
		t.Fatal("logout did not remove cookie")
	}
	// Replay the original cookie, not the browser's cleared one.
	f.request(t, "GET", "/api/session", "", cookie, nil, 401)
	newCookie, _ := f.login(t, testPassword)
	f.request(t, "POST", "/api/logout", "", newCookie, headers, 403)
	f.clock.Add(int64(account.SessionLifetime))
	f.request(t, "GET", "/api/session", "", newCookie, nil, 401)
}

func TestAccountRecoveryHTTP(t *testing.T) {
	f := newAccountFixture(t)
	f.setup(t)
	first, _ := f.login(t, testPassword)
	second, _ := f.login(t, testPassword)
	const replacement = "replacement password for testing"
	if err := f.service.RecoverPassword(t.Context(), replacement); err != nil {
		t.Fatal(err)
	}
	for _, cookie := range []*http.Cookie{first, second} {
		f.request(t, "GET", "/api/session", "", cookie, nil, 401)
	}
	f.request(t, "POST", "/api/login", loginJSON("reader", testPassword), nil, originHeaders(), 401)
	f.login(t, replacement)
	f.request(t, "POST", "/api/setup", setupJSON, nil, setupHeaders(), 409)
	p, err := dbsql.New(f.pool).GetAccount(t.Context())
	if err != nil || p.ID != 1 || p.Login != "reader" || p.Timezone != "Asia/Tokyo" {
		t.Fatal("recovery changed account identity/preferences")
	}
}

func TestAccountLoginLimitHTTP(t *testing.T) {
	f := newAccountFixture(t)
	f.setup(t)
	// A fresh handler/service on the same database must share the budget.
	for range 10 {
		f.request(t, "POST", "/api/login", loginJSON("reader", "bad"), nil, originHeaders(), 401)
	}
	f.handler = f.newHandler(testOrigin, testSetupToken)
	w := f.request(t, "POST", "/api/login", loginJSON("reader", testPassword), nil, originHeaders(), 429)
	if w.Header().Get("Retry-After") != "300" {
		t.Fatal("missing retry guidance")
	}
	f.clock.Add(int64(account.LoginWindow))
	f.login(t, testPassword)
}

func TestAccountInputAndLanguageProfilesHTTP(t *testing.T) {
	f := newAccountFixture(t)
	f.handler = f.newHandler(testOrigin, "")
	f.request(t, "POST", "/api/setup", setupJSON, nil, setupHeaders(), 403)
	f.handler = f.newHandler(testOrigin, testSetupToken)
	for _, body := range []string{
		`{"login":"reader","password":"short","timezone":"UTC"}`,
		`{"login":"reader","password":"original password for testing","timezone":"Local"}`,
		`{"login":" reader ","password":"original password for testing","timezone":"UTC"}`,
		setupJSON + `{}`,
		`{"unexpected":true}`,
		strings.Repeat("x", 4097),
	} {
		f.request(t, "POST", "/api/setup", body, nil, setupHeaders(), 400)
	}
	f.setup(t)
	cookie, csrf := f.login(t, testPassword)
	w := f.request(t, "GET", "/api/languages", "", cookie, nil, 200)
	var languages []struct {
		ID       string `json:"id"`
		Analyzer string `json:"analyzer_key"`
	}
	if err := json.Unmarshal(w.Body.Bytes(), &languages); err != nil || len(languages) != 1 || languages[0].ID != "ja" || languages[0].Analyzer != "kagome" {
		t.Fatalf("missing persisted Japanese profile: %s", w.Body)
	}
	// Internal profile identities and configuration are data, not Japanese-only
	// enums. This fixture is not a user-facing language-management endpoint.
	if _, err := f.pool.Exec(t.Context(), `INSERT INTO yomi.language
		(id, name, bcp47_tag, direction, analyzer_key, default_writing_mode)
		VALUES ('en', 'English', 'en', 'ltr', 'basic', 'horizontal-tb')`); err != nil {
		t.Fatal(err)
	}
	w = f.request(t, "GET", "/api/languages", "", cookie, nil, 200)
	if !strings.Contains(w.Body.String(), `"id":"en"`) {
		t.Fatal("language API is hard-coded to Japanese")
	}
	f.request(t, "POST", "/api/languages", `{}`, cookie, map[string]string{"Origin": testOrigin, "X-CSRF-Token": csrf}, 404)
	f.handler = f.newHandler("http://localhost:8080", testSetupToken)
	w = f.request(t, "POST", "/api/login", loginJSON("reader", testPassword), nil, map[string]string{"Origin": "http://localhost:8080"}, 200)
	if w.Result().Cookies()[0].Secure {
		t.Fatal("loopback HTTP development cookie cannot be used")
	}
}

func TestAccountOriginRejectedWithoutDatabase(t *testing.T) {
	logger := slog.New(slog.NewTextHandler(io.Discard, nil))
	h := NewAccountHandler(func(context.Context) error { return nil }, AccountOptions{
		PublicOrigin: testOrigin,
		Timeout:      time.Second,
	}, logger)
	for _, path := range []string{"/api/login", "/api/setup"} {
		w := httptest.NewRecorder()
		h.ServeHTTP(w, httptest.NewRequest("POST", path, strings.NewReader(`{}`)))
		if w.Code != 403 {
			t.Fatalf("%s: expected origin rejection before database access", path)
		}
	}
}

func TestAccountHTTPFailsClosedWhenDatabaseUnavailable(t *testing.T) {
	f := newAccountFixture(t)
	f.setup(t)
	cookie, csrf := f.login(t, testPassword)
	f.pool.Close()
	f.request(t, "GET", "/api/session", "", cookie, nil, 503)
	f.request(t, "GET", "/api/languages", "", cookie, nil, 503)
	f.request(t, "PUT", "/api/preferences", `{"timezone":"UTC"}`, cookie,
		map[string]string{"Origin": testOrigin, "X-CSRF-Token": csrf}, 503)
	f.request(t, "POST", "/api/login", loginJSON("reader", testPassword), nil, originHeaders(), 503)
}

func TestAccountCookieRoundTripOverHTTPS(t *testing.T) {
	f := newAccountFixture(t)
	f.setup(t)
	client := f.newHTTPSClient(t)
	data := client.request(t, "POST", "/api/login", loginJSON("reader", testPassword), "", 200)
	var session sessionResponse
	if err := json.Unmarshal(data, &session); err != nil {
		t.Fatal(err)
	}
	client.request(t, "GET", "/api/session", "", "", 200)
	if body := client.request(t, "HEAD", "/api/session", "", "", 200); len(body) != 0 {
		t.Fatal("HEAD returned a response body")
	}
	client.request(t, "POST", "/api/logout", "", session.CSRFToken, 204)
	client.request(t, "GET", "/api/session", "", "", 401)
}

type httpsAccountClient struct {
	client *http.Client
	origin string
}

func (f *accountFixture) newHTTPSClient(t *testing.T) httpsAccountClient {
	t.Helper()
	server := httptest.NewUnstartedServer(nil)
	origin := "https://" + server.Listener.Addr().String()
	server.Config.Handler = f.newHandler(origin, testSetupToken)
	server.StartTLS()
	t.Cleanup(server.Close)
	client := server.Client()
	jar, err := cookiejar.New(nil)
	if err != nil {
		t.Fatal(err)
	}
	client.Jar = jar
	return httpsAccountClient{client: client, origin: origin}
}

func (c httpsAccountClient) request(t *testing.T, method, path, body, csrf string, status int) []byte {
	t.Helper()
	r, err := http.NewRequestWithContext(t.Context(), method, c.origin+path, strings.NewReader(body))
	if err != nil {
		t.Fatal(err)
	}
	r.Header.Set("Origin", c.origin)
	r.Header.Set("Content-Type", "application/json")
	if csrf != "" {
		r.Header.Set("X-CSRF-Token", csrf)
	}
	response, err := c.client.Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer response.Body.Close()
	data, err := io.ReadAll(response.Body)
	if err != nil || response.StatusCode != status {
		t.Fatalf("HTTPS %s %s: status=%d, err=%v", method, path, response.StatusCode, err)
	}
	return data
}

func newAccountFixture(t *testing.T) *accountFixture {
	t.Helper()
	url := testdb.New(t)
	if err := database.Migrate(t.Context(), url, "up"); err != nil {
		t.Fatal(err)
	}
	pool := openPool(t, t.Context(), url)
	f := &accountFixture{pool: pool}
	loader := openapi3.NewLoader()
	contract, err := loader.LoadFromFile("../../api/openapi.yml")
	if err != nil {
		t.Fatal(err)
	}
	if err := contract.Validate(t.Context()); err != nil {
		t.Fatal(err)
	}
	f.contract = contract
	f.clock.Store(time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC).UnixNano())
	f.service = account.New(pool, func() time.Time { return time.Unix(0, f.clock.Load()) })
	f.handler = f.newHandler(testOrigin, testSetupToken)
	return f
}

func (f *accountFixture) newHandler(origin, token string) http.Handler {
	return NewAccountHandler(func(context.Context) error { return nil }, AccountOptions{
		Service:      f.service,
		Queries:      dbsql.New(f.pool),
		PublicOrigin: origin,
		SetupToken:   token,
		Timeout:      15 * time.Second,
	}, quietLogger())
}

func (f *accountFixture) setup(t *testing.T) {
	t.Helper()
	if err := f.service.Setup(t.Context(), "reader", testPassword, "Asia/Tokyo"); err != nil {
		t.Fatal(err)
	}
}

func (f *accountFixture) login(t *testing.T, password string) (*http.Cookie, string) {
	t.Helper()
	w := f.request(t, "POST", "/api/login", loginJSON("reader", password), nil, originHeaders(), 200)
	var session sessionResponse
	if err := json.Unmarshal(w.Body.Bytes(), &session); err != nil || session.CSRFToken == "" {
		t.Fatal("missing CSRF token in login response")
	}
	cookies := w.Result().Cookies()
	if len(cookies) != 1 {
		t.Fatal("missing session cookie")
	}
	return cookies[0], session.CSRFToken
}

func (f *accountFixture) request(t *testing.T, method, path, body string, cookie *http.Cookie, headers map[string]string, status int) *httptest.ResponseRecorder {
	t.Helper()
	r := httptest.NewRequest(method, path, strings.NewReader(body)).WithContext(t.Context())
	r.Header.Set("Content-Type", "application/json")
	if cookie != nil {
		r.AddCookie(cookie)
	}
	for name, value := range headers {
		r.Header.Set(name, value)
	}
	w := httptest.NewRecorder()
	f.handler.ServeHTTP(w, r)
	if w.Code != status {
		t.Fatalf("%s %s: got %d, want %d; %s", method, path, w.Code, status, w.Body)
	}
	if w.Header().Get("Cache-Control") != "no-store" {
		t.Fatal("account response may be cached")
	}
	if strings.Contains(w.Body.String(), testPassword) || strings.Contains(w.Body.String(), testSetupToken) {
		t.Fatal("account response leaked credentials")
	}
	f.assertContractResponse(t, method, path, w)
	return w
}

func (f *accountFixture) assertContractResponse(t *testing.T, method, path string, w *httptest.ResponseRecorder) {
	t.Helper()
	item := f.contract.Paths.Value(path)
	if item == nil || item.GetOperation(method) == nil {
		return // Unknown paths/methods have no OpenAPI operation.
	}
	operation := item.GetOperation(method)
	response := operation.Responses.Status(w.Code)
	if response == nil {
		response = operation.Responses.Default()
	}
	if response == nil || response.Value == nil {
		t.Fatalf("undocumented response %s %s: %d", method, path, w.Code)
	}
	media := response.Value.Content.Get("application/json")
	if media == nil {
		if w.Body.Len() != 0 {
			t.Fatal("expected bodyless response")
		}
		return
	}
	var body any
	if err := json.Unmarshal(w.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if err := media.Schema.Value.VisitJSON(body); err != nil {
		t.Fatalf("%s %s response violates OpenAPI: %v", method, path, err)
	}
}

func loginJSON(login, password string) string {
	data, _ := json.Marshal(credentials{Login: login, Password: password})
	return string(data)
}

func originHeaders() map[string]string {
	return map[string]string{"Origin": testOrigin}
}

func setupHeaders() map[string]string {
	return map[string]string{"Origin": testOrigin, "X-Setup-Token": testSetupToken}
}
