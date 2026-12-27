# Open questions

Only unresolved details belong here. Agreed defaults are recorded below to avoid accidentally reopening them.

## Before vocabulary persistence and synchronization

- Specify the status-change preview UI and transaction-level fixtures for agreed parent-adoption, preserve-on-unlink, replacement, and second-parent rules; these rules are no longer open product questions.
- Verify deeper-chain synchronization and cycle prevention with transaction-level tests. The default is bidirectional family synchronization, not one-way inheritance.
- How are equivalent dictionary entries and manually created terms deduplicated without merging homographs or different senses?
- What confidence rules justify an unambiguous automatic occurrence binding? Unknown/ambiguous cases must not become Known from candidates alone.
- Define the exact storage representation of surface aliases, candidate lists, and scoped suggestion dismissals. Their required behavior is already agreed.

## Statistics implementation details

The product discussion has happened; MVP metrics and lookup ranking are specified in [statistics](statistics.md). Do not defer the agreed statistics scope pending another general discussion.

- Tune fragment granularity, visibility fraction, per-language pace defaults, numerical preset values, and sequential-movement detection in the Chrome/Firefox prototype. Convenient user-facing controls and manual confirmation are required, not deferred.
- Specify exposure accumulation across partial visibility and interruptions, dictionary-panel focus/occlusion, final-fragment handling, and safe behavior when settings change mid-fragment. Do not retroactively recalculate historical credits.
- Design the correction UI and explicit reread action/session boundaries; do not infer rereads from backtracking. Default idle pause is five minutes and active time is single-tab; choose precise resume/ownership mechanics.
- Specify stable lexical lookup identity and reconciliation before a term is saved, across duplicate dictionaries, and after resource removal. Do not force vocabulary creation or merge homographs to simplify events.
- Define the event/display identifier lifecycle and delivery deduplication window. A deliberate reopening is a new view; a transport retry is not.
- Define reporting/presentation behavior after an explicit timezone change or several missed weeks. Monday-through-Sunday weeks, saved browser-initialized timezone, 20-row pagination, and latest-lookup tie-breaking are settled defaults.
- Any future manual history cleanup must be explicit; the default is no automatic expiry.
- Finalize labels for distinct terms entering Known versus transition events, and direct versus synchronized changes. Current counts are personal terms, not automatic family/proficiency estimates.

## Before import and reader completion

- Finalize theme tokens, CJK/UI fonts, status colors, and right-panel sizing against the supplied screenshot. It is the agreed visual reference, not an open choice of design direction; request the same image as a repository asset if needed.
- Specify the quick-preview activation/expansion gesture and dirty-edit save/discard/cancel interaction, including parent-navigation return behavior. Preserve one lookup identity across preview/editor surfaces.
- Select supported desktop Chrome and Firefox versions for the acceptance matrix. Browser families are settled; mobile Safari is deferred.
- Specify keyboard bindings and interaction details in horizontal and TBRL modes, including auto-scroll during selection.
- Choose precise TXT annotation syntaxes for furigana removal; define preview and malformed-input behavior.
- Define EPUB section splitting, non-text-content handling, and upload/archive expansion limits.
- Select the initial JMdict-derived Yomitan download source and the exact supported structured-definition subset. Warn about unsupported features rather than promising full compatibility.
- Define rendering tie-breakers for equal-length automatic matches and the UI for choosing between conflicting manual ranges. General overlap precedence is settled.
- Benchmark the initial targets (roughly one second per prepared 50,000-code-point section and 200 ms local lookup) on an agreed reference machine; choose limits for larger sections.

## Before deployment and recovery

- Which Linux host CPU architecture and minimum resources must be supported?
- Design safe one-time first-run provisioning and the exact in-container administrator password-reset command; those flows are agreed, not a reason to add public registration.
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
- Mantine with shared custom theming and reusable controls; custom range-aware/TBRL reader, no second competing UI kit.
- Visual direction follows the user's supplied LingQ screenshot, while right-hand term editing follows Lute v3 functionality with explicit Save/Cancel and dirty-edit protection.
- Quick-preview expansion does not duplicate translation views; lookup does not force vocabulary saving. Functional parent tags and real statuses are not prohibited by anti-template guidance.
- Frontend Slop Guard is the recommended review skill, not an installed tool; optional Impeccable does not mandate adding a second instruction/tool stack.
- Linux with a small Debian-based runtime; private-network access, local alias, and password/session authentication.
- Kagome for Japanese; language-aware core without a custom-language creation UI in MVP.
- Arbitrary sub-token/multi-token selection and notes across paragraphs within one section; no cross-section selection.
- Continuous scrolling, desktop Chrome/Firefox, horizontal and TBRL reading in MVP. Mobile Safari/adaptation and RTL scripts are deferred.
- New/Learning/Known/Ignored, one Learning stage, optional single-parent bidirectional linking as in Lute; multiple parents disable linking.
- Enabling a status link adopts the parent's status; unlink/removal/second-parent disabling retains the current child status. Retained linking after replacement adopts the new parent's status. Preview consequences before saving.
- Unresolved ambiguous occurrences remain New with an ambiguity indicator; term selection is contextual.
- Dictionary senses do not automatically become separate personal terms; allow explicit separate entries and definition selection.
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
- Automatic estimated read tracking combines eligible visibility time and sequential progression with source-range deduplication; provide manual prefix/section confirmation and corrections. Scrolling and completion never change word statuses.
- Expose enable/disable, presets, per-language pace, Advanced visibility/idle controls, indicators, and reset. Configuration applies prospectively only; position saving is independent.
- Initial idle timeout is five minutes, active time accrues in one active visible tab, and rereads are explicit. Do not automatically calibrate pace from the heuristic's own estimates.
- Monday-through-Sunday reports, browser-initialized saved timezone, 20 rows per page, latest-lookup tie-breaking, and no automatic history deletion. Distinct days is informational, not a ranking weight.
- One-time first-run account setup and an administrator password-recovery command inside the container.
- AnkiConnect is deferred; frequent lookups receive export priority, with user confirmation and duplicate prevention.
- Audio with eventual synchronization and an AI grammar assistant are deferred; prepare module boundaries without placeholder implementations.
