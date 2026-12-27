# Architecture

Status: design specification. No application components described here have been implemented.

## Architectural direction

Yomi is a single-user Go modular monolith with a React frontend, deployed in Docker. Language processing and dictionary integrations are internal adapters rather than separate services.

Proposed deployment:

```text
Browser: React application
          |
          | Same-origin HTTP API
          v
Go application
  - Library and reading progress
  - Reader and text annotations
  - Personal terms and parent relationships
  - Language profiles and analysis adapters
  - Dictionary sources and lookup adapters
          |
          +-- PostgreSQL
          +-- Persistent file storage, when needed
```

The proposed production setup serves the compiled frontend from Go. Development may use a separate Vite server. Neither setup exists yet.

## Module boundaries

| Module       | Responsibility                                                                |
|--------------|-------------------------------------------------------------------------------|
| Library      | Documents, sections, import metadata, and reading progress                    |
| Languages    | Language profiles, display settings, and analyzer selection                   |
| Analysis     | Tokenization, morphological analysis, and candidate parent generation         |
| Dictionaries | Source configuration, dataset import, and lookup                              |
| Vocabulary   | Terms, parent relationships, learning states, and vocabulary notes            |
| Reader       | Text ranges, occurrence bindings, contextual notes, and reader-facing queries |
| Statistics   | Language-scoped progress summaries; exact counting rules remain open          |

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

An unsupported language must still allow text display, manual selection, term creation, notes, and manual parent assignment. Basic segmentation is a fallback, not a promise of linguistically correct tokenization.

## Text and coordinates

Original text is the source of truth. Tokens and term occurrences refer to source ranges; token IDs are not durable annotation anchors.

The exact coordinate unit is not decided yet. Whichever unit is selected must have documented conversions between Go strings, API payloads, and browser DOM selections. UTF-8 byte offsets, Unicode code points, UTF-16 code units, and grapheme clusters must not be treated as interchangeable.

Display text must not be silently normalized or rewritten. Search normalization operates on separate lookup keys and must not invalidate original-text offsets. Normalization and case handling may differ by language.

Browser selection should respect user-perceived character boundaries, including combining marks. Highlighting must not break contextual shaping or bidirectional rendering.

## Dictionary integration

Dictionary sources have distinct capabilities:

1. **Local datasets:** structured entries available for in-app lookup and, where supported, parent suggestions.
2. **External URL sources:** open a search page for selected text; no structured lookup result is implied.
3. **API adapters:** future integrations returning structured results under provider-specific terms.

A future file importer converts a supported format into the local dictionary model. There is no assumption that arbitrary dictionary files can be imported without a dedicated adapter.

Dataset entries and personal vocabulary are separate. Updating or deleting a source must preserve saved terms, notes, parent relationships, and learning progress. Source references must be detachable or safely marked unavailable.

Dictionary licenses, versions, attribution, and provenance should be recorded. Imported content must be treated as untrusted; any supported rich definitions require sanitization.

## Persistence and background work

PostgreSQL is the proposed database. `pgx`, `sqlc`, SQL migrations, and Docker Compose remain tooling proposals.

Do not introduce Redis or a message broker for the MVP without evidence of need. If imports require durable background work, a database-backed job mechanism is the first option to evaluate.

Persistent data must survive container replacement. Backup and restore must cover personal data and any non-reproducible files; large reproducible dictionary indexes may have a separate recovery procedure.

## Security boundary

Single-user does not mean publicly accessible without protection. Deployment exposure and access protection must be decided before network deployment. Registration and multi-user roles are not required.

External dictionary navigation should use safely encoded HTTP(S) URLs and avoid exposing notes or surrounding text unnecessarily. Do not fetch arbitrary configured URLs from the backend without explicit SSRF protections. A site that disallows embedding must open separately; do not bypass its restrictions.

## Future audio

Audio is not an MVP dependency. A later media module can attach assets to documents and store optional mappings between text ranges and time intervals. Do not add mandatory media fields to text entities or implement synchronization infrastructure now.

## Related documents

- [Domain model](domain-model.md)
- [Reader behavior](reader.md)
- [Technical decisions](technical-decisions.md)
