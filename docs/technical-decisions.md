# Technical decisions

This document records accepted planning decisions. It does not claim that they have been implemented. Outstanding implementation details are tracked in [open questions](open-questions.md).

## Product constraints

[Requirements](requirements.md) defines the agreed scope and exclusions. This document records implementation choices and rationale rather than duplicating that specification. Kagome remains behind a language adapter; the language-aware core must not inherit analyzer-specific structures.

## Selected implementation choices

| Choice                               | Rationale / boundary                                                                        |
|--------------------------------------|---------------------------------------------------------------------------------------------|
| PostgreSQL                           | Relational terms, source ranges, and many-to-many parent links                              |
| `pgx` + `sqlc` + SQL migrations      | Explicit SQL and typed queries                                                              |
| Go 1.27, standard `net/http`         | Match `go.mod`; Go 1.27.1 verified in the development environment                           |
| REST with an OpenAPI contract        | Explicit frontend/backend boundary                                                          |
| React + TypeScript + Vite            | Typed frontend and straightforward development setup                                        |
| Mantine with a custom theme          | Reuse application components while matching the supplied visual reference                   |
| Go serves built frontend             | Same-origin production deployment                                                           |
| Docker Compose                       | Application and database orchestration                                                      |
| Local English JMdict-derived data    | Initial Japanese lookup resource, installed separately; no separate license-audit milestone |
| Yomitan v3 ZIP importer              | First user dictionary format; shared across languages, limited initial feature subset       |
| Recommended dictionary links         | User downloads and uploads resources; avoid bundling all dictionaries                       |
| Immutable section text for MVP       | Avoid implementing annotation relocation during editing                                     |
| No Redis or external queue initially | Reduce operational complexity                                                               |
| Small Debian-based Linux runtime     | Favor predictable compatibility with modest image size                                      |
| Code-point source offsets            | Half-open intervals with explicit UTF-8/UTF-16 conversion                                   |
| Continuous section scrolling         | Support selections beyond a viewport without discrete page boundaries                       |
| Local alias `yomi.home.arpa`         | Router DNS preferred; client hosts entries are a fallback                                   |

## Frontend design direction

The user's Image 1 in the conversation is the canonical visual reference: a white LingQ reader with compact header, constrained reading column, inline highlights, small definition preview, and a right-hand dictionary panel. The screenshot is not yet a repository asset. Preserve this composition, not Premium/coins/streak/audio/AI controls, numbered stages, or Page Mode.

Visual rules and component choices are specified in [frontend design](frontend-design.md); editor interactions are specified in [reader behavior](reader.md).

Frontend Slop Guard is recommended agent review guidance, not an installed dependency. Its anti-template rules are subordinate to the screenshot, functional parent tags/statuses, and accessibility. Impeccable is an optional broader alternative, not a required concurrent installation. Full links and behavior are in [frontend design](frontend-design.md).

## Initial parent-status semantics: Lute compatibility

