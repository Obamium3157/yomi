# Architecture

Status: design specification. No application components described here have been implemented.

## Architectural direction

Yomi is a single-user Go modular monolith with a React frontend, deployed in Docker. Language processing and dictionary integrations are internal adapters rather than separate services.

Deployment direction:

```text
Browser: React application
          |
          | Same-origin HTTP API
          v
Go application
  - Single-user account and sessions
  - Library and reading progress
  - Reader and text annotations
  - Personal terms and parent relationships
  - Language profiles and analysis adapters
  - Dictionary sources and lookup adapters
  - Reading/lookup statistics and weekly reports
  - Backup and restore
          |
          +-- PostgreSQL
          +-- Persistent file storage, when needed
```

Go serves the compiled React/TypeScript frontend and a same-origin REST API documented with OpenAPI. Vite serves the frontend during development; Mantine supplies themed application controls and layout. Docker Compose runs Go and PostgreSQL on Linux; prefer a small Debian-based application runtime image. None of these application components exist yet.

## Frontend composition

Follow the user's supplied LingQ screenshot for visual structure and Lute v3 for term-editor functionality. Build a shared Mantine theme for typography, surfaces, spacing, and controls; reuse AppShell, Combobox, tables, dialogs, and inputs without introducing a second competing UI kit. The custom reader owns native source text, selection, annotation layers, and TBRL; do not make every token a heavy Mantine component.

Separate the reader surface, quick definition preview, full right-hand editor, and editor draft state. Exact names are implementation details, not a requirement for generic frameworks. A preview-to-panel expansion keeps its logical lookup identity. Form drafts are distinct from persisted vocabulary, lookup events, and source-range selection, so fetching or displaying a definition cannot silently save terms or parent relationships.

Support explicit Save/Cancel and dirty-edit protection for word changes, parent navigation, and closure. Term editing can modify global vocabulary while occurrence binding/notes target a source range; make that scope explicit in application operations and confirmations. Do not copy LingQ's promotional/audio/gamification/page controls into the agreed MVP. See [frontend design](frontend-design.md) for visual rules, selected library links, and recommended agent review guidance.

## Module boundaries

| Module       | Responsibility                                                                |
|--------------|-------------------------------------------------------------------------------|
| Account      | One persistent user identity, password login, and server-side sessions        |
| Library      | Documents, sections, import metadata, and reading progress                    |
| Languages    | Language profiles, display settings, and analyzer selection                   |
| Analysis     | Tokenization, morphological analysis, and candidate parent generation         |
| Dictionaries | Source configuration, dataset import, and lookup                              |
| Vocabulary   | Terms, parent relationships, learning states, and vocabulary notes            |
| Reader       | Text ranges, occurrence bindings, contextual notes, and reader-facing queries |
| Statistics   | Reading activity, vocabulary changes, translation-view events, weekly ranking |
| Backups      | Consistent archive creation, browser download, validation, and restoration    |

Modules should own their behavior and expose explicit operations. Avoid a generic framework or runtime plugin infrastructure before there is a concrete need.

## Language processing

The core must not depend on Kagome-specific token structures. A Japanese adapter maps Kagome output into a common analysis result containing source ranges and optional linguistic metadata.

Separate capabilities rather than assuming every analyzer provides everything:

- Token or segment boundaries.
- Sentence boundaries.
- Dictionary-form candidates.
- Readings and part-of-speech metadata.
- Parent-term suggestions for a selected span.

Japanese multi-token constructions require an additional interpretation step over Kagome output. Extracting the first token's dictionary form is not a general solution.

Parent suggestions prefill an editing form; they do not silently create permanent relationships. Store explicit choices and scoped dismissals separately from reproducible analyzer output.

An unsupported language must still allow text display, manual selection, term creation, notes, and manual parent assignment. Basic segmentation is a fallback, not a promise of linguistically correct tokenization.

## Text and coordinates

The immutable canonical section text produced by import is the source of truth. Tokens and term occurrences refer to source ranges; token IDs are not durable annotation anchors. Preserve the uploaded source separately for possible reimport.

Persist and exchange Unicode code-point offsets using half-open ranges `[start, end)`. Map Kagome/Go UTF-8 byte positions to code points and browser DOM UTF-16 positions to/from code points explicitly. Cache conversion indexes where useful. Grapheme boundaries govern user selection but are not the stored coordinate unit.

Display text must not be silently normalized or rewritten. Search normalization operates on separate lookup keys and must not invalidate original-text offsets. Normalization and case handling may differ by language.

