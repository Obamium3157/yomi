# Open questions

Only unresolved details belong here. Agreed defaults are recorded below to avoid accidentally reopening them.

## Before vocabulary persistence and synchronization

- When linking an existing child and parent with different statuses, which status wins, and what confirmation is shown? Match Lute where practical and cover the result with fixtures.
- What exact status is retained after unlinking, removing/replacing a parent, or disabling linking by adding another parent?
- Verify deeper-chain synchronization and cycle prevention with transaction-level tests. The default is bidirectional family synchronization, not one-way inheritance.
- How are equivalent dictionary entries and manually created terms deduplicated without merging homographs or different senses?
- What confidence rules justify an unambiguous automatic occurrence binding? Unknown/ambiguous cases must not become Known from candidates alone.
- Define the exact storage representation of surface aliases, candidate lists, and scoped suggestion dismissals. Their required behavior is already agreed.

## Statistics implementation details

The product discussion has happened; MVP metrics and lookup ranking are specified in [statistics](statistics.md). Do not defer the agreed statistics scope pending another general discussion.

- Define confirmed-read actions/ranges and reread session boundaries without equating scrolling, position, or rendering with reading.
- Choose idle/background thresholds and a multi-tab policy so active reading time is not double-counted.
- Specify stable lexical lookup identity and reconciliation before a term is saved, across duplicate dictionaries, and after resource removal. Do not force vocabulary creation or merge homographs to simplify events.
- Define the event/display identifier lifecycle and delivery deduplication window. A deliberate reopening is a new view; a transport retry is not.
- Choose the week-start convention, timezone defaults, and behavior after a timezone change. Completed calendar weeks and rolling Last 7 days are distinct.
- Decide deterministic tie ordering, report page size, and presentation behavior when several weeks were missed. Primary ranking remains display count, not a weighted score.
- Specify retention and any cleanup controls without silently losing history needed for reports or backups.
- Finalize labels for distinct terms entering Known versus transition events, and direct versus synchronized changes. Current counts are personal terms, not automatic family/proficiency estimates.

## Before import and reader completion

- Select exact desktop browsers and supported versions for the acceptance matrix.
- Specify keyboard bindings and interaction details in horizontal and TBRL modes, including auto-scroll during selection.
- Choose precise TXT annotation syntaxes for furigana removal; define preview and malformed-input behavior.
- Define EPUB section splitting, non-text-content handling, and upload/archive expansion limits.
- Select the initial JMdict-derived Yomitan download source and the exact supported structured-definition subset. Warn about unsupported features rather than promising full compatibility.
- Define rendering tie-breakers for equal-length automatic matches and the UI for choosing between conflicting manual ranges. General overlap precedence is settled.
- Benchmark the initial targets (roughly one second per prepared 50,000-code-point section and 200 ms local lookup) on an agreed reference machine; choose limits for larger sections.

## Before deployment and recovery

- Which Linux host CPU architecture and minimum resources must be supported?
- How is the single account provisioned, and how are forgotten passwords recovered without public registration?
- How will local HTTPS be terminated and the hostname be configured on the actual private network?
- Define backup archive versioning, consistent database/file snapshots, optional dictionary inclusion, and restore preflight/rollback behavior.
- Are scheduled backups desired later? Manual creation, download to the user device, and restore are already required.

## Deferred feature details

- Which external dictionary URL and API adapters should follow local lookup?
- Which Yomitan extensions or additional dictionary formats matter next?
- How should future per-term furigana overrides interact with status-category filters when statuses change?
- How will canonical-text editing relocate annotations and reading position?
- Which additional languages/analyzers and RTL-script validation targets should come next? User-created language profiles are low priority.
- Which manga/image/OCR workflows justify implementation?
- Which AI provider and explanation persistence model should be used? The intended grammar-explanation workflow is agreed; no agent stub is needed now.
- Which audio synchronization workflow should be implemented when audio becomes a priority?
- How should the later AnkiConnect adapter reach the desktop Anki instance, and which decks/note types/field mappings and duplicate-update behavior should it support? Export priority and user confirmation are already agreed.

## Settled decisions

- One user, English UI/definitions, Unicode Markdown notes without arbitrary HTML.
- Go 1.27 (`1.27.1` verified), `net/http`, REST/OpenAPI, React/TypeScript/Vite, PostgreSQL, `pgx`, `sqlc`, SQL migrations, Docker Compose.
- Linux with a small Debian-based runtime; private-network access, local alias, and password/session authentication.
- Kagome for Japanese; language-aware core without a custom-language creation UI in MVP.
- Arbitrary sub-token/multi-token selection and notes across paragraphs within one section; no cross-section selection.
- Continuous scrolling, desktop browsers, horizontal and TBRL reading in MVP. Mobile adaptation and RTL scripts are deferred.
- New/Learning/Known/Ignored, one Learning stage, optional single-parent bidirectional linking as in Lute; multiple parents disable linking.
- Unresolved ambiguous occurrences remain New with an ambiguity indicator; term selection is contextual.
- Automatic parent suggestions prefill forms and require confirmation. Manual corrections and scoped rejections survive reanalysis.
- Unicode code-point offsets, half-open ranges, explicit UTF-8/UTF-16 conversion, and grapheme-safe UI boundaries.
- Pasted text, TXT, and text-based EPUB import; immutable canonical section text in MVP.
- Built-in furigana removal now; selective furigana display and imported-text editing later.
- Local English JMdict-derived resource and user-installed Yomitan v3 term dictionaries; no separate JMdict license audit milestone.
- Local datasets, external URL templates, and API sources belong in the architecture; local installation/lookup ships first.
- Manual user-device backups and restore; reinstallable dictionary data can be optional in archives.
- MVP statistics include reading volume/time, vocabulary state/changes, material progress, qualified translation-display history, and a count-ranked weekly report; Japanese volume primarily counts non-whitespace code points.
- Known terms remain in lookup rankings, Ignored terms are hidden by default, and neither parent links nor homographs merge lookup counts. Reports never change learning statuses.
- Backups include activity history and weekly-report state; completed-week reports use the user timezone and require no scheduler.
- AnkiConnect is deferred; frequent lookups receive export priority, with user confirmation and duplicate prevention.
- Audio with eventual synchronization and an AI grammar assistant are deferred; prepare module boundaries without placeholder implementations.
