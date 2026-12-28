# Yomi

Yomi is a personal, reading-first language-learning application inspired by LingQ and Lute.

The main workflow is to import a text, read it with dictionary assistance, select any text span, and build a personal vocabulary with notes and related word forms.

## Project status

The Go backend runtime, PostgreSQL environment, health API, single-account authentication/recovery, persisted timezone preferences, internal language profiles, migrations, and backend CI are implemented. The reading application and frontend are not implemented yet. A persisted Japanese profile selects Kagome, but analysis itself is not implemented.

The Japanese-first MVP plans TXT/EPUB import, horizontal and TBRL reading, arbitrary text selection, dictionary-assisted personal vocabulary, reading/lookup statistics, and backup/restore. See [requirements](docs/requirements.md) for the full scope and exclusions.

## Technology direction

| Area                | Direction                                                            |
|---------------------|----------------------------------------------------------------------|
| Backend             | Go modular monolith, `net/http`, REST/OpenAPI                        |
| Frontend            | TypeScript + React, Vite, and Mantine themed to the agreed reference |
| Deployment          | Docker Compose                                                       |
| Japanese analysis   | Kagome                                                               |
| Database            | PostgreSQL, `pgx`, `sqlc`, SQL migrations                            |
| Japanese dictionary | Local English JMdict-derived dictionary; Yomitan v3 ZIP import       |

See [technical decisions](docs/technical-decisions.md) for versions, rationale, and deployment choices.

## Documentation

- [Backend development and deployment details](docs/backend-development.md)
- [OpenAPI contract](api/openapi.yml)
- [Requirements and MVP scope](docs/requirements.md)
- [Architecture](docs/architecture.md)
- [Domain model](docs/domain-model.md)
- [Reader behavior](docs/reader.md)
- [Frontend design and UI references](docs/frontend-design.md)
- [Statistics and weekly lookup reports](docs/statistics.md)
- [Technical decisions](docs/technical-decisions.md)
- [Development roadmap](docs/roadmap.md)
- [Open questions](docs/open-questions.md)

## Running the project

Prerequisite: Docker Engine with Compose v2 (Linux containers; on Windows, start Docker Desktop).

1. Copy `.env.example` to `.env` (`cp .env.example .env`, or `Copy-Item .env.example .env` in PowerShell).
2. Set `POSTGRES_PASSWORD` in `.env` to a unique local password. Never commit this file.
3. From the repository root, run:

```sh
docker compose up --build --wait --wait-timeout 180 backend
```

This builds the backend, starts PostgreSQL 17, applies migrations, and waits for readiness. There is no UI yet. PostgreSQL binds to host loopback at `127.0.0.1:5432`; HTTP binds to `127.0.0.1:8080`. Both host ports must be available; if another local service uses either port, stop that service or use a local Compose override for the conflicting mapping. Keep this private-network deployment off the public internet; use HTTPS beyond trusted loopback development.

For initial account creation, configure `SETUP_TOKEN` and follow [account setup and recovery](docs/account-security.md). Empty `SETUP_TOKEN` disables setup; login remains available after provisioning. All account API contracts are in [OpenAPI](api/openapi.yml).

- `http://localhost:8080/health/live`: process liveness, independent of PostgreSQL.
- `http://localhost:8080/health/ready`: database connectivity; returns 503 during an outage, not a schema-compatibility check.

```sh
docker compose logs backend migrate
docker compose down
```

`down` preserves database data in the named volume. **Do not add `--volumes` if you want to keep it.** Changing `.env` does not update the password of an existing database role.

## Backend development

### Configuration and native startup

Native development requires Go 1.27 and an accessible PostgreSQL server. Set environment variables before running the backend; the native executable does not load `.env`.

To use Compose's database, run `docker compose up --wait db`, set `DATABASE_URL=postgres://yomi@127.0.0.1:5432/yomi?sslmode=disable`, and set `PGPASSWORD` to the password from your `.env`. Use the host address for native Go processes; `db:5432` is only for containers. Stop the containerized backend before starting native Go on the default HTTP port. Alternatively, use your own development PostgreSQL server.

| Variable | Default | Purpose |
|---|---|---|
| `DATABASE_URL` | required | PostgreSQL URL with host and database name |
| `PGPASSWORD` | optional | Password supplied separately from the URL; used by Compose |
| `HTTP_ADDR` | `:8080` | HTTP listen address |
| `LOG_LEVEL` | `info` | `debug`, `info`, `warn`, or `error` |
| `DATABASE_TIMEOUT` | `3s` | Startup connection and readiness deadline |
| `SHUTDOWN_TIMEOUT` | `10s` | HTTP request drain deadline |
| `PUBLIC_ORIGIN` | `http://localhost:8080` | Exact browser origin; HTTPS enables Secure cookies |
| `SETUP_TOKEN` | empty | Operator-generated 32–256 byte secret; empty disables setup |

Both timeouts must be positive Go durations no greater than `1m`. With database settings exported:

```sh
go run ./cmd/yomi migrate up
go run ./cmd/yomi
```

The backend verifies database connectivity before listening, logs structured JSON, and drains requests on SIGINT/SIGTERM before closing the pool. The server does not apply migrations automatically; Compose runs a separate migration service first.

Database failure logs include a safe `error_kind` (for example `invalid_configuration`, `timeout`, or `connection_refused`) and a validated `sqlstate` for PostgreSQL errors. Invalid driver options are distinct from connectivity failures; raw driver messages, SQL, and credentials remain excluded.

### Migrations and SQL generation

SQL migrations live in `internal/database/migrations` and are embedded in the binary. Add new Goose migration files rather than editing applied ones; rebuild the image after changes. Migration 1 creates the `yomi` namespace; migration 2 adds the account, sessions, shared login budget, and internal language profiles. Migration history stays in `public.goose_db_version`, regardless of the connection's search path.

```sh
docker compose run --rm migrate
go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0 generate
```

Keep generated `internal/database/dbsql` files with their SQL inputs. `go run ./cmd/yomi migrate down` reverses one migration and may destroy data; use it only after reviewing the consequences, preferably on a disposable database.

### Verification

```sh
go test ./...
go test -race ./...
go vet ./...
go build ./...
go run github.com/getkin/kin-openapi/cmd/validate@v0.133.0 api/openapi.yml
```

Format changed Go files with `gofmt`. PostgreSQL integration tests **skip** unless `TEST_DATABASE_URL` is set. Run the full suite against an isolated, disposable database with:

```sh
docker compose -p yomi-integration -f compose.test.yaml up --abort-on-container-exit --exit-code-from test
docker compose -p yomi-integration -f compose.test.yaml down
```

This test environment does not use the development data volume. Alternatively, point `TEST_DATABASE_URL` at a disposable server's admin database with `CREATEDB` privileges—never personal data. Tests create and clean up separate databases. [CI](.github/workflows/backend.yml) also checks generation drift, image startup, database outage/recovery, persistence, and shutdown.

### Backend image

```sh
docker build -t yomi-backend:local .
```

The image runs a static Go executable as a non-root user on Debian slim. Production deployment still requires database credentials/storage, TLS and network isolation, and explicit migration execution; the development Compose setup is not production hardening.

See [backend development](docs/backend-development.md) for detailed contracts, operational caveats, and shutdown/recovery limitations.
