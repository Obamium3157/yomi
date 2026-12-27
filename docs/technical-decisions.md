# Technical decisions

This document records accepted planning decisions. It does not claim that they have been implemented. Outstanding implementation details are tracked in [open questions](open-questions.md).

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
| Desktop Chrome and Firefox for MVP              | Mobile Safari and mobile adaptation are deferred |
| TXT and text-based EPUB                         | Import text and structure, not full publisher layout or image-only books |
| TBRL in MVP                                     | `vertical-rl` is required; RTL-script support remains deferred           |
| No displayed furigana in MVP                    | Remove import annotations; add selective display later                   |
| Immutable imported section text                 | Editing and annotation relocation are future work                        |
| Unicode Markdown notes                          | Safe rendering, no arbitrary HTML, arbitrary ranges within one section   |
| Private network and password login              | One account with server-side sessions; no registration                   |
| Linux deployment and manual backups             | Download backups to the user device and support restore                  |
| Future grammar-explanation assistant            | Preserve context/analysis boundaries; no dummy AI implementation         |
| Reading and vocabulary statistics in MVP        | Per-language activity, status counts/changes, and material progress      |
| Translation-display history and weekly ranking  | Count actual displays; rank by count, not inferred memory difficulty     |
| Future AnkiConnect integration                  | Prioritize frequent lookups for confirmed export; prevent duplicates     |
| Configurable estimated reading tracking         | Visibility time plus sequential progress, manual confirmation, no status changes |
| Supplied LingQ screenshot as visual reference   | Quiet reader composition; do not substitute a generic dashboard |
| Lute v3-inspired full term editor               | Multiple parents, status linking, notes, context, explicit save/cancel |

## Selected implementation choices

| Choice                               | Rationale / boundary                                                                        |
|--------------------------------------|---------------------------------------------------------------------------------------------|
| PostgreSQL                           | Relational terms, source ranges, and many-to-many parent links                              |
| `pgx` + `sqlc` + SQL migrations      | Explicit SQL and typed queries                                                              |
| Go 1.27, standard `net/http`         | Match `go.mod`; Go 1.27.1 verified in the development environment                           |
| REST with an OpenAPI contract        | Explicit frontend/backend boundary                                                          |
| React + TypeScript + Vite            | Typed frontend and straightforward development setup                                        |
| Mantine with a custom theme          | Reuse application components while matching the supplied visual reference |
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

Use Mantine for the shell, inputs, tables, overlays, and parent search, with a centralized theme rather than default styling. Implement the range-aware text renderer and TBRL separately; do not use heavy interactive components for every token or mix in Radix Themes as a second selected kit.

The right editor follows Lute v3 functionally, with Yomi-specific lexical resolution and arbitrary ranges. Use explicit Save/Cancel, protect dirty edits on navigation, and allow dictionary lookup without vocabulary creation. Preview-to-editor expansion remains one logical lookup for translation statistics.

Frontend Slop Guard is recommended agent review guidance, not an installed dependency. Its anti-template rules are subordinate to the screenshot, functional parent tags/statuses, and accessibility. Impeccable is an optional broader alternative, not a required concurrent installation. Full links and behavior are in [frontend design](frontend-design.md).

## Initial parent-status semantics: Lute compatibility

The selected default is Lute-like **bidirectional synchronization**, not one-way inheritance:

- Statuses are New, Learning, Known, and Ignored; Learning has one stage initially.
- With one parent, enable linked learning status by default, with an opt-out on the child.
- Changing a linked child's status changes the parent and other linked family members. Changing the parent also updates linked children.
- With zero or multiple parents, disable linking; multi-parent relationships remain available for vocabulary organization.
- To study a difficult form independently, unlink it. An explicit local status does not override an active link.
- Definitions and notes remain separate records; display related information without copying it between terms.

Example: with `食べます` and `食べなかった` both linked to `食べる`, setting `食べます` to Known makes all three Known. To retain `食べなかった` as Learning, disable its link first. This family-wide consequence is accepted as the initial behavior and may be revised later.

Status updates should be transactional application operations over active links, isolated from the analyzer and UI. Parent relationships remain directed and acyclic. Do not retain the earlier one-way-parent recommendation or its explicit-child-override rule as a competing default.

Agreed relationship-transition rules:

- Enabling a status link makes the child adopt the parent's status, including when their existing statuses differ.
- Disabling/removing the link preserves the child's current status.
- Adding a second parent disables linking and preserves the current status.
- Replacing a parent while retaining the link adopts the new parent's status rather than propagating the old child's status into the new parent.
- Preview status consequences before saving a relationship change. Add transactional fixtures for these rules, family effects, and deeper chains.

