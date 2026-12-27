---
name: maintainable-code
description: Use when implementing or reviewing Yomi code. Follow readable, idiomatic Go style, single-purpose functions, pure computation with explicit effect boundaries, justified impurity, minimal abstractions, and behavior-focused tests. Apply the TypeScript guidance when frontend code exists without introducing tooling or infrastructure in advance.
---

# Maintainable Code for Yomi

Write direct, readable code for the current task. Every additional type, helper, layer, dependency, and configuration option must have a concrete responsibility that justifies its complexity.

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
- Keep functions focused, but do not split a cohesive algorithm into tiny forwarding helpers merely to shorten it. Extract meaningful operations, not arbitrary line ranges.
- Keep related code together; neither one file per type nor a single giant file is a goal.
- Comments explain contracts, reasons, constraints, and non-obvious behavior. Do not narrate assignments or attach boilerplate descriptions to every private function.
- Prefer a clearer name or simpler code over a comment explaining an obscure implementation. Document exported contracts where needed, keep comments accurate, and remove obsolete commented-out code rather than preserving dead implementations.
- Keep one source of truth for each business rule. Do not unify superficially similar code that has different responsibilities or reasons to change; a little duplication is better than a misleading abstraction.

## Functions and control flow

- Each function performs one discrete, cohesive task that its name can describe precisely. Do not combine independent computation, persistence, notification, and HTTP presentation responsibilities in one implementation.
- Coordinating a coherent application operation is itself one task. Input checks, error handling, and cleanup of owned resources do not automatically constitute additional responsibilities.
- Keep a cohesive operation inline when extraction would only move code elsewhere. Extract a helper when its name expresses a meaningful concept and reduces the reader's cognitive load. An ordinary loop, validation check, or result construction does not need its own function merely because it is a separate step.
- Keep one level of abstraction within a function. An orchestrator should read as meaningful steps, not alternate between business policy, byte manipulation, SQL, and transport details. Extract operations with a real purpose, not arbitrary line ranges or every statement.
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

### Required impurity report

For every new or substantially changed impure function, the completion report must include:

1. **Implementation:** name the function and identify its external dependencies, effects, and caller-visible mutations.
2. **Alternatives:** compare realistic ways to eliminate or isolate those effects, and their costs. If purity is genuinely impossible for the operation's contract, explain why and compare boundary designs instead.
3. **Decision:** explain why the chosen design best preserves correctness, atomicity, ownership, performance, and maintainability as applicable.

"Simpler," "idiomatic," or "needs a database" without a concrete comparison is not sufficient. Distinguish an inherently effectful contract from a pure alternative rejected for a documented cost. Several functions may share an entry only when all are named and the same reasoning applies. Keep durable, non-obvious constraints near the code as well; do not add repetitive impurity comments to every I/O call. If no such functions changed, state that briefly in the completion report.

Keep the report proportional: routine I/O boundaries usually need only a short implementation → alternatives → decision entry, grouped under the rule above where appropriate. Discuss substantive tradeoffs, not hypothetical architectures introduced solely to populate the report. The reporting requirement is not a reason to add code or change otherwise clear function boundaries.

Example report:

> **Implementation — `UpdateFamilyStatus`:** reads and updates PostgreSQL rows in one transaction. **Alternatives:** compute changes from a snapshot outside the transaction, or load a protected state inside the transaction and call a pure planner there. **Decision:** use the second design to isolate status rules without introducing stale-snapshot races or losing atomic writes. The outer function remains impure as the transaction owner.

### Cohesive operation example

This standalone teaching example checks an operator-controlled HTTP endpoint. It illustrates a concrete dependency, a cohesive effectful method, pure URL validation, and a table-driven test. It is not application scaffolding, a proposed Yomi healthcheck API, or a complete URL security policy. Do not use it to fetch user-supplied URLs: real consumers need their own SSRF protections, timeout configuration, redirect policy, and response-handling contract.

The caller supplies a reusable `http.Client` with appropriate timeouts and owns its transport lifecycle. `Check` owns and closes each response body; it reads no response content. The illustrative contract accepts only a final HTTP 200 response.