Browser selection should respect user-perceived character boundaries, including combining marks. MVP rendering supports horizontal text and TBRL through `writing-mode: vertical-rl`; full RTL-script support is deferred, not prohibited by the data model.

## Content import and reader layout

Support pasted text, UTF-8 TXT, and text-based EPUB. EPUB import reads the package spine and extracts safe text from XHTML, retaining sections and paragraph order without loading scripts or reproducing publisher styling. Ignore images; image-only books require a later OCR workflow. Validate archive paths, expanded sizes, and entry counts.

Furigana cleanup precedes canonical text creation. Strip EPUB `rt`/`rp` content while preserving ruby base text; recognize explicit TXT annotation formats. Ambiguous parenthetical cleanup is optional and previewed. Do not remove ordinary kana or all parentheses heuristically.

MVP sections are continuous scrollable text, not discrete pages: vertical scrolling for horizontal text and horizontal scrolling for TBRL. Selection may cross paragraphs and viewport boundaries but not sections. Avoid selection-breaking virtualization or DOM remounting. Store reading position against text coordinates rather than page numbers.

Displayed furigana and canonical-text editing are future features. Later furigana preferences can combine status-category filters with per-term overrides without altering canonical text. Text editing will require explicit revision and annotation-relocation semantics.

## Vocabulary identity and synchronization

Written strings are lookup keys, not unique lexical identities. Each occurrence may have several candidates and at most one chosen term. Manual resolution applies to that occurrence. Unresolved ambiguous text remains New with a separate ambiguity indicator even when a candidate is Known.

Initially use Lute-like bidirectional status synchronization: a child with exactly one parent may opt into linking, enabled by default; zero/multiple parents disable linking. An explicit status change updates the connected linked family, not just descendants. Independent difficult forms must unlink first. Keep this policy in the vocabulary module, not duplicated in the frontend or analyzer. Parent topology remains directed and acyclic even though status updates are bidirectional.

Enabling a link adopts the parent's status; unlinking/removing it or adding a second parent preserves the child's current status. Retaining a link after parent replacement adopts the new parent's status. Preview consequences and add deeper-chain/transition fixtures. The previously discussed one-way inheritance and explicit child overrides are not the selected default. See [technical decisions](technical-decisions.md).

## Dictionary integration

Dictionary sources have distinct capabilities:

1. **Local datasets:** structured entries available for in-app lookup and, where supported, parent suggestions.
2. **External URL sources:** open a search page for selected text; no structured lookup result is implied.
3. **API adapters:** future integrations returning structured results under provider-specific terms.

The first file importer accepts Yomitan v3 ZIP archives and maps supported term data into the local dictionary model. Begin with an English JMdict-derived resource, installed by the user from a recommended source. Dictionary images, custom CSS, pitch accent, frequencies, and other extensions are not implicitly supported. Detect unsupported content and report compatibility limitations.

Recommended source links and manual file upload are sufficient for the initial installer; a generic downloader or update service is not required. Yomitan supports multiple languages, but its format does not supply a universal morphology engine. Additional file formats need separate adapters. URL and API adapters remain architectural extension points, not necessarily MVP integrations.

Dataset entries and personal vocabulary are separate. Updating or deleting a source must preserve saved terms, notes, parent relationships, and learning progress. Source references must be detachable or safely marked unavailable.

Record source versions, attribution, and provenance. A separate JMdict license audit is not a project milestone. Imported content remains untrusted: render only the supported sanitized definition subset, never arbitrary dictionary HTML or CSS.

## Persistence and background work

Use PostgreSQL, `pgx`, `sqlc`, and SQL migrations. The backend uses Go `net/http`; no additional router is required initially. Keep Go 1.27 as declared in `go.mod`; Go 1.27.1 was verified in the development environment.

Do not introduce Redis or a message broker for the MVP without evidence of need. If imports require durable background work, a database-backed job mechanism is the first option to evaluate.

Persistent data must survive container replacement. Manual backup creates a consistent archive downloaded through the browser to the user's device. Include a database snapshot, document sources, settings, and required non-reproducible files. Coordinate snapshots with file writes so references remain valid. Large reinstallable dictionaries are an optional inclusion; excluded resources need reinstall metadata. Restore validates archive versions and contents before replacing data and must be tested end to end.

## Account and statistics

Use a single persistent account with password login and server-side sessions. Provision it through a one-time first-run setup, then close account creation. Password recovery uses an administrator command inside the container, not public registration/reset flows. Store a password hash using an established password-hashing implementation, never plaintext. Protect state-changing endpoints against CSRF, limit login attempts, and use appropriate session-cookie settings. Design safe bootstrap access and the exact recovery interface during implementation.

