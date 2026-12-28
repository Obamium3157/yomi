# Backend infrastructure completion review

## Scope and verification

Implemented runtime infrastructure only: configuration, JSON logs, health/error API, pool lifecycle, embedded Goose migrations, sqlc, production image, Compose, OpenAPI, CI, and disposable integration fixtures. No product tables, account setup, or frontend were added. Existing uncommitted pgx/Goose module changes were retained and normalized using `go mod tidy`.

Initial implementation verification (historical): `go test ./...`, `go test -race ./...`, `go vet ./...`, `go build ./...`, sqlc generation, OpenAPI validation, and both Compose configuration validations passed. PostgreSQL integration tests skipped because `TEST_DATABASE_URL` was unset. Docker's Linux engine was unavailable at that time, so container and database behavior was not verified in that initial run.

Follow-up correction verification: unit tests, vet, build, formatting, dependency drift (`go mod tidy -diff`), sqlc v1.30.0 `diff`, OpenAPI validation, and Compose configuration checks passed. Race-enabled tests passed both natively on Windows against a disposable database and in the standalone Linux/PostgreSQL test environment, including the new migration SQLSTATE regression. The production image built and passed fresh startup, database outage/recovery, container recreation with sentinel/history preservation, and clean shutdown with no remaining application sessions. An initial fresh-start failure exposed the Unix-socket bootstrap health race; the corrected TCP probe rejects an isolated Unix-only server and accepts the subsequent TCP server. Smoke tests used isolated project/image names and host ports 15432/18080 to preserve the existing development database; the original 5432/8080 loopback mappings were checked from rendered Compose configuration. Workflow validation passed with `go run github.com/rhysd/actionlint/cmd/actionlint@v1.7.7 -shellcheck= -pyflakes= .github/workflows/backend.yml`; ShellCheck/Pyflakes and GitHub-hosted CI were not run.

## Required implementation → alternatives → decision report

### Executable boundary — `main`, `run`

- **Implementation:** reads arguments/environment, configures stdout JSON logging, owns signal registration/cancellation, invokes the runtime or migrator, and exits only after cleanup. Logs validated configuration messages and safe operational diagnostics, never raw driver causes. Database startup, migration, and readiness failures include typed `error_kind` classifications and validated SQLSTATE codes through the pure `database.ErrorAttributes` helper.
- **Alternatives:** read environment throughout packages (harder to test and can drift), or introduce a CLI/DI framework (additional dependency and indirect lifecycle ownership for two commands).
- **Decision:** keep effects at the executable boundary and pass typed settings/context/logger; library operations return errors and never exit. Compared with raw-error logging or blanket fixed messages, typed classification preserves actionable failure categories without exposing connection/SQL/credential details. Original error chains and resource ownership remain unchanged.

### Configuration — `config.Load`

- **Implementation:** snapshots supported environment keys and calls pure `config.Parse`; no shared configuration state is mutated.
- **Alternatives:** have Parse call `os.Getenv`, or make the executable duplicate key enumeration.
- **Decision:** one explicit environment adapter keeps validation deterministic and testable without distributing the accepted key list. PostgreSQL's own standard environment handling remains at its driver boundary.

### PostgreSQL startup gate — Compose and CI health checks

- **Implementation:** `pg_isready -h 127.0.0.1` gates dependent services on the TCP listener. Compose's database/HTTP host mappings remain `127.0.0.1:5432` and `127.0.0.1:8080`; CI's separate integration-test service uses a dynamic host port to avoid competing for 5432.
- **Alternatives:** the default Unix-socket probe can accept PostgreSQL's temporary bootstrap server before TCP exists; a fixed startup delay depends on host speed and does not establish availability.
- **Decision:** probe the transport consumers actually use and retain Compose's existing dependency ordering. A fresh-start failure reproduced the bootstrap race, and an isolated Unix-only/TCP probe verifies the distinction. No application resource ownership or migration transaction boundaries change.

### Database boundaries — `database.Open`, `database.Migrate`, `database.migrate`

- **Implementation:** Open reads driver environment defaults, allocates a bounded pool, verifies connectivity under cancellation/deadline, and closes on initialization failure; caller owns successful pools. Migrate owns a separate database/sql pool and delegates embedded migration execution/transaction/version/locking to Goose. migrate creates the provider and acquires the session advisory lock through the library. All return wrapped internal causes.
- **Alternatives:** pass an unverified lazy pool (startup can falsely succeed), reuse the serving pool for administrative migration work (mixes lifecycle/privilege boundaries), or hand-roll migration/version/lock code (new concurrency and rollback risks). A caller-supplied migration pool would move rather than remove I/O and spread ownership for a short administrative operation.
- **Decision:** verify at acquisition, keep explicit resource owners, and use one selected migration/query stack. Embedded files eliminate working-directory/runtime-file drift. No business rules or future schema are invented.

