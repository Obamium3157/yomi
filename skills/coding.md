---
name: maintainable-code
description: Use when implementing or reviewing Yomi code. Follow readable, idiomatic Go style, meaningful local decomposition, pure computation with explicit effect boundaries, minimal architectural layers, and scenario-focused tests. Review readability separately from technical verification. Apply the TypeScript guidance when frontend code exists without introducing tooling or infrastructure in advance.
---

# Maintainable Code for Yomi

Write direct, readable code for the current task. Use named operations to make intent visible and keep technical details out of the reader's way. Additional architectural layers, dependencies, and configuration options need a current responsibility; useful local decomposition does not require architectural justification or multiple callers.

Prefer the simplest correct implementation that a reviewer can follow locally. Readability comes from clear intent, cohesive operations, and explicit contracts, not from minimizing function length or maximizing the number of named steps.

## Authority and scope

- Follow [AGENTS.md](../AGENTS.md), the current task, and the relevant specifications. This skill complements them; it does not redefine product behavior or the selected stack.
- Preserve existing user changes. Inspect the affected implementation before editing; do not turn a focused task into a repository-wide cleanup.
- Use [technical decisions](../docs/technical-decisions.md#selected-implementation-choices) and [module boundaries](../docs/architecture.md#module-boundaries). Do not introduce a framework to express boundaries that ordinary packages and functions already express.
- The style guidance is defined here: expanded blocks, logical whitespace, keyed literals, readable calls, cohesive domain operations, and early returns. Name transformation steps when doing so explains their meaning; do not mechanically extract them into helpers. No external reference project is required.
- Adapt Clean Code principles to Go: clear intent, single responsibilities, cohesive packages, and explicit effects. Do not import class hierarchies, getters/setters, exception-oriented patterns, or arbitrary function-length, parameter-count, and assertion-count limits.
- Examples below illustrate local choices, not mandatory application scaffolding. Adapt names and signatures to actual contracts.

## Go formatting

### Requirements and preferences

- **Required:** run `gofmt`, preserve correctness and contracts, handle errors, and make resource ownership explicit. Formatting preferences never justify weakening these requirements.
- **Default choices:** prefer early returns, concrete types, and explicit dependencies unless the actual operation calls for another design.
- **Situational choices:** line breaks, blank lines, and helper extraction must improve readability in context. Do not treat them as quotas or optimize for visual uniformity at the expense of a cohesive operation.

### Do

- Run `gofmt` on changed Go files. Let it own tabs, alignment, spacing, and import ordering within groups.
- Expand control-flow blocks, especially error checks, even when the body is short.
- Separate logical stages with a blank line: initialization, validation, transformation, persistence, and response construction. Keep an operation next to its error check.
- Use keyed struct literals for application configuration and nontrivial records. Expand literals with multiple behavioral settings to one field per line.
- Break long calls into one argument per line with a trailing comma when that makes them easier to scan. Use the same approach for long signatures when necessary.
- Keep short, obvious expressions and small literals compact when readable. There is no mandatory line count or mechanical line-length limit.
- Group imports consistently: standard library, local module packages, then third-party dependencies, separated by blank lines. This ordering is a project convention, not a Go language requirement; `gofmt` sorts within groups but does not choose these groups. Do not manually align imports or add unexplained groups.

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
- Names must reveal effects: use operations such as `Load`, `Save`, and `Delete` honestly. A query or predicate must not unexpectedly save data, change learning status, or mutate its inputs. Keep queries and commands distinct where useful; a command may still return the object it created or updated.
- Use conventional initialisms: `HTTP`, `URL`, `ID`, `JSON`. Avoid repeating the package name in exported identifiers.
- Short names such as `ctx`, `err`, `r`, `w`, and `tx` are appropriate in a small, clear scope. Wider scopes need names that explain what a value represents.
- Keep packages cohesive around an actual responsibility. Avoid catch-all `utils`, `common`, `helpers`, or `constants` packages.
- Export only what a real caller outside the package needs. Do not expose implementation details for hypothetical reuse.
- Give independently meaningful steps names so their callers express intent rather than implementation details. Reuse is one reason to extract a function, not a prerequisite.
- Keep related code together; neither one file per type nor a single giant file is a goal.
- Comments explain contracts, reasons, constraints, and non-obvious behavior. Do not narrate assignments or attach boilerplate descriptions to every private function.
- Prefer a clearer name or simpler code over a comment explaining an obscure implementation. Document exported contracts where needed, keep comments accurate, and remove obsolete commented-out code rather than preserving dead implementations.
- Keep one source of truth for each business rule. Do not unify superficially similar code that has different responsibilities or reasons to change; a little duplication is better than a misleading abstraction.

## Functions and control flow

- Each function performs one discrete, cohesive task that its name can describe precisely. Do not combine independent computation, persistence, notification, and HTTP presentation responsibilities in one implementation.
- Coordinating a coherent application operation is itself one task. Input checks, error handling, and cleanup of owned resources do not automatically constitute additional responsibilities.
- Extract a function when its name captures an independently understandable step and lets the caller omit details that are not needed to follow the operation. One caller is enough: validators, command execution, fixture setup, and invariant assertions can all be useful single-use helpers.
- Keep one level of abstraction within a function. An orchestrator should read as meaningful steps, not alternate between business policy, byte manipulation, SQL, and transport details. Separate route registration from substantial handler bodies, command dispatch from command execution, and configuration assembly from substantial field validation.
- Judge extraction by the resulting caller and helper together: the caller should be easier to follow, and the helper should have a precise contract. Keep a short cohesive loop or resource lifecycle inline when its details remain clearer there. Neither fewer helpers nor more helpers is a goal.
- Local functions, methods on a small concrete type, and meaningful test helpers are not architectural layers. Introduce a private handler type when several handlers share actual dependencies; this does not require a service, repository, interface, or dependency container.
- Where practical, place private implementation steps below their caller so the operation reads top-down. Preserve useful grouping of related methods rather than mechanically reordering files.
- Prefer early returns for errors and invalid cases. Avoid an unnecessary `else` after a terminating branch, and keep the successful path minimally nested.
- Keep complex computation out of conditions and `if` initializers when it obscures the operation. Ordinary short Go initializers remain appropriate. Use intermediate variables to explain meaning, not merely to rename an obvious expression.
- Pass only the arguments an operation needs. Group genuinely related inputs into a meaningful domain type; do not introduce a parameter struct solely to hide a long signature. A leading `ctx` does not justify a parameter object.
- Avoid boolean flags that switch between distinct operations, such as `Save(term, true)`. Prefer separate operations or a meaningful mode type when modes genuinely share one contract. Ordinary boolean domain data is not prohibited.

## Purity and explicit effects

### Pure computation by default

- Prefer pure functions for calculations, transformations, validation, and business rules: results depend on explicit inputs, and execution does not change observable external state.
- Do not hide database/file/network I/O, logging, clock reads, random generation, environment reads, or mutable global configuration inside computational helpers. Pass the required data, time, settings, or random values explicitly.
- Do not mutate caller-owned maps, slice backing arrays, pointed-to objects, or receiver state in a function presented as pure. Passing a struct by value does not copy its referenced data. Make ownership and any intentional mutation explicit in the contract.
- Local variables, a local `strings.Builder`, and mutation of newly allocated, unshared collections are compatible with purity. Returning an `error` is also compatible with purity. Preserve relevant nil/empty and ownership semantics in results.
- Database reads are impure too: their results depend on external state. Hiding I/O, a clock, or mutations behind an interface or callback does not make the caller pure.

### Pure core, effectful boundaries

- Prefer loading inputs, computing a result in a pure core, and applying changes at an explicit boundary. Keep effectful operations single-purpose even when they cannot be pure.
- Correctness takes precedence over moving all reads ahead of computation. Keep reads, locks, concurrency checks, and writes within the transaction required by the invariant; call pure decision logic inside that transaction where appropriate.
- Do not add an effects framework, unnecessary interfaces, speculative layers, or expensive deep copies merely to claim formal purity. Explicitly owned mutable algorithms, streaming, and resource lifecycle operations may justify impurity.
- Purity is a design tool, not a goal that overrides a straightforward Go implementation. Do not introduce a planner, callback protocol, or intermediate representation unless it simplifies actual business logic or testing. A short operation may reasonably keep computation beside I/O when extracting it would add indirection without clarifying a meaningful rule.

### Report significant effect decisions

For new or substantially changed decisions about effects, ownership, transaction boundaries, or resource/concurrency lifecycles, include a concise implementation → alternatives → decision entry in the completion report. The unit of reporting is the meaningful boundary decision, not each impure function.

Report changes to who owns state/resources, I/O ordering or atomicity, cancellation/termination guarantees, or how an external system is integrated. Moving existing code into named functions without changing those properties does not create a new boundary decision.

1. **Implementation:** identify the boundary and relevant owning functions, external dependencies, effects, and caller-visible mutations.
2. **Alternatives:** compare realistic ways to eliminate or isolate those effects, and their costs. For an inherently effectful contract, compare actual ownership or boundary designs instead.
3. **Decision:** explain why the chosen design best preserves correctness, atomicity, ownership, performance, and maintainability as applicable.

Routine handlers, test helpers, and local extraction within an unchanged ownership model do not need individual entries or an exhaustive function inventory. Introducing an ordinary I/O call is not by itself a reason to compare hypothetical architectures. When there is no significant new effect decision, state that briefly rather than manufacture a comparison.

Explain real tradeoffs rather than rely on labels such as "simpler" or "idiomatic." Keep durable, non-obvious constraints near their owning code or relevant documentation. Do not add repetitive impurity comments or a permanent completion-report file unless the task calls for one. Reporting must not discourage useful decomposition or dictate function boundaries; effects and ownership still need explicit contracts even when no report entry is needed.

Example report:

> **Implementation — `UpdateFamilyStatus`:** reads and updates PostgreSQL rows in one transaction. **Alternatives:** compute changes from a snapshot outside the transaction, or load a protected state inside the transaction and call a pure planner there. **Decision:** use the second design to isolate status rules without introducing stale-snapshot races or losing atomic writes. The outer function remains impure as the transaction owner.

## Local readability references

Inspect the relevant current implementation before extending it. These files demonstrate specific structural choices, not mandatory scaffolding or blanket approval of their behavior:

- [HTTP handlers](../internal/httpapi/handler.go): `NewHandler` assembles dependencies and routes; named methods implement operations on a small private type. Shared response construction has meaningful names and typed payloads.
- [Configuration](../internal/config/config.go): `Parse` assembles settings through named validation and parsing steps. In particular, `validateHTTPAddr` and `validateDatabaseURL` are independently understandable pure checks. `overrideTimeout` explicitly mutates its target; do not describe all configuration helpers as pure.
- [Command entry point](../cmd/yomi/main.go): separate command execution functions keep dispatch readable. This is a decomposition reference, not a requirement to load all server settings before choosing a command.
- [Contract test](../api/contract_test.go): the scenario names document loading, operation assertions, server setup, and HTTP assertions; helper implementations live below it.
- [Shutdown tests](../internal/app/app_test.go): fixtures hide socket/client setup while tests retain the meaningful order of request, shutdown, release, and completion events. Preserve explicit cancellation, bounded waits, and cleanup ownership when adapting the pattern.

Adopt the relevant structure, not every implementation detail. Continue to assess error diagnostics, configuration scope, concurrency guarantees, and verification strength independently. Existing fixed-message redaction is not a policy to erase all useful diagnostics, and a readable test is not proof of an invariant it does not actually exercise.

### Before and after: configuration validation

Before: parsing and a dense policy condition interrupt configuration assembly.

```go
u, err := url.Parse(cfg.DatabaseURL)
if err != nil || (u.Scheme != "postgres" && u.Scheme != "postgresql") || u.Hostname() == "" || u.Path == "" || u.Path == "/" || u.Fragment != "" {
	return Config{}, errors.New("DATABASE_URL must be a postgres:// or postgresql:// URL with a host and database name")
}
```

After: the caller expresses a field-validation step. The helper owns that check's details; it need not have another caller to earn its name.

```go
if err := validateDatabaseURL(cfg.DatabaseURL); err != nil {
	return Config{}, err
}
```

See `validateDatabaseURL` in the configuration reference for the implementation: explicit parsing, named scheme/database predicates, and safe validation errors. The URL check is not a substitute for driver validation, and its contract does not include I/O.

### Before and after: HTTP registration

Before: the constructor builds several closures, captures shared dependencies, and interleaves their bodies with route registration. Finding the routes requires reading unrelated request-handling details.

After: the registration section from `NewHandler` reads as a route list:

```go
mux := http.NewServeMux()
h.handleGet(mux, livePath, h.live)
h.handleGet(mux, readyPath, h.ready)
mux.HandleFunc("/", h.notFound)
```

The named readiness method in the HTTP reference retains its cohesive lifecycle: derive the request deadline, register cancellation, check the dependency, and construct the response. Those details no longer interrupt route registration. This excerpt uses the private type and helpers in that file; it is not a standalone package. The useful change is separation of registration and execution, not creation of a new application layer.

### Before and after: a test scenario

Before: one test body parses the document, walks operation metadata, constructs a logger/server, sends HTTP requests, and inspects responses. Setup details obscure what is being tested.

After: the scenario from the contract test states those responsibilities directly:

```go
func TestContractHealthOperations(t *testing.T) {
	contract := loadContract(t)

	for _, path := range []string{"/health/live", "/health/ready"} {
		assertHealthOperations(t, contract, path)
	}

	server := newHealthyServer(t)
	for path := range contract.Paths.Map() {
		assertHealthyHead(t, server, path)
	}
}
```

The helpers use `t.Helper`; the server fixture registers `t.Cleanup`. Helpers hide mechanics, while the test retains its inputs, operations, and invariant names. This extraction improves the scenario even though some helpers have only one call site. It does not expand coverage: document validation and successful HEAD checks still do not establish that all response bodies match their schemas.

### Before and after: a dense test case

Before: several independently meaningful inputs and expectations compete on one line.

```go
{name: "ready", method: http.MethodGet, path: "/health/ready", status: http.StatusOK, checks: 1},
```

After: each field is visible without scanning across the entire case.

```go
{
	name:   "ready",
	method: http.MethodGet,
	path:   "/health/ready",
	status: http.StatusOK,
	checks: 1,
},
```

These are table-entry fragments, not standalone declarations. Small obvious cases may remain compact; expand cases when comparing their inputs and expectations otherwise becomes work. Keep failure messages specific enough to identify which expectation failed.

## Idiomatic Go contracts

- Use short, meaningful receiver names consistently for a type, not `this` or `self`.
- Choose pointer or value receivers according to mutation, identity, copy cost, and method-set requirements. Avoid inconsistent receiver choices without a reason. Never copy a value containing a mutex or other state that must not be copied after use.
- Do not use pointers mechanically for every struct, argument, or return value. Use them when mutation, identity, optionality, or copy cost warrants it; a pointer is not a general performance improvement.
- Make the zero value useful where practical. Add a constructor to establish required dependencies or invariants, not automatically for every struct.
- Prefer returning concrete types unless a real API contract requires an interface. Accept a small existing interface when the consumer genuinely needs that behavior.
- When returning an interface, especially `error`, return a genuine `nil` for absence or success. An interface containing a typed nil pointer is not nil; do not accidentally return one as a successful result.
- Distinguish nil from empty slices/maps when absence, JSON representation, or mutation behavior matters. Do not allocate empty collections mechanically or normalize away a meaningful distinction.
- Pass dependencies explicitly. Do not hide mutable application dependencies in package globals or `init()` functions; initialize them at the owning boundary.
- Prefer ordinary loops over generic `Map`/`Filter` helper chains when the loop makes control flow, allocation, or error handling clearer. Use standard-library operations from packages such as `slices`, `maps`, and `strings` when they express the actual intent more directly; preserve ownership and nil/empty contracts.
- Document exported APIs with Go doc comments that start with the declared name. Explain relevant ownership, mutations, cancellation, and concurrency guarantees rather than repeating the signature. Do not claim concurrent safety unless the implementation and its dependencies support it.

## Behavioral values and configuration

Minimize magic values, not all literals. Give a value a name when the name explains a policy, constraint, unit, protocol meaning, or domain concept.

- Name timeouts, limits, buffer sizes, retry intervals, thresholds, and defaults when they express policy, a contract, or a non-obvious constraint. A local implementation detail, such as a small temporary slice's initial capacity, may stay inline when naming it adds no meaning.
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
- Safe logging must remain useful: retain the operation and safe classified attributes such as cancellation, deadline, network-error category, or SQLSTATE when available. Replacing every failure with one fixed message is not sufficient diagnostic design. Test both secret exclusion and preservation of useful classification where relevant.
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
- Treat tests as maintained code: use readable scenarios, isolated fixtures, clear assertions, and the same meaningful naming and decomposition as production code. Do not impose one assertion per test; assert the coherent behavior under test.
- Separate scenario intent from supporting mechanics. Use named fixtures and invariant assertions to hide connection setup, server construction, document loading, or detailed response inspection when those details obscure the scenario. Repetition is not required to justify a test helper.
- Keep important inputs, actions, and event ordering visible in the test. For asynchronous tests, hide listener/client mechanics but show when a request starts, shutdown begins, work is released, and completion is observed. Helpers must make cleanup, cancellation, and bounded waiting reliable rather than silently hide their absence.
- For pure helpers, test representative results and error cases, and verify that caller-owned input remains unchanged where aliasing or accidental mutation is a risk. Include nested maps, slices, or pointers when shallow-copy mistakes are plausible; repeatability alone does not establish purity.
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

Complete implementation, technical verification, and readability review as distinct passes within the task. Before finishing, inspect the full changed diff separately for readability; passing checks and `gofmt` are necessary but not sufficient. Follow relevant local references, separate setup from execution and registration from implementation, and keep test scenarios distinct from supporting mechanics. Fix readability issues within the authorized scope, preserve behavior and coverage, and rerun affected checks if code changes. A concise completion summary does not require compressed code.

Check:

1. Can a reviewer follow the happy path and error paths without unpacking compressed statements or chasing forwarding layers?
2. Are behavioral values explained by meaningful names or configuration, without a new constants/configuration dumping ground?
3. Are error causes, safe client messages, and sensitive diagnostics handled separately?
4. Are cancellation, resource ownership, goroutine termination, and shutdown results accounted for?
5. Are atomic invariants protected in the database and covered at the right test boundary?
6. Does each helper give a meaningful step a name or otherwise simplify its caller, even if it has only one caller? Does each architectural layer, interface, export, package, dependency, and setting solve a present problem?
7. Are generated code, contracts, documentation, and verification commands consistent with the implementation?
8. Does the completion report distinguish verified behavior from assumptions, limitations, and unavailable checks?
9. Does each function perform one discrete task at a consistent abstraction level, without artificial fragmentation or unnecessary nesting?
10. Is computational logic pure where practical, with explicit inputs and no hidden effects or mutation of caller-owned data? Are transaction and ownership guarantees preserved?
11. Does the completion report explain significant new or changed effect/ownership decisions with realistic alternatives, without an inventory of routine impure functions or repetitive justification for local extraction?
12. Do names, receivers, signatures, zero values, and nil/empty contracts look natural in Go? Are queries and predicates free of unexpected mutations?
13. Are business rules defined once, comments focused on contracts and reasons, dead code removed, and tests checking relevant non-mutation guarantees?
14. Have formatting, helper extraction, and purity made the operation easier to follow, rather than producing mechanical wrapping, fragmented control flow, or speculative planning layers?
15. Can route/command/configuration assembly and each test scenario be understood without reconstructing intent from embedded low-level details? Are the important steps still visible rather than hidden behind vague helpers?