## Ambiguity is not status inheritance

An unresolved `かえる` displays New plus an ambiguity indicator even when candidate `変える` is Known. Choosing `替える` for one occurrence binds only that occurrence; it does not mark all `かえる` as `替える`. `買える` may have `買う` as its dictionary-form parent.

Candidate associations do not create parent links or join status families. Once a term is selected, its current synchronized status applies normally. This safety rule is independent of Lute-style status propagation.

Do not split every dictionary sense into a separate personal term automatically. Users can create distinct entries and select definitions when independent meanings need separate study.

## Import and dictionary boundaries

Support pasted text, TXT, and text-based EPUB in MVP. Remove explicit ruby/furigana annotations before assigning canonical ranges; preview ambiguous cleanup. Do not display furigana yet. Future display should support arbitrary status-category combinations and per-term overrides.

Yomitan v3 is the first dictionary-file format, not a promise of full Yomitan feature parity. Initially support terms, readings, definitions, and required tags. Source/target language metadata does not replace language-specific morphology. Record provenance and supplied attribution without adding a separate JMdict audit task.

All three dictionary source categories are architectural requirements: local datasets, URL templates, and APIs. URL/API integrations can follow the initial local lookup and installer. User-created language profiles remain low priority and outside MVP.

## Configurable reading heuristic

Use estimated automatic credit from eligible visibility time and sequential forward movement over stable logical text fragments. Do not equate scroll distance, a rendered viewport, or a jump to reading. Deduplicate source coverage across backtracking, reloads, tabs, layout changes, and manual completion. Rereading is explicit, not inferred from ordinary backward navigation.

Expose tracking enable/disable, Conservative/Balanced/Fast presets, per-language reading pace, minimum visible portion, idle timeout, optional credited/pending indicators, and reset. Balanced is the initial preset; numeric pace/visibility values and fragment granularity are validated in the Chrome/Firefox prototype for horizontal and TBRL reading. Derive time thresholds from pace and fragment size instead of exposing redundant tuning fields. No automatic self-calibration from heuristic-generated statistics.

Default idle pause is five minutes, with only one active visible tab accruing time. Dictionary consultation can be active study but is not proof of reading the entire visible text. Manual Mark read up to here and Complete section actions add only missing coverage; keep a correction path and save position independently. No scrolling or read-confirmation action changes word statuses.

Persist configuration and credit provenance; setting changes affect future evaluation only, never automatic historical recalculation. The algorithm is Yomi's own proposal accepted for prototyping, not a verified reproduction of current LingQ Scroll Mode. See [statistics](statistics.md) for historical evidence, settings, and tests.

## Statistics and lookup prioritization

The separate statistics discussion has established the MVP scope: reading volume/time, personal vocabulary state and changes, material progress, and qualified translation displays. Provide Today, Last 7 days, Last 30 days, and All time per language. Japanese volume uses non-whitespace code points as the primary metric; token-based word counts are estimates. Rereading activity and unique coverage remain distinct.

Use the **Most looked-up terms** label. Ranking is by actual definition-display count per concrete term, with distinct lookup days, last lookup, current status, and contexts shown as additional information. Do not infer forgetting, weight the ranking by a hidden score, or change statuses automatically. Known terms remain eligible; Ignored terms are hidden by default. Homographs and unresolved activity remain separate; arbitrary parent links do not merge counts.

Count a successful user-requested definition display once per logical opening and selected term. Renders, refetches, source-tab changes, preloads, and retries do not inflate it. Separate external-site navigation from qualified displays. Stable lookup identities must work even before a term is saved in vocabulary and after a dictionary is replaced.

Offer the last completed Monday-through-Sunday week's report at the next visit, with saved user-timezone boundaries and persistent presentation state; also allow on-demand access. Initialize timezone from the browser once and allow settings changes. A rolling Last 7 days dashboard filter is not the same interval. Default to 20 rows per page and latest lookup as the first tie-breaker; retain history without automatic expiry. Distinct days counts local lookup dates and is not a sorting weight. No notification service or scheduler is required.

## Account provisioning default

Single-account provisioning uses a one-time first-run setup, closed afterward; password recovery is an administrator command in the container. Host architecture/resources and exact private-network TLS setup remain open deployment details.

AnkiConnect is later work: user selection/confirmation, descending lookup-count priority, configurable deck/note fields, context, and duplicate prevention. The Anki device may differ from the Docker host. No public exposure or placeholder adapter is required. Full counting rules and remaining details are in [statistics](statistics.md).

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
