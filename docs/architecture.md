# Architecture

Status: design specification. The [backend runtime](backend-development.md) and [account/security and internal language-profile API](account-security.md) are implemented; the remaining product modules and frontend below remain planned.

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

The planned Go application serves the compiled React/TypeScript frontend and a same-origin REST API documented with OpenAPI. Vite will serve the frontend during development; Mantine supplies themed application controls and layout. Docker Compose currently runs the Go health/account API and PostgreSQL, using a small Debian-based application runtime image. Frontend serving and reading-product operations are not implemented yet.

## Frontend composition

Use the shared Mantine theme and reusable controls specified in [frontend design](frontend-design.md). The custom reader owns native text, source-range mapping, selection, annotation layers, and TBRL; avoid heavy library components per token.

Separate the reader surface, quick definition preview, full right-hand editor, and editor draft state. Exact names are implementation details, not a requirement for generic frameworks. A preview-to-panel expansion keeps its logical lookup identity. Form drafts are distinct from persisted vocabulary, lookup events, and source-range selection, so fetching or displaying a definition cannot silently save terms or parent relationships.

Term editing can modify global vocabulary while occurrence binding/notes target a source range; make that scope explicit in application operations and confirmations. Editor commit/navigation behavior is specified in [reader behavior](reader.md#visual-shell-and-full-term-editor).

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

Use the [source-range contract](domain-model.md#source-ranges) at persistence, analyzer, and browser boundaries; cache byte/code-point/UTF-16 conversion indexes where useful. Preserve uploaded sources separately for possible reimport.

Display text must not be silently normalized or rewritten. Search normalization uses separate lookup keys and may differ by language. TBRL uses `writing-mode: vertical-rl`; deferred RTL-script support must not be prohibited by the core model.

## Content import and reader layout

Support pasted text, UTF-8 TXT, and text-based EPUB. EPUB import reads the package spine and extracts safe text from XHTML, retaining sections and paragraph order without loading scripts or reproducing publisher styling. Ignore images; image-only books require a later OCR workflow. Validate archive paths, expanded sizes, and entry counts.

Furigana cleanup precedes canonical text creation. Strip EPUB `rt`/`rp` content while preserving ruby base text; recognize explicit TXT annotation formats. Ambiguous parenthetical cleanup is optional and previewed. Do not remove ordinary kana or all parentheses heuristically.

MVP sections are continuous scrollable text, not discrete pages: vertical scrolling for horizontal text and horizontal scrolling for TBRL. Selection may cross paragraphs and viewport boundaries but not sections. Avoid selection-breaking virtualization or DOM remounting. Store reading position against text coordinates rather than page numbers.

Displayed furigana and canonical-text editing are future features. Later furigana preferences can combine status-category filters with per-term overrides without altering canonical text. Text editing will require explicit revision and annotation-relocation semantics.

## Vocabulary identity and synchronization

The vocabulary module owns transactional family-status operations; do not duplicate this policy in the frontend or analyzer. The reader owns occurrence-specific resolution, distinct from global vocabulary edits. [Domain model](domain-model.md#contextual-disambiguation) defines lexical identity and ambiguity; [Learning state](domain-model.md#learning-state) defines synchronization and relationship transitions.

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

Use the stack and versions in [technical decisions](technical-decisions.md#selected-implementation-choices); no additional HTTP router is required initially. If imports require durable background work, evaluate a database-backed job mechanism before adding Redis or a broker.

Persistent data must survive container replacement. Manual backup creates a consistent archive downloaded through the browser to the user's device. Include a database snapshot, document sources, settings, and required non-reproducible files. Coordinate snapshots with file writes so references remain valid. Large reinstallable dictionaries are an optional inclusion; excluded resources need reinstall metadata. Restore validates archive versions and contents before replacing data and must be tested end to end.

## Account and statistics

Use a single persistent account with password login and server-side sessions. Provision it through a one-time first-run setup, then close account creation. Password recovery uses an administrator command inside the container, not public registration/reset flows. Store a password hash using an established password-hashing implementation, never plaintext. Protect state-changing endpoints against CSRF, limit login attempts, and use appropriate session-cookie settings. Design safe bootstrap access and the exact recovery interface during implementation.

Implemented details: [account setup and recovery](account-security.md) documents token-gated bootstrap, bcrypt, persisted revocable sessions, exact-origin/session-bound CSRF checks, the shared login budget, timezone preferences, and the stdin-only administrator command. No registration or role model is exposed.

Personal vocabulary, preferences, reading activity, lookup history, and statistics belong to this identity. This is not authorization for multi-user registration. The MVP dashboard and counting policies are specified in [statistics](statistics.md).

The reader reports qualified definition displays, not network requests or renders. Persist them idempotently in PostgreSQL with lexical identity, UTC time, and source context. Dictionary adapters return data but do not decide whether the user viewed it; presentation confirmation belongs at the reader/application boundary. External dictionary navigation is a separate signal.

Vocabulary operations record status transitions and distinguish explicit changes from family synchronization. Reading activity tracks active time and source-range volume credits with estimated/manual provenance separately from current position. Keep event sources and derived aggregates explicit; do not introduce a generic event-sourcing framework for this scope.

Keep reading eligibility in a configurable, testable policy independent of DOM measurement. The frontend measures eligible visibility and sequential progression over stable source fragments in horizontal/TBRL layouts; the application persists idempotent credits and validates source-range boundaries. Do not upload or persist every scroll event simply to support statistics. Explicit manual confirmation and corrections use the same coverage accounting to avoid double counting.

The [statistics policy](statistics.md) owns settings, counting defaults, history retention, and reporting boundaries. Position saving and vocabulary status operations remain independent of tracking. Weekly rankings are on-demand queries, with a persisted presentation marker rather than a scheduler. Keep backup-worthy source history/settings distinct from rebuildable aggregates; dictionary removal must not destroy lookup identity or context.

## Future AnkiConnect integration

Keep report queries and selection independent of a future export adapter. [Statistics](statistics.md#future-ankiconnect-integration) specifies export data, confirmation, duplicate prevention, and the separate-device connectivity boundary. No Anki service or stub is needed for MVP.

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
