# Backend runtime and development

## Implemented boundary

`cmd/yomi` runs the health and single-account API using `net/http`, JSON `slog` logging, and a `pgx` connection pool. Account setup/login/logout, server-side sessions, password recovery, timezone preferences, and internal language profiles are implemented; no frontend or reading-product endpoints exist. The [OpenAPI contract](../api/openapi.yml) documents implemented operations. Maintain it in YAML; JSON remains the API response format. See [account setup and recovery](account-security.md) for security policy and commands.

Migration 1 creates the `yomi` PostgreSQL namespace. Migration 2 adds the sole account, sessions, shared login budget, and language profiles seeded with Japanese. Goose stores migration history explicitly in `public.goose_db_version`, independent of the connection's `search_path`. Future product migrations must be separate, explicit SQL files.

## Clean-checkout startup

Requirements: Docker Engine and Compose v2 supporting `--wait` and completed-service dependencies; Linux containers. Native development additionally requires Go 1.27 (the repository environment is 1.27.1). On Windows, start Docker Desktop's Linux engine first.

1. Copy [`.env.example`](../.env.example) to `.env` and set a unique `POSTGRES_PASSWORD`.
2. Run from the repository root:

```sh
docker compose up --build --wait --wait-timeout 180 backend
```

PostgreSQL 17 joins the default Docker network and the internal `database` network. A one-shot `migrate` service applies embedded SQL before the backend starts. Readiness is available at `http://localhost:8080/health/ready`; liveness at `http://localhost:8080/health/live`. Both support GET and HEAD. Following `compose.yaml`, HTTP publishes `127.0.0.1:8080` and PostgreSQL publishes `127.0.0.1:5432` for native development. Both host ports must be available. If another local service uses either port, stop that service or use a local Compose override for the conflicting mapping; do not broaden the loopback binding. Authentication does not make this development environment suitable for public exposure. Set the exact browser origin and a random setup token before [provisioning](account-security.md#bootstrap).

PostgreSQL health checks explicitly probe TCP at `127.0.0.1`, not the default Unix socket. The image's first-run bootstrap server accepts only Unix-socket connections; treating it as healthy can start migrations before the network listener exists. The development, disposable-test, and CI PostgreSQL health checks all use this TCP check.

```sh
docker compose logs backend migrate
docker compose stop backend
docker compose down
```

`down` preserves the named `postgres-data` volume. Rebuilding/replacing containers does not reset migration history or database contents. **Do not use `down --volumes` on data you want to keep.** Changing `.env` does not change an existing PostgreSQL role password; update the role through a trusted administrator connection and change the configuration together. Treat `.env`, `docker compose config` output, and container inspection output as sensitive.

## Configuration

| Environment variable | Default  | Contract                                                                  |
|----------------------|----------|---------------------------------------------------------------------------|
| `DATABASE_URL`       | required | `postgres://` or `postgresql://` URL with host and database name          |
| `HTTP_ADDR`          | `:8080`  | IP address, `localhost`, or empty host followed by port 1–65535           |
| `LOG_LEVEL`          | `info`   | `debug`, `info`, `warn`, `error`                                          |
| `DATABASE_TIMEOUT`   | `3s`     | Positive Go duration, maximum `1m`; startup connection/readiness deadline |
| `SHUTDOWN_TIMEOUT`   | `10s`    | Positive Go duration, maximum `1m`; HTTP drain deadline                   |
| `PUBLIC_ORIGIN`      | `http://localhost:8080` | Exact HTTP(S) origin, without path, credentials, query, or fragment; controls Origin checks and Secure cookies |
| `SETUP_TOKEN`        | empty | Operator-generated 32–256 byte secret; empty disables first-run setup |

`pgx` also honors standard PostgreSQL environment settings such as `PGPASSWORD` and TLS parameters in the URL. Compose supplies the password separately through `PGPASSWORD`, so password URL escaping is unnecessary. For native use, export `DATABASE_URL` and `PGPASSWORD` before `go run ./cmd/yomi`; no `.env` loader is included. To use Compose's database, run `docker compose up --wait db`, set `DATABASE_URL=postgres://yomi@127.0.0.1:5432/yomi?sslmode=disable`, and set `PGPASSWORD` to the password from `.env`. Run the native migration command below before starting the native server. Stop the containerized backend first if it occupies the default HTTP port. `db:5432` is a container-only address; native processes use the published host port. An independently supplied development PostgreSQL server is also supported.

Syntax/configuration errors identify the variable and required format without echoing input. Connection, migration, and listener failures produce safe operational guidance; raw driver/parser errors, SQL, passwords, and panic details are not emitted. Database startup, migration, and readiness logs include `error_kind`: `invalid_configuration`, `canceled`, `timeout`, `postgres`, `dns`, `connection_refused`, `tls_certificate`, `network`, or `unknown`. A PostgreSQL error also includes `sqlstate` only when it is five uppercase ASCII letters/digits. For `invalid_configuration`, check `DATABASE_URL` and PostgreSQL environment settings (`PG*`); for `postgres`, use SQLSTATE to distinguish authentication, privilege, and SQL failures. Error classification inspects typed causes, not their messages. Internal error chains retain causes for code/tests, and API error bodies remain unchanged. Logs include lifecycle events and failed readiness checks, not request bodies, URL queries, or credentials. The standard HTTP server's diagnostic stream is mapped to a fixed structured error event because its content can include request-controlled/panic values; there is no generic panic-to-JSON middleware. Readiness failure logs can repeat at the caller's probing frequency.

The pool permits at most 10 connections and verifies connectivity before HTTP startup. An unavailable database therefore prevents initial startup; after startup, liveness stays 200 during a database outage and readiness returns 503 until queries succeed again. Readiness checks connectivity, **not schema compatibility**. Apply migrations before serving; the normal executable deliberately does not migrate automatically.

HTTP has a 5s header-read timeout, 10s read timeout, 65s write timeout, 60s idle timeout, and 16 KiB header limit. Account requests use a `DATABASE_TIMEOUT` context and a 4096-byte JSON body limit. Database I/O honors that context; bcrypt cannot be interrupted mid-hash, so its CPU work is not bounded by the context deadline. Future upload/streaming features must revisit these limits. Unknown non-API paths return JSON 404; unsupported health methods return JSON 405 with `Allow: GET, HEAD`. Unknown API paths/methods first require authentication and mutation protection, then return JSON 404. Application errors use `{"error":{"code":"...","message":"..."}}`. Standard-library protocol errors (for example malformed HTTP) are outside this application envelope.

## Migration and query workflow

```sh
docker compose run --rm migrate
```

Native equivalent (with the environment configured):

```sh
go run ./cmd/yomi migrate up
```

Migrations are embedded in the binary from `internal/database/migrations/*.sql`; rebuild the image when SQL changes. Use sequential names such as `00002_description.sql` and Goose `-- +goose Up` / `-- +goose Down` sections. Do not edit an applied migration. Migrations use transactions and a PostgreSQL session advisory lock so independent migrators serialize. The CLI bounds migration work to one minute; Goose may additionally spend up to one minute releasing its session lock with detached cleanup. Larger future migrations will need an explicit operational review.

The history table is schema-qualified because PostgreSQL's default `"$user", public` search path changes its current schema once a schema matching the login role exists. In Compose, both the role and application schema are named `yomi`; unqualified history could otherwise be initialized again after container recreation. Existing `public` history is reused. If an older build left an extra history table in another schema, inspect both histories before administrative cleanup; the migrator does not automatically move or delete them. Do not reset a data volume to work around this error.

`go run ./cmd/yomi migrate down` (or `docker compose run --rm migrate migrate down`) reverses **one** migration. This is an administrative, potentially destructive command, not part of routine startup. Only exercise rollback on disposable databases unless the migration/data consequences have been reviewed. The namespace rollback intentionally refuses to remove a nonempty schema; it does not use `CASCADE`.

Generated queries include readiness, account/session operations, the atomic login budget, and language-profile reads. SQL inputs are authoritative:

```sh
go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0 generate
```

Commit the generated files in `internal/database/dbsql` alongside SQL changes. This pinned command does not install a global executable or add a runtime query layer. Goose and pgx use the dependencies already present in the starting module; `go mod tidy` records direct dependencies and required transitive modules.

## Verification

```sh
go test ./...
go test -race ./...
go vet ./...
go build ./...
go run github.com/getkin/kin-openapi/cmd/validate@v0.133.0 api/openapi.yml
```

Run `gofmt` on changed Go files. `go test` without `TEST_DATABASE_URL` **skips PostgreSQL integration tests**, but still runs configuration, HTTP, contract, cancellation, and shutdown tests. A passing unit-only run is not proof of database/container behavior.

The contract tests load and validate the YAML document using `kin-openapi` v0.133.0, the same version as the CLI validator above. This is a test dependency, not a runtime API layer. They check health operation schema references, validate actual JSON responses for GET 200/503 and rejected-method 405 against those schemas, and verify bodyless HEAD responses during health and database failure. Account PostgreSQL HTTP tests additionally validate successful and rejected operation responses against the contract. Unknown-path behavior has no OpenAPI path operation and is covered separately.

To run all tests against a fresh disposable PostgreSQL server:

```sh
docker compose -p yomi-integration -f compose.test.yaml up --abort-on-container-exit --exit-code-from test
docker compose -p yomi-integration -f compose.test.yaml down
```

This standalone Compose file never mounts the development data volume. Its database uses tmpfs, no published port, and trust authentication only inside the isolated test network. The Go test container mounts source read-only and downloads dependencies to its own disposable filesystem. Stop/remove these containers after testing; do not treat the trust-authenticated test server as a production setup.

Alternatively set `TEST_DATABASE_URL` to a **disposable** PostgreSQL server's admin database with `CREATEDB` privileges and run `go test -race -count=1 ./...`. `internal/testdb.New` creates a random database per test, registers forced-drop cleanup, and returns a URL referencing only that database. Tests never apply migrations against the supplied admin database. A failed connection is a failure, not a skip. Abruptly killing the test process can leave `yomi_test_*` databases behind; clean those up only on the designated disposable server.

PostgreSQL tests cover generated connectivity queries, migration up/repeat/down/reapply, history stability when the current schema changes, and preservation of fixture rows and history after failed down. Lock tests hold the actual Goose advisory lock and observe both migrators' lock attempts before releasing it; cancellation tests verify that waiting migration sessions close and a later migration succeeds. Readiness tests cover database loss/recovery on the same pool and cancellation of running SQL. Application tests cover partial startup cleanup, normal Run cancellation, and graceful/forced HTTP shutdown with blocked SQL and subsequent pool/session cleanup. SQL shutdown fixtures exercise the serving boundary with a real pool; they do not replace Run's fixed SELECT 1 health query. HTTP shutdown tests coordinate request/drain/cancellation events without sleep-based assertions. Bounded database observation uses polling of actual server state, not fixed sleeps to assume progress.

Unit tests also cover configuration boundaries, request deadlines/cancellation, response-write failures, interrupted PostgreSQL handshakes, and safe failure classifications. Diagnostics tests retain cancellation, timeout, DNS/network/TLS categories, and SQLSTATE while excluding raw causes and rejecting malformed SQLSTATE values. CLI tests execute the real entry point in a child test executable to isolate arguments, environment, stdout, and exit codes; they distinguish invalid driver configuration from handshake timeouts. Successful migration commands and a rejected rollback's SQLSTATE check additionally require TEST_DATABASE_URL. Fixture tests verify URL isolation, distinct database identities, and removal after subtest cleanup.

[CI](../.github/workflows/backend.yml) runs formatting, dependency/generation drift, OpenAPI validation, vet, race-enabled tests against PostgreSQL, and build. Its integration-test PostgreSQL service uses a dynamically assigned host port passed through `TEST_DATABASE_URL`, leaving Compose's documented host port 5432 available. Its Compose smoke test builds the production image, asserts loopback-only publication of HTTP and PostgreSQL on their documented ports, verifies health during database outage/recovery, recreates containers while preserving migration history and a sentinel row written before recreation, and checks successful shutdown and closed database sessions. The sentinel table exists only in disposable smoke-test data, not in application migrations. If the smoke test fails, CI captures service logs before removing its disposable data. This requires a Linux Docker-capable runner; it is not a claim that those checks ran in every local environment.

## Production image and shutdown

```sh
docker build -t yomi-backend:local .
```

The multi-stage image builds a static Go executable and runs as numeric non-root UID/GID 65532 in Debian bookworm-slim with CA certificates. Curl supports Compose's HTTP readiness check. IANA timezone data is embedded in Go. The image contains no frontend, `.env`, or product assets. Production operators must supply a PostgreSQL URL/credentials, appropriate TLS, network isolation, migration execution, and persistent database storage. The development Compose superuser is not a production least-privilege deployment design; backup/restore remains later work. [Account provisioning and administrator recovery](account-security.md) are implemented without email or external services.

SIGINT/SIGTERM initiates HTTP draining before closing the database pool. Existing requests are allowed to complete until `SHUTDOWN_TIMEOUT`; on expiry, their contexts are canceled and connections are closed, and the process reports failure rather than claiming graceful completion. Current database operations honor request contexts and release acquired connections before pool shutdown. The implementation is not a guarantee of bounded exit for future handlers that ignore cancellation or leak pool acquisitions. Compose allows 15s before force-killing the default 10s drain; increase its stop grace period if changing the timeout. The serving goroutine is always joined.

See the [implementation/effects review](backend-review.md) for ownership choices and verification limitations.