```go
package healthcheck

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"net/url"
)

// Checker checks operator-controlled endpoints using a caller-owned HTTP client.
// Client must be non-nil and configured before use; do not mutate it during checks.
type Checker struct {
	Client *http.Client
}

// Check reports whether the endpoint returns HTTP 200 after any client redirects.
// It does not read the response body and propagates ctx to the HTTP request.
func (c Checker) Check(ctx context.Context, rawURL string) error {
	endpoint, err := parseHTTPURL(rawURL)
	if err != nil {
		return fmt.Errorf("validate healthcheck endpoint: %w", err)
	}

	request, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint.String(), nil)
	if err != nil {
		return fmt.Errorf("create healthcheck request: %w", err)
	}

	response, err := c.Client.Do(request)
	if err != nil {
		return fmt.Errorf("request healthcheck: %w", err)
	}
	// Body content is unused; closing releases resources, and a close error does
	// not change the status-based result. Connection reuse is not guaranteed.
	defer response.Body.Close()

	if response.StatusCode != http.StatusOK {
		return fmt.Errorf("healthcheck returned HTTP %d", response.StatusCode)
	}

	return nil
}

func parseHTTPURL(raw string) (*url.URL, error) {
	if raw == "" {
		return nil, errors.New("URL is required")
	}

	parsed, err := url.Parse(raw)
	if err != nil {
		return nil, fmt.Errorf("parse HTTP URL: %w", err)
	}

	if parsed.Scheme != "http" && parsed.Scheme != "https" {
		return nil, errors.New("URL scheme must be HTTP or HTTPS")
	}

	if parsed.Hostname() == "" {
		return nil, errors.New("URL host is required")
	}

	return parsed, nil
}
```

`parseHTTPURL` performs no network access and mutates no caller-owned data. Its errors, and errors returned by the HTTP client, remain internal causes rather than automatically safe client messages or log entries.

Request construction, status checking, and cleanup deliberately remain inside `Check`: they form one short resource lifecycle. Extracting `makeRequest`, `checkStatus`, and `closeBody` would force the reader to chase helpers without isolating meaningful business rules. URL validation is separate because it has an independent input contract and useful failure cases.

The pure helper can be tested without a mock, network, or new interface:

```go
package healthcheck

import "testing"

func TestParseHTTPURL(t *testing.T) {
	tests := []struct {
		name    string
		raw     string
		wantURL string
		wantErr bool
	}{
		{name: "HTTPS endpoint", raw: "https://example.com/ready", wantURL: "https://example.com/ready"},
		{name: "HTTP endpoint with port", raw: "http://localhost:8080/ready", wantURL: "http://localhost:8080/ready"},
		{name: "empty input", wantErr: true},
		{name: "malformed URL", raw: "http://%", wantErr: true},
		{name: "unsupported scheme", raw: "ftp://example.com", wantErr: true},
		{name: "missing host", raw: "https:///ready", wantErr: true},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got, err := parseHTTPURL(tt.raw)
			if tt.wantErr {
				if err == nil {
					t.Fatal("expected an error")
				}
				if got != nil {
					t.Fatalf("URL = %v, want nil on failure", got)
				}
				return
			}

			if err != nil {
				t.Fatalf("parseHTTPURL() error: %v", err)
			}
			if got.String() != tt.wantURL {
				t.Errorf("URL = %q, want %q", got.String(), tt.wantURL)
			}
		})
	}
}
```

These tests establish only the parsing contract. Tests for `Check` would use `httptest` to cover success, non-200 responses, and cancellation; parser tests alone do not verify HTTP behavior.

Example completion entry:

> **Implementation — `Checker.Check`:** sends an HTTP request through the caller's client and closes the response body. **Alternatives:** move request execution to the caller, or keep it here with the complete response lifecycle. **Decision:** keep it here because checking a live endpoint inherently requires I/O; moving the call would split ownership without making the application operation pure. URL validation remains independently testable.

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

Before presenting the work, check:

1. Can a reviewer follow the happy path and error paths without unpacking compressed statements or chasing forwarding layers?
2. Are behavioral values explained by meaningful names or configuration, without a new constants/configuration dumping ground?
3. Are error causes, safe client messages, and sensitive diagnostics handled separately?
4. Are cancellation, resource ownership, goroutine termination, and shutdown results accounted for?
5. Are atomic invariants protected in the database and covered at the right test boundary?
6. Does every new interface, helper, export, package, dependency, and setting solve a present problem?
7. Are generated code, contracts, documentation, and verification commands consistent with the implementation?
8. Does the completion report distinguish verified behavior from assumptions, limitations, and unavailable checks?
9. Does each function perform one discrete task at a consistent abstraction level, without artificial fragmentation or unnecessary nesting?
10. Is computational logic pure where practical, with explicit inputs and no hidden effects or mutation of caller-owned data? Are transaction and ownership guarantees preserved?
11. Does the completion report identify every new or substantially changed impure function and compare implementation, realistic alternatives, and the reason for the decision?
12. Do names, receivers, signatures, zero values, and nil/empty contracts look natural in Go? Are queries and predicates free of unexpected mutations?
13. Are business rules defined once, comments focused on contracts and reasons, dead code removed, and tests checking relevant non-mutation guarantees?
14. Have formatting, helper extraction, and purity made the operation easier to follow, rather than producing mechanical wrapping, fragmented control flow, or speculative planning layers?