### Application lifecycle — `app.Run`, `app.serve` and its serving goroutine, `app.serverLogWriter.Write`

- **Implementation:** Run acquires/closes the database pool, binds HTTP, and wires the generated query into readiness. serve transfers listener ownership to net/http, coordinates cancellation, drains requests with a separate bounded context, cancels request contexts on forced exit, closes the server, and joins its goroutine. Pool closure occurs after HTTP shutdown.
- **Alternatives:** tie request contexts directly to the signal (aborts work instead of draining), close the pool immediately on cancellation (can interrupt in-flight work), or add an application resource container (indirection without another resource-owning subsystem).
- **Decision:** explicit stack-local ownership makes partial startup cleanup and dependency shutdown order visible. serve is isolated to test actual listener/draining behavior without a database. The separate request context is intentional, not suppression of request cancellation. serverLogWriter.Write maps standard server diagnostics to a fixed structured event rather than forwarding arbitrary panic/request content or silently discarding it; generic panic handling is not part of this health-only API.

### HTTP boundaries — `httpapi.NewHandler` callbacks (`live`, `ready`, `write`, method fallback, not-found fallback), `httpapi.writeJSON`, and the `app.Run` readiness callback

- **Implementation:** callbacks read request contexts, run the supplied database check only for readiness, log safe check/write failures, and write JSON status/headers/bodies. writeJSON serializes before committing headers and never tries to replace an already-written response. NewHandler's construction itself only allocates/configures an owned mux; observable effects happen on requests.
- **Alternatives:** handlers return an abstract response/effect plan to middleware, or put HTTP serialization into the database adapter. The former adds a protocol for two endpoints; the latter couples storage to transport and makes liveness harder to keep independent.
- **Decision:** keep small cohesive transport effects together, with an explicit cancellable readiness callback for meaningful failure testing. Parameterized generated queries remain separate from HTTP and raw causes never cross the response/log boundary. Response-write failures are diagnostic only because a second response is unsafe.

### Disposable fixtures — `testdb.New`, `testdb.randomBytes`, and New's cleanup callback

- **Implementation:** reads only the opt-in test-server URL, obtains random names, creates a database with safely quoted identifiers, returns a database-specific URL, and registers forced-drop/connection cleanup. It mutates only newly created test databases, not the admin database schema.
- **Alternatives:** reset a shared database (cross-test and personal-data hazards), create a schema per test (does not exercise whole-database migrations/connection identity), or add a container library (duplicates Compose/CI service ownership and requires Docker for native test use).
- **Decision:** an explicit disposable server plus per-test databases provides isolation with the existing pgx dependency. Teardown uses its own deadline so canceled test operations do not suppress cleanup. An abrupt process kill still needs manual fixture cleanup on the test server.

### Tests — effectful verification boundaries

- **Implementation:** `TestParseDefaultsAndOverrides`, `TestParseRejectsInvalidSettingsWithoutEchoingValues`, `TestLoad`; `TestHealthAndErrors`, `TestReadinessPropagatesCancellation`, `TestReadinessTimeout`, `TestHealthDuringDatabaseLoss`; `TestOpenRejectsInvalidSettings`, `TestOpenCanceled`, `TestPostgresConnectivityAndMigrations`, `TestConcurrentMigrations`; `TestServerDiagnosticsAreRedacted`, `TestServeDrainsRequests`, `TestServeForcedShutdownCancelsRequest`, `TestServeFailureClosesListener`, `TestRunClosesPoolOnListenerFailure`; and `TestContractHealthOperations` use testing assertions, owned recorders/log buffers, environment overrides, files, local listeners/clients, or disposable databases as needed. Their request/check/goroutine/cleanup callbacks are scoped to the owning test and communicate by channels where concurrent.
- **Alternatives:** pure assertions alone cannot verify socket/database/HTTP cancellation and cleanup; mocks cannot establish PostgreSQL migration/locking semantics. Shared fixtures or sleeps would make lifecycle assertions less reliable.
- **Decision:** keep configuration validation pure, test observable boundary behavior with real local HTTP and isolated PostgreSQL, and use events/canceled contexts instead of sleep-based timing. Unit-only runs explicitly skip—not simulate—database verification. Generated sqlc methods are untouched generated I/O boundaries, with SQL as the source of truth.
