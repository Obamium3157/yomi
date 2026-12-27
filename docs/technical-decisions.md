# Technical decisions and proposals

This document distinguishes explicit product constraints from implementation proposals. A proposal is not an accepted decision merely because it appears in the architecture.

## Confirmed constraints

| Decision                                        | Implication                                                              |
|-------------------------------------------------|--------------------------------------------------------------------------|
| Personal, single-user application               | No registration, organization model, or multi-user roles in MVP          |
| Go monolith and React frontend                  | Keep backend features in one application                                 |
| Docker deployment                               | Persistent state must live outside disposable container layers           |
| English UI and definitions                      | Notes still accept text in any language                                  |
| Japanese-first MVP                              | Other languages must not require redesigning the vocabulary core         |
| Kagome for Japanese analysis                    | Isolate its output behind an adapter                                     |
| Arbitrary source-text selection in MVP          | Selection cannot be constrained to token boundaries                      |
| One or more manually editable parents           | A single lemma field is insufficient                                     |
| Automatic parent detection is desired           | Manual corrections must remain authoritative                             |
| Related forms connect through a dictionary form | Learning should support word families, not only isolated surface strings |
| Audio is deferred                               | Text workflows must remain independent of media                          |

## Proposed implementation choices

| Proposal                             | Reason / review needed                                                                         |
|--------------------------------------|------------------------------------------------------------------------------------------------|
| PostgreSQL                           | Relational terms, source ranges, and many-to-many parent links                                 |
| `pgx` + `sqlc` + SQL migrations      | Explicit SQL and typed queries; tooling not selected yet                                       |
| `net/http` or `chi`                  | Small HTTP surface; final router not selected                                                  |
| REST with an OpenAPI contract        | Explicit frontend/backend boundary                                                             |
| React + TypeScript + Vite            | Typed frontend and straightforward development setup                                           |
| Go serves built frontend             | Same-origin production deployment                                                              |
| Docker Compose                       | Application and database orchestration                                                         |
| Local JMdict                         | Japanese-to-English structured lookup; license, attribution, and import process require review |
| Immutable section text for MVP       | Avoid implementing annotation relocation during editing                                        |
| No Redis or external queue initially | Reduce operational complexity                                                                  |

## Proposed parent-status semantics

Following Lute's approach is a proposal, not yet a finalized rule:

- With one parent, enable linked learning status by default, with an opt-out.
- Linked forms and their parent behave as one learning-status family.
- With multiple parents, retain an independent status and disable automatic status linking.
- Definitions and notes remain separate records; display related information without copying it between terms.

Before implementation, define behavior for deeper parent chains, adding/removing parents, unlinking, conflicting existing statuses, and vocabulary counts. Prevent self-links and cycles.

## Reference products

These are behavior references, not claims about their internal implementation:

- [Lute parent terms](https://luteorg.github.io/lute-manual/usage/terms/parent-terms.html): multiple parents, existing-term suggestions, inline creation, and clickable parent tags.
- [Lute linked statuses](https://luteorg.github.io/lute-manual/usage/terms/link-parent-child-statuses.html): optional status linking for single-parent terms, disabled for multi-parent terms.
- [Lute language profiles](https://luteorg.github.io/lute-manual/usage/languages/defining-languages.html): predefined and user-defined languages.
- [Lute parser plugins](https://luteorg.github.io/lute-manual/install/plugins.html): specialized language processing through plugins.
- [Lute dictionaries](https://luteorg.github.io/lute-manual/usage/languages/dictionaries.html): URL templates for word/sentence lookup, embedded or separate-window display. This is not equivalent to importing structured dictionary datasets.
- [LingQ languages](https://www.lingq.com/en/languages/): a shared reading workflow across a service-managed language catalog.
- [LingQ dictionary support discussion](https://forum.lingq.com/t/can-i-add-a-dictionary/75127): support replies describe administrator-managed additions to the dictionary catalog. This may not represent the latest product behavior; unrestricted user dataset upload was not verified.

Yomi should borrow useful workflows without reproducing limitations such as token-bound selection or requiring a provider-managed language catalog.