The selected default is Lute-like **bidirectional synchronization**, not one-way inheritance or explicit child overrides. Family-wide consequences are accepted initially and may be revised later. The complete policy, transition table, and example are in [Learning state](domain-model.md#learning-state).

## Ambiguity is not status inheritance

Occurrence resolution is separate from parent/status linking; once resolved, the chosen term's synchronized status applies normally. See [Contextual disambiguation](domain-model.md#contextual-disambiguation) for the rules and homograph example. Dictionary senses do not automatically become personal terms.

## Import and dictionary boundaries

See [Content import and reader layout](architecture.md#content-import-and-reader-layout) and [Dictionary integration](architecture.md#dictionary-integration) for extraction and adapter boundaries. Yomitan language metadata does not replace language-specific morphology; format support is deliberately partial.

## Configurable reading heuristic

Visibility/progression tracking is Yomi's own proposal accepted for prototyping, not a verified reproduction of current LingQ Scroll Mode. [Automatic reading tracking](statistics.md#automatic-reading-tracking) owns the algorithm, settings, defaults, provenance, and deduplication rules; numerical tuning requires a horizontal/TBRL browser prototype.

## Statistics and lookup prioritization

The MVP metrics and count-ranked **Most looked-up terms** report are agreed, not pending another scope discussion. [Statistics](statistics.md) owns display qualification, lexical grouping, dashboard/report periods, defaults, and acceptance scenarios. Consultation frequency is not a memory assessment and never changes status automatically.

## Account provisioning default

Single-account provisioning uses a one-time first-run setup, closed afterward; password recovery is an administrator command in the container. Host architecture/resources and exact private-network TLS setup remain open deployment details.

Future export requirements are in [AnkiConnect integration](statistics.md#future-ankiconnect-integration).

## Reference products

These are behavior references, not claims about their internal implementation:

- [Lute parent terms](https://luteorg.github.io/lute-manual/usage/terms/parent-terms.html): multiple parents, existing-term suggestions, inline creation, and clickable parent tags.
- [Mantine](https://mantine.dev/) and [Mantine UI](https://ui.mantine.dev/): selected component foundation and reusable compositions, not a replacement visual reference.
- [Frontend Slop Guard skill](https://github.com/airtaxi/frontend-slop-guard/blob/main/SKILL.md): recommended checklist against generic AI UI patterns; not installed by documentation edits.
- [Impeccable](https://github.com/pbakaus/impeccable): optional broader design review toolkit.
- [Lute linked statuses](https://luteorg.github.io/lute-manual/usage/terms/link-parent-child-statuses.html): optional status linking for single-parent terms, disabled for multi-parent terms.
- [Lute term model and repository](https://github.com/LuteOrg/lute-v3/blob/master/lute/term/model.py): lookup uses language and normalized written text. Multiple parents are not evidence of per-occurrence lexical disambiguation; Yomi models that explicitly.
- [Lute language profiles](https://luteorg.github.io/lute-manual/usage/languages/defining-languages.html): predefined and user-defined languages.
- [Lute parser plugins](https://luteorg.github.io/lute-manual/install/plugins.html): specialized language processing through plugins.
- [Lute dictionaries](https://luteorg.github.io/lute-manual/usage/languages/dictionaries.html): URL templates for word/sentence lookup, embedded or separate-window display. This is not equivalent to importing structured dictionary datasets.
- [LingQ languages](https://www.lingq.com/en/languages/): a shared reading workflow across a service-managed language catalog.
- [LingQ dictionary support discussion](https://forum.lingq.com/t/can-i-add-a-dictionary/75127): support replies describe administrator-managed additions to the dictionary catalog. This may not represent the latest product behavior; unrestricted user dataset upload was not verified.
- [LingQ statistics guide](https://forum.lingq.com/t/understanding-your-statistics/2622124): reading/study activity, vocabulary, translations, lesson progress, and gamification. Yomi deliberately selects a smaller scope.
- [LingQ's 2022 page-timer explanation](https://forum.lingq.com/t/updates-to-lingq-5/6285/76): historical minimum dwell time based on word count/general average pace, not proof of the current Scroll Mode algorithm.
- [LingQ's 2024 paging reply](https://forum.lingq.com/t/how-to-stop-automatic-word-reading-increase/638981/7): support describes previous-page reading credit on navigation.
- [LingQ Scroll Mode guide](https://forum.lingq.com/t/scroll-mode-in-the-reader/2622812): continuous text and deferred blue-word status handling; does not specify per-fragment volume tracking.
- [Lute statistics implementation](https://github.com/LuteOrg/lute-v3/blob/master/lute/stats/service.py): language-scoped reading volume, time-period summaries, accumulated totals, and streaks.
- [Lute book statistics](https://luteorg.github.io/lute-manual/usage/books/stats.html): sampled vocabulary-status distribution and book difficulty, not necessarily full-book coverage.
- [Yomitan dictionary format](https://github.com/yomidevs/yomitan/blob/master/docs/making-yomitan-dictionaries.md): ZIP packaging, term banks, tags, and supported schema definitions.
- [Yomitan index schema](https://github.com/yomidevs/yomitan/blob/master/ext/data/schemas/dictionary-index-schema.json): source/target language metadata, attribution, and revision fields.

Yomi should borrow useful workflows without reproducing limitations such as token-bound selection or requiring a provider-managed language catalog.
