---
name: maintainable-code
description: Use when implementing or reviewing Yomi code. Follow readable Go formatting, explicit ownership and error handling, minimal abstractions, named behavioral values, and behavior-focused tests. Apply the TypeScript guidance when frontend code exists without introducing tooling or infrastructure in advance.
---

# Maintainable Code for Yomi

Write direct, readable code for the current task. Every additional type, helper, layer, dependency, and configuration option must have a concrete responsibility that justifies its complexity.

## Authority and scope

- Follow [AGENTS.md](../AGENTS.md), the current task, and the relevant specifications. This skill complements them; it does not redefine product behavior or the selected stack.
- Preserve existing user changes. Inspect the affected implementation before editing; do not turn a focused task into a repository-wide cleanup.
- Use [technical decisions](../docs/technical-decisions.md#selected-implementation-choices) and [module boundaries](../docs/architecture.md#module-boundaries). Do not introduce a framework to express boundaries that ordinary packages and functions already express.
- The formatting reference is the user's [Wakaru Go code](https://github.com/Obamium3157/wakaru/tree/3f3240d00dbfccc5fb05d4c763be39088715a5e9): expanded blocks, logical whitespace, keyed literals, and readable multiline calls. Its architecture and correctness are not templates to copy. Reading or fetching that repository is not required on each task.
- Examples below illustrate local choices, not mandatory application scaffolding. Adapt names and signatures to actual contracts.

## Go formatting

### Do

- Run `gofmt` on changed Go files. Let it own tabs, alignment, spacing, and import ordering within groups.
- Expand control-flow blocks, especially error checks, even when the body is short.
- Separate logical stages with a blank line: initialization, validation, transformation, persistence, and response construction. Keep an operation next to its error check.
- Use keyed struct literals for application configuration and nontrivial records. Expand literals with multiple behavioral settings to one field per line.
- Break long calls into one argument per line with a trailing comma when that makes them easier to scan. Use the same approach for long signatures when necessary.
- Keep short, obvious expressions and small literals compact when readable. There is no mandatory line count or mechanical line-length limit.
- Group imports consistently: standard library, local module packages, then third-party dependencies, separated by blank lines. Do not manually align imports or add unexplained groups.

### Do not

- Join independent statements with explicit semicolons. Semicolons in normal Go syntax, such as a `for` clause or `if` initializer, are fine.
- Put an error check, logging, and return on one line.
- Compress multi-field struct declarations or configuration literals into dense single lines.
- Insert a blank line after every statement, or separate a call from its error check with unrelated work.
- Add decorative comment banners, manual spacing, or mechanical wrapping that obscures a simple expression.
- Assume `gofmt` will expand every cramped construct. Review readability before formatting.

```go
// Bad: independent statements and behavioral settings are compressed.
if err != nil { logger.Error("failed"); return err }
server := &http.Server{Handler: handler, ReadTimeout: readTimeout, WriteTimeout: writeTimeout}

// Good: the error path and settings are immediately visible.
if err != nil {
	return fmt.Errorf("initialize handler: %w", err)
}

server := &http.Server{
	Handler:      handler,
	ReadTimeout:  readTimeout,
	WriteTimeout: writeTimeout,
}
```

## Names, packages, and functions

- Use names that express the operation or domain concept: `FindTerm`, `ImportEPUB`, `Load`, not `ProcessData`, `HandleStuff`, or `BaseManager`.
- Use conventional initialisms: `HTTP`, `URL`, `ID`, `JSON`. Avoid repeating the package name in exported identifiers.
- Short names such as `ctx`, `err`, `r`, `w`, and `tx` are appropriate in a small, clear scope. Wider scopes need names that explain what a value represents.
- Keep packages cohesive around an actual responsibility. Avoid catch-all `utils`, `common`, `helpers`, or `constants` packages.
- Export only what a real caller outside the package needs. Do not expose implementation details for hypothetical reuse.
- Keep functions focused, but do not split a cohesive algorithm into tiny forwarding helpers merely to shorten it. Extract meaningful operations, not arbitrary line ranges.
- Keep related code together; neither one file per type nor a single giant file is a goal.
- Comments explain contracts, reasons, constraints, and non-obvious behavior. Do not narrate assignments or attach boilerplate descriptions to every private function.

## Behavioral values and configuration

Minimize magic values, not all literals. Give a value a name when the name explains a policy, constraint, unit, protocol meaning, or domain concept.

- Name timeouts, limits, buffer sizes, retry intervals, thresholds, and defaults rather than burying them in control flow or constructors.
- Use existing library constants, such as `http.StatusOK` and `http.MethodGet`, instead of numeric or string equivalents. Do not duplicate them locally.
- Use typed configuration when an operator or user actually needs to change the value. Do not create an environment variable for every constant.
- Keep a constant in the narrowest sensible scope near the behavior that owns it. Do not collect unrelated values into a central constants file.
- Reuse configuration rather than copying defaults into separate commands. Giving a duplicate address a constant name does not fix configuration drift.
- Obvious literals such as `0`, `1`, `""`, and `nil` in ordinary checks, JSON tags, structured-log keys, and small test fixtures may stay inline.
- Error messages usually stay at their error site. Stable machine-readable error codes may need named definitions when shared by a contract.
- Do not replace literals with names such as `threeSeconds`, `emptyString`, or `zero`. Such names add indirection without explaining intent.
- Explain non-obvious thresholds or units. A descriptive name does not replace the rationale for a surprising policy.

```go
// Bad: an unexplained policy and a numeric protocol constant.
client := &http.Client{Timeout: 3 * time.Second}
if response.StatusCode != 200 {
	return errors.New("healthcheck failed")
}

// Good: the name explains the timeout's purpose.
const healthcheckTimeout = 3 * time.Second

client := &http.Client{
	Timeout: healthcheckTimeout,
}

if response.StatusCode != http.StatusOK {
	return errors.New("healthcheck failed")
}
```

## Abstractions and dependencies

- Prefer concrete types and direct calls by default. Do not create an interface for every struct or constructor.
- Introduce a small interface when a consumer needs a real behavioral boundary, alternative implementation, or meaningful test substitution. One implementation is not automatically a reason to reject an interface; hypothetical future implementations are not sufficient justification to add one.
- Usually define an interface at its consumer and include only methods the consumer needs. Reuse an existing suitable interface rather than inventing a duplicate.
- Do not build forwarding chains such as handler → service → manager → repository when intermediate layers add no policy, ownership, or useful boundary.
- Avoid universal CRUD repositories, reflection-based dispatch, generic result envelopes for internal Go calls, dependency containers, and runtime plugin systems without a current requirement.
- A wrapper must add meaningful behavior or simplify a real contract. Renaming a library method is not enough.
- Use generics when they simplify an actual shared algorithm or data structure, not to make speculative frameworks.
- Prefer the standard library when it meets the need. Explain a new dependency and its operational cost; do not add a package for a trivial helper.
- Use established libraries for security-sensitive mechanisms rather than implementing them to avoid dependencies. Do not change the agreed stack or install global tools without authorization.

```go
// Bad: a forwarding layer without an additional responsibility.
type QueryManager struct {
	queries *dbsql.Queries
}

func (m *QueryManager) CheckConnection(ctx context.Context) (int32, error) {
	return m.queries.CheckConnection(ctx)
}

// Good: use the existing typed API directly when no boundary is needed.
queries := dbsql.New(pool)
_, err := queries.CheckConnection(ctx)
if err != nil {
	return fmt.Errorf("check database connection: %w", err)
}
```

## Errors and diagnostics

- Return expected failures as errors. Reserve `panic` for genuine programmer errors or impossible internal invariants, not invalid input or unavailable services.
- Preserve useful causes with `%w`. Add context at meaningful operation boundaries, not at every pass-through function.
- Use `errors.Is` and `errors.As` for classification rather than matching error strings. Prefer `errors.New` for static messages.
- Keep internal diagnostics separate from safe client messages. Do not discard causes merely to make an API error safe.
- Do not log raw driver/parser errors blindly: they may contain connection strings, SQL, imported text, or credentials. Redact or safely classify sensitive details before logging.
- Log a failure at the boundary responsible for handling it, rather than logging and returning it through every layer. Use structured attributes consistently.
- Do not label every shutdown failure as a timeout or every query failure as missing data. Classify the actual error.
- Do not use `log.Fatal` or `os.Exit` in application/library packages. Keep process exit at the executable boundary so cleanup can run.
- Do not silently discard errors. For best-effort cleanup, make the policy clear: preserve the primary failure, and report a cleanup failure when it affects correctness or recovery. Routine closure need not produce noisy logs.

```go
// Bad: the original failure is lost.
listener, err := net.Listen("tcp", cfg.HTTPAddr)
if err != nil {
	return nil, errors.New("cannot start server")
}

// Good: preserve the cause without copying arbitrary configuration values.
listener, err := net.Listen("tcp", cfg.HTTPAddr)
if err != nil {
	return nil, fmt.Errorf("start HTTP listener: %w", err)
}
```

## Context, resource ownership, and concurrency

- Accept `context.Context` as the first argument of cancellable operations and propagate it through backend I/O. Use request contexts in HTTP operations; do not replace them with `context.Background()` to suppress cancellation.
- Call the cancel function from `WithCancel`, `WithTimeout`, and related APIs. Do not store request contexts in long-lived structs.
- A separate bounded shutdown context is appropriate when the application context is already canceled. Detached background work requires explicit ownership and a real requirement.
- Make resource ownership clear: who opens, who closes, and when ownership transfers. Register cleanup promptly after successful acquisition.
- On partial initialization failure, close resources already acquired. Do not leak a pool, file, listener, or response body because a later constructor failed.
- For every goroutine, identify its owner, termination condition, cancellation path, error delivery, and who waits for it. Avoid fire-and-forget work.
- Bound parallelism and queues. A semaphore around HTTP calls does not by itself bound the number of waiting goroutines.
- Protect shared mutable state deliberately. Do not add a mutex or channel as a substitute for understanding ownership.
- Use synchronization primitives and events, not `time.Sleep`, to coordinate work. Do not hide races with delays.
- On shutdown, account for server/worker results and cleanup before dependencies are closed. Document any forced-shutdown limitations instead of claiming graceful completion unconditionally.

## HTTP boundaries

- Use standard `http.ServeMux` for ordinary routing. Do not grow a manual router from nested method/path checks or add a routing dependency without need.
- Keep HTTP decoding, validation, status mapping, and response construction at the transport boundary. Put substantial application operations outside the handler without inventing forwarding layers.
- Limit request bodies, validate inputs, and enforce authentication/authorization and cookie-mutation protections server-side. Client validation is not a security boundary.
- Set server and client timeouts appropriate to their operations. Consider long-running imports or downloads rather than copying timeout values indiscriminately.
- Reuse clients/transports where appropriate, close response bodies, check response statuses, and limit reads from untrusted responses.
- Distinguish serialization errors from network-write failures. For small non-streaming JSON responses, serialize before committing the status when practical.
- Once headers or body have been sent, do not attempt to replace the response with a second JSON error. Handle write failures without recursively writing another error response.
- Recovery is a last-resort transport boundary, not normal error handling. Preserve useful panic diagnostics under the logging policy, and define behavior for an already-started response. Never send stack traces to clients.
- Avoid bespoke response-writer wrappers unless required. If one is necessary, preserve the capabilities the actual handler needs rather than assuming it is transparent.

## SQL, migrations, and transactions

- Use explicit SQL, `pgx`, `sqlc`, and migrations as selected by the project. Do not add a second ORM/query stack.
- Treat schema/query inputs as the source of truth. Regenerate derived code; never patch generated files manually.
- Keep generation reproducible from a clean checkout. Follow the repository's policy on committing generated output and document required generation commands.
- Parameterize values. Validate/allowlist any dynamic SQL structure that cannot be represented by parameters; never interpolate untrusted identifiers or fragments.
- Let the atomic application operation determine the transaction boundary. Ensure every participating query uses the transaction, not the outer pool.
- Check commit failures, expected affected-row counts, and row iteration errors when using low-level APIs. Register rollback cleanup and distinguish it from successful commit.
- Protect concurrent invariants with constraints and an appropriate transaction strategy. A preliminary existence check alone does not prevent races.
- Keep transactions bounded; avoid unrelated network calls or lengthy processing while holding locks unless the operation explicitly requires it.
- Test migrations and transactional constraints against a disposable database, never personal data. Do not add fake product schema or no-op feature implementations to suggest completeness.

## Tests and verification

- Test observable behavior and invariants, not private function structure or incidental call order.
- Add a regression test for a bug when feasible. Do not weaken assertions, suppress errors, or delete coverage to make a check pass.
- Cover relevant invalid input, boundaries, cancellation, failure cleanup, retries, and concurrent/stale updates. Not every function needs every test category.
- Use table-driven tests for genuinely related cases, descriptive subtest names, `t.Helper` for test helpers, and `t.Cleanup` for owned resources where suitable.
- Use `httptest` for HTTP behavior and disposable PostgreSQL integration tests for database-specific behavior. Mocks do not establish migration or transaction correctness.
- Do not introduce an interface and mock solely to test trivial delegation. Prefer the smallest meaningful boundary.
- Make time-dependent tests deterministic with controlled clocks/events. Use bounded waits only where actual integration behavior requires them, not long sleeps as assertions.
- Use `t.Parallel()` only when fixtures and mutable state are isolated. Do not call `t.Fatal`/`FailNow` or equivalent fatal assertions from handler/worker goroutines; report results back to the test goroutine.
- Run the affected tests and the Go checks required by `AGENTS.md`: `go test ./...`, `go vet ./...`, and `go build ./...` once packages exist. Use race checks when supported and relevant.
- Use normal dependency tooling, such as `go mod tidy` when dependencies change, and inspect its diff. Do not hand-maintain checksums or `indirect` annotations.
- Report checks actually run and skipped checks with reasons. Formatting or a successful build is not proof of working HTTP behavior, persistence, or browser interactions.

## TypeScript guidance when frontend code exists

This section does not authorize creating frontend scaffolding or installing a formatter now. Follow the actual package scripts and configuration when they exist. Use the [frontend skill](frontend.md) for UI-specific requirements.

- Use one agreed formatter and lint configuration. Do not reproduce inconsistent quote, semicolon, or JSX-wrapping styles from reference projects, and do not silently select new tooling in an unrelated task.
- Keep strict, meaningful types. Use `unknown` plus narrowing at untrusted boundaries; do not bypass contracts with broad `any`, unjustified assertions, non-null assertions, or suppressed diagnostics.
- Static TypeScript types do not validate network responses or imported data. Validate boundaries using the project's chosen approach without building a speculative universal validation framework.
- Keep transport contracts aligned with the backend. Regenerate contract-derived types rather than hand-editing generated output or maintaining divergent copies.
- Separate persisted server data, editable drafts, and transient interaction state. Do not duplicate derived values in independent state without a concrete reason.
- Keep components and hooks cohesive. Extract actual reusable behavior, not a wrapper around every built-in hook or a generic component with speculative options.
- Use effects to synchronize with external systems, not to compute values that can be derived during rendering. Clean up subscriptions, timers, and requests.
- Propagate cancellation with `AbortController` where appropriate and prevent stale responses from overwriting newer state. Cancellation alone is not always sufficient to resolve ordering races.
- Expose loading, error, and empty states. Handle rejected promises deliberately rather than only logging them.
- Apply the same magic-value policy to timeouts, limits, status codes, and defaults. Keep obvious JSX text, object keys, and small fixtures inline when naming adds no meaning.
- Verify behavior with the repository's actual type checks, tests, lint/format checks, and production build. Do not invent script names or claim unit tests prove browser selection, panel transitions, or TBRL behavior.

## Final self-review

Before presenting the work, check:

1. Can a reviewer follow the happy path and error paths without unpacking compressed statements or chasing forwarding layers?
2. Are behavioral values explained by meaningful names or configuration, without a new constants/configuration dumping ground?
3. Are error causes, safe client messages, and sensitive diagnostics handled separately?
4. Are cancellation, resource ownership, goroutine termination, and shutdown results accounted for?
5. Are atomic invariants protected in the database and covered at the right test boundary?
6. Does every new interface, helper, export, package, dependency, and setting solve a present problem?
7. Are generated code, contracts, documentation, and verification commands consistent with the implementation?
8. Does the completion report distinguish verified behavior from assumptions, limitations, and unavailable checks?
