# Agent instructions for Yomi

## Read before changing code

Yomi is a personal, Japanese-first, multilingual reading application. The repository contains a Go backend runtime, single-account authentication/recovery, persisted timezone preferences and internal language profiles, PostgreSQL development/verification infrastructure, specifications, a visual reference, and coding/frontend skills. The reading-product modules and frontend are not yet implemented. Do not describe planned features as working functionality.

Read the relevant specifications before implementing a feature:

- [Requirements](docs/requirements.md): product scope and exclusions.
- [Architecture](docs/architecture.md) and [technical decisions](docs/technical-decisions.md): module boundaries and selected stack.
- [Domain model](docs/domain-model.md): identities, relationships, and source ranges.
- [Reader](docs/reader.md): selection, editing, and interaction rules.
- [Statistics](docs/statistics.md): read-credit and translation-display counting policies.
- [Frontend design](docs/frontend-design.md): authoritative visual direction and frontend review criteria.
- [Roadmap](docs/roadmap.md) and [open questions](docs/open-questions.md): delivery order and unresolved details.

The user's current instructions and agreed scope take precedence over generic skill defaults. Do not silently settle product ambiguities affecting persisted data, status propagation, or statistics; identify the conflict and ask a focused question. For ordinary implementation details, use the simplest consistent choice and document material assumptions.

## Scope and change discipline

- Inspect existing files and relevant working-tree changes first. Preserve user work; never reset, discard, or overwrite unrelated edits.
- Make focused changes consistent with surrounding code. Avoid opportunistic refactoring, reformatting unrelated files, or speculative frameworks.
- Keep dependencies minimal. Explain any new dependency or service; ask before changing the agreed stack, adding major infrastructure, installing global tools/hooks, or accessing paid/external services.
- Do not add dummy implementations or inactive controls for deferred features. Audio, AI, AnkiConnect, mobile layouts, and RTL-script support are future work; TBRL is in MVP.
- Do not create additional agents, skills, configuration, or delegated work unless the user requests it or an applicable instruction explicitly requires it within the authorized scope.
- Keep documentation, UI copy, and code identifiers in English; user notes/content may use any language. Respond to the user in their conversation language.
- Update the relevant documentation when implemented behavior, API contracts, setup, or verification commands change. Do not turn a proposal into an accepted decision without authorization.

## Implementation conventions

- Read the project-local [coding skill](skills/coding.md) before implementing or reviewing code. Follow its meaningful local decomposition, purity, explicit-effect, and idiomatic Go requirements. Report significant new or changed effect, ownership, transaction, or resource-lifecycle decisions using implementation → alternatives → decision; routine impure functions and local helper extraction do not require individual reports.
- Follow the stack in [technical decisions](docs/technical-decisions.md#selected-implementation-choices) and module boundaries in [architecture](docs/architecture.md#module-boundaries). Preserve the Go module name `yomi`; avoid interfaces or layers without a concrete purpose.
- Propagate request contexts and cancellation through backend I/O. Handle and wrap errors with useful internal context; return safe, actionable client errors without leaking SQL, secrets, or stack traces.
- Use parameterized SQL, explicit migration files, and transactions for family-status changes and other multi-record invariants. Test migrations against a disposable database, never personal data.
- Treat SQL/schema and other generator inputs as the source of truth. Regenerate derived code with the selected tool rather than editing generated output by hand; do not introduce a second query/ORM stack.
- Keep TypeScript types meaningful; do not use broad `any`, suppressed errors, or type assertions merely to bypass incorrect contracts. Keep frontend/backend contracts aligned.
- Treat imported text, dictionary archives, Markdown, definitions, and URLs as untrusted. Validate limits and paths, sanitize supported rich content, enforce authentication server-side, and protect cookie-authenticated mutations.
- Never commit credentials or put server secrets/session tokens in frontend bundles or browser local storage. Do not log sensitive user content or authentication data unnecessarily.

## Reader and vocabulary invariants

- Read the [domain model](docs/domain-model.md) before changing persistence or analysis: immutable canonical text, code-point ranges, grapheme-safe selection, occurrence-specific identity, parent/status invariants, and preservation of manual data are mandatory.
- Read [reader behavior](docs/reader.md) for arbitrary selection and local/global editing scope; never anchor annotations solely to tokens, pages, or DOM markup.
- Read [statistics](docs/statistics.md) before changing tracking/events: deduplicate credits/displays, keep lookup independent of vocabulary saves, and never change statuses through reading/reporting. Preserve history and settings through dictionary removal and backup/restore.

## Frontend work

Read [docs/frontend-design.md](docs/frontend-design.md) and the project-local [skills/frontend.md](skills/frontend.md) before UI implementation or review. Yomi's requirements and visual direction take precedence over generic Anti-Slop advice; the local checklist is adapted to this project and does not require other skills.

- Follow the design document for reference matching, calm palette, minimal animation, shared theme, custom reader, and desktop/TBRL scope. Keep explicit Save/Cancel and dirty-edit protection; verify non-happy-path and accessible states.
- Tool/skill references do not establish availability or authorize installation, asset generation, or delegation. Report unavailable checks honestly.

## Verification and completion

- Before finishing, review the changed diff separately for readability. Follow the relevant local code references in the coding skill; separate setup from execution, registration from implementation, and test scenarios from supporting mechanics. Passing checks and `gofmt` are necessary but not sufficient; a concise summary is not a request for compressed code. Keep this pass within the task's scope and rerun affected checks if code changes.
- For a bug fix, add a focused regression test demonstrating the failure where feasible. Explain any gap rather than weakening assertions or deleting coverage to make a check pass.
- Test affected domain logic and failure cases. Add database integration tests for transaction/constraint behavior and browser tests for actual selection, panel transitions, and TBRL; unit tests or screenshots alone do not prove these interactions work.
- Keep timing-dependent tests deterministic: control clocks/events for visibility, idle periods, deduplication, and weekly boundaries instead of depending on long real-time waits.
- Format changed Go files with `gofmt`. Once Go packages exist, run the relevant package tests plus `go test ./...`, `go vet ./...`, and `go build ./...` as appropriate; use race checks when supported and relevant.
- Once a frontend exists, inspect its actual package scripts and lockfile, then run its formatter/linter, TypeScript checks, tests, and production build. Do not invent script names, replace lockfiles, or claim commands exist before they do.
- Regenerate/type-check contracts and SQL code when their inputs change. When Docker/migrations change, verify the actual configuration, fresh setup, and persistent-data behavior in a safe environment.
- For documentation-only changes, check local links and consistency; do not present that as application or browser testing. Record concrete runnable commands here when infrastructure exists.
- Report checks actually run and their outcomes, plus skipped checks and reasons. A successful build, mock, placeholder, or untested visual guess is not proof of an end-to-end feature. Keep the final summary concise and name affected paths.

### Backend verification commands

- `go test ./...`, `go vet ./...`, `go build ./...`; use `go test -race ./...` where supported.
- `go run github.com/sqlc-dev/sqlc/cmd/sqlc@v1.30.0 generate`; commit regenerated `internal/database/dbsql` files with their SQL inputs.
- `go run github.com/getkin/kin-openapi/cmd/validate@v0.133.0 api/openapi.yml` validates the initial contract.
- `docker compose -p yomi-integration -f compose.test.yaml up --abort-on-container-exit --exit-code-from test` runs tests with disposable PostgreSQL; then `docker compose -p yomi-integration -f compose.test.yaml down` removes the test containers. Integration tests skip without `TEST_DATABASE_URL`; see [backend development](docs/backend-development.md).
