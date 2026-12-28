# Account setup and recovery

## Implemented boundary

Yomi has exactly one persistent account. There is no registration, role model,
public reset flow, or custom-language management. The API is implemented; there
is no setup/login/settings UI yet. See [OpenAPI](../api/openapi.yml) for request
and response fields and [backend development](backend-development.md) for startup.

## Bootstrap

1. Generate a random secret, for example `openssl rand -hex 32`, in a trusted
   administrator shell. Set `SETUP_TOKEN` in the private `.env` used by Compose
   (or the native server environment). Do not use the example token from tests.
   An empty token disables account creation. The accepted size is 32–256 bytes;
   size validation cannot guarantee entropy, so use a random generator.
2. Set `PUBLIC_ORIGIN` to the exact browser-facing origin, with scheme and any
   explicit port, without a trailing slash. The default is
   `http://localhost:8080` for loopback development. Start/recreate the backend
   after configuration changes. Terminate HTTPS at a trusted private-network
   reverse proxy for access beyond loopback. HTTPS origins cause Secure cookies;
   forwarded headers are never trusted to choose origin, cookie security, or
   rate-limit identity. Ensure the proxy does not log secrets or request bodies.
3. `GET /api/setup` returns `{"setup_required":true}` until provisioning succeeds.
   `POST /api/setup` accepts `login`, `password`, and `timezone` JSON fields.
   Send `Origin: <PUBLIC_ORIGIN>`, `Content-Type: application/json`, and
   `X-Setup-Token: <SETUP_TOKEN>`. Use a trusted API client and private input
   files rather than entering credentials into shell arguments/history or URLs.
   A future UI must supply the browser's IANA timezone from
   `Intl.DateTimeFormat().resolvedOptions().timeZone`; the API does not infer a
   server timezone or silently substitute UTC.
4. Login is exact and case-sensitive, 1–100 UTF-8 bytes, without outer whitespace
   or control characters. Passwords are 12–72 UTF-8 bytes, hashed with
   `golang.org/x/crypto/bcrypt` at cost 12. Passwords are not trimmed, normalized,
   or truncated. The 72-byte upper limit is explicit because of bcrypt's limit.
5. Setup returns bodyless 201; log in separately. The fixed account primary key
   and check constraint prohibit additional identities. Concurrent valid setup
   requests produce exactly one creation; later requests return 409. Restarting
   containers or retaining the setup token cannot reopen setup. Remove the
   token from configuration after provisioning and recreate the backend.

Bootstrap possession protects against another network client claiming the first
account. It is not a substitute for transport confidentiality or host security.

## Sessions and mutations

- `POST /api/login` accepts `login` and `password`; an exact `Origin` is required
  even before authentication, preventing login CSRF. Successful login sets a new
  host-only `yomi_session` cookie: Path `/`, HttpOnly, SameSite Strict, Secure for
  HTTPS origins. The raw random 256-bit session token is never stored in the
  database or returned in JSON; only its SHA-256 digest is persisted.
- Sessions expire absolutely after 30 days, without sliding renewal. Every
  authenticated request checks the persisted expiration and revocation state;
  missing, malformed, unknown, expired, and revoked tokens return 401.
- Login and `GET /api/session` return account information and a session-bound
  `csrf_token`, derived with a separate domain prefix from the raw secret.
  Cookie-authenticated mutations require both the exact `Origin` and
  `X-CSRF-Token`. Missing/incorrect tokens, missing/null/foreign origins, and
  `Sec-Fetch-Site: cross-site` are rejected with 403. No CORS access is enabled.
  Clients should keep CSRF tokens in memory, not browser local storage.
- `POST /api/logout` revokes the current session in PostgreSQL before expiring
  its cookie. Replaying the old cookie fails. Other sessions remain valid.
- The database budget admits 10 attempts per fixed five-minute window, shared
  across login and authorized setup requests, all source IPs, and all processes.
  Successful and malformed attempts count too. Rejected origins/setup secrets
  do not consume the budget. A full budget returns 429 and `Retry-After: 300`;
  waiting five minutes is always sufficient. Restarts and spoofed proxy headers
  do not reset/bypass it. This deliberately favors protecting one account over
  availability: a network client able to submit same-origin requests can exhaust
  the budget. Deploy privately. Recovery does not reset this window.
- API bodies are limited to 4096 bytes; unknown fields/trailing JSON are rejected.
  All account responses are `no-store`. Health remains public. Unknown `/api/`
  paths require authentication and mutation protections before returning 404.

Revocation prevents subsequent authentication, not cancellation of a request
that already authenticated. Bcrypt itself is synchronous and non-cancelable;
database I/O honors the bounded request context. No session-pruning worker is
introduced: expired/revoked session rows remain stored but cannot authenticate.

## Administrator recovery

Prepare a private UTF-8 file containing the new password, optionally followed by
one LF or CRLF. On a trusted administrator host, run this POSIX-shell command:

```sh
docker compose exec -T backend yomi recover-password --password-stdin < /secure/path/new-password.txt
```

Native equivalent, with database environment configured:

```sh
go run ./cmd/yomi recover-password --password-stdin < /secure/path/new-password.txt
```

These are redirected-input commands, **not interactive password prompts**. Do not
run them with an echoing terminal as stdin or put the password in arguments,
environment variables, or shell history. Use a password manager or a secure
editor to prepare the private file and remove it securely under your host's
policy afterward. PowerShell users should use a trusted redirected-stdin process
or a POSIX shell; avoid pipelines that may change non-ASCII encoding.

Recovery requires an existing account. It preserves identity, login, timezone,
and language configuration. Password replacement and revocation of **all**
sessions commit together or both roll back. Login rechecks the verified password
under the same account-row lock before creating a session, so it cannot commit
an old-password session after recovery. The command reports safe success/failure
and a nonzero failure exit; it never prints the password. Database work is
bounded to one minute after input is read; stdin is bounded in size but waits
for EOF. Administrative database/container access is the recovery authority.

## Preferences and internal languages

`GET/PUT /api/preferences` reads/saves the explicit IANA timezone, rejecting
`Local` and unknown names. Timezone data is embedded for the minimal container.
The value survives new sessions and container replacement; it never silently
follows browser or server changes. No statistics or weekly-report behavior is
implemented here, including the still-open reporting rules after timezone changes.

`GET /api/languages` lists persisted profiles. Migration 2 seeds Japanese (`ja`)
with BCP 47 tag `ja`, direction `ltr`, analyzer key `kagome`, empty analyzer
configuration, and default writing mode `horizontal-tb`. These are internal
configuration values, not proof of working tokenization or reading UI. Generic
identities, optional tags, analyzer configuration, direction, and writing mode
permit other profiles without a Japanese-only core enum. TBRL remains an MVP
reader capability; RTL-script support and user-created language profiles remain
deferred. No later-stage reader/statistics settings are scaffolded.

## Verification

The disposable PostgreSQL suite exercises concurrent HTTP setup and the singleton
constraint, HTTP authentication/CSRF/cookie settings, expiration with a controlled
clock, shared atomic rate limiting and window rollover, persisted preferences
and profiles, recovery rollback, stale-password login races, and the real CLI
recovery entry point. HTTP scenario responses are checked against OpenAPI schemas.
See [backend verification](backend-development.md#verification) for commands.
These tests do not establish browser UI behavior or configure production TLS.