Personal vocabulary, preferences, reading activity, lookup history, and statistics belong to this identity. This is not authorization for multi-user registration. The MVP dashboard and counting policies are specified in [statistics](statistics.md).

The reader reports qualified definition displays, not network requests or renders. Persist them idempotently in PostgreSQL with lexical identity, UTC time, and source context. Dictionary adapters return data but do not decide whether the user viewed it; presentation confirmation belongs at the reader/application boundary. External dictionary navigation is a separate signal.

Vocabulary operations record status transitions and distinguish explicit changes from family synchronization. Reading activity tracks active time and source-range volume credits with estimated/manual provenance separately from current position. Keep event sources and derived aggregates explicit; do not introduce a generic event-sourcing framework for this scope.

Keep reading eligibility in a configurable, testable policy independent of DOM measurement. The frontend measures eligible visibility and sequential progression over stable source fragments in horizontal/TBRL layouts; the application persists idempotent credits and validates source-range boundaries. Do not upload or persist every scroll event simply to support statistics. Explicit manual confirmation and corrections use the same coverage accounting to avoid double counting.

Reader settings expose tracking on/off, presets, per-language pace, minimum visible portion, idle timeout, indicators, and reset. Preset numerical values are prototype-tuned. Default idle pause is five minutes; only one active visible tab accrues time. Do not automatically learn reading speed from these estimates. Configuration affects future evaluation, not automatic historical recalculation. Position saving and vocabulary status operations are independent of this policy.

Weekly rankings are on-demand queries over qualified displays, ordered by count per concrete term, latest lookup for equal counts, and stable identity as a final tie-breaker; paginate at 20 rows. Use Monday-through-Sunday weeks and the user's saved timezone, initialized once from the browser. Preserve unresolved activity separately and do not aggregate arbitrary parents. Include Known, hide Ignored by default, and never mutate statuses from a report. A persisted presentation marker supports offering the prior week's report at the next visit without a scheduler.

Retain activity history without automatic expiry. Activity/credit provenance, heuristic settings, timezone, and weekly presentation state belong in backups, even when report aggregates are reproducible. Dictionary removal must not destroy lookup identity or context.

## Future AnkiConnect integration

Keep report queries and selection independent of an export adapter. Later, a user-confirmed export can prioritize frequently looked-up terms, map definitions/readings/context to a chosen deck and note type, and record stable exported-note identities to prevent duplicates. Export does not change term status.

AnkiConnect runs on the device hosting Anki, potentially separate from the Go container. Do not assume container `localhost` reaches that device or require public exposure. Connectivity and origin/access policy are future deployment decisions. No Anki service or stub is needed for MVP.

## Security boundary

Deploy on a private network, not the public internet. Configure a local DNS alias such as `yomi.home.arpa` on the router, or client hosts entries as a fallback. Docker service names are not browser-facing DNS aliases. Use local HTTPS where practical to protect login credentials; private networking alone does not provide transport confidentiality. Exact TLS termination and hostname setup remain deployment details.

External dictionary navigation should use safely encoded HTTP(S) URLs and avoid exposing notes or surrounding text unnecessarily. Do not fetch arbitrary configured URLs from the backend without explicit SSRF protections. A site that disallows embedding must open separately; do not bypass its restrictions.

Render user Markdown with a safe parser/sanitizer and no arbitrary HTML. Backups contain sensitive personal data and must be authenticated downloads, not public files.

## Future audio

Audio is not an MVP dependency. A later media module can attach assets to documents and store optional mappings between text ranges and time intervals. Do not add mandatory media fields to text entities or implement synchronization infrastructure now.

## Future AI grammar explanations

Keep selection/context retrieval, analysis results, dictionary lookup, and note saving available as application operations independent of React. A later explanation workflow can assemble a selected sentence, nearby context, term resolutions, and grammatical metadata, then call a provider adapter.

The intended task is explaining how words and constructions form a sentence's meaning, not merely translating individual words. Default explanations should be in English. Provider selection, output storage, and model behavior are future decisions. Sending context requires an explicit user action; provider output is untrusted and may be saved to a Markdown note through a separate action.

Do not create a dummy agent, empty provider implementation, service, or generic agent framework now. Clear module boundaries are the preparation required for MVP.

## Related documents

- [Domain model](domain-model.md)
- [Reader behavior](reader.md)
- [Frontend design](frontend-design.md)
- [Statistics](statistics.md)
- [Technical decisions](technical-decisions.md)
