# Statistics and weekly lookup reports

Status: agreed scope and intended behavior, not implemented functionality. This document is the counting-policy reference for the [requirements](requirements.md), [reader](reader.md), and future AnkiConnect integration.

## Reference products and selected scope

[LingQ's statistics guide](https://forum.lingq.com/t/understanding-your-statistics/2622124) describes reading volume, study time, reading speed, vocabulary created/known/learned, listening, lesson activity, translation usage, and motivation metrics such as coins and streaks.

[Lute's statistics implementation](https://github.com/LuteOrg/lute-v3/blob/master/lute/stats/service.py) tracks reading volume by language over time, accumulated totals, and a reading streak. Its [book statistics](https://luteorg.github.io/lute-manual/usage/books/stats.html) estimate vocabulary difficulty using a sample of the text rather than necessarily analyzing the whole book. Neither reference implies that their exact counting rules should be copied.

Yomi's MVP keeps the useful reading/vocabulary measures and adds a term-level translation-display history. Listening, speaking, writing, coins, competitive rankings, mandatory streak goals, artificial proficiency levels, reading speed, and book-difficulty estimates are not required for this statistics scope.

## MVP dashboard

All metrics are scoped to the user and language. Provide Today, Last 7 days, Last 30 days, and All time, with daily activity charts where appropriate.

| Metric              | Meaning                                                                                           |
|---------------------|---------------------------------------------------------------------------------------------------|
| Reading volume      | Daily and cumulative reading activity; distinguish rereads from unique text coverage              |
| Active reading time | Time spent actively reading or consulting the reader's term panel, excluding idle/background time |
| Vocabulary state    | Current counts of personal Learning, Known, and Ignored terms; not dictionary-entry totals        |
| Vocabulary changes  | Terms added and terms entering Known during a period, with direct versus synchronized provenance  |
| Material progress   | Completed sections/documents and current reading position                                         |
| Translation views   | Qualified definition displays, with a per-term ranking and weekly summary                         |

For Japanese, the primary reading-volume unit is canonical Unicode code points excluding whitespace; punctuation remains included. Word counts are optional analyzer-dependent estimates and must be labeled as such. Arbitrary multi-token terms and tokenization changes must not silently redefine historical reading totals.

Opening or scrolling a document is not proof of reading. Automatic volume tracking is an estimate based on visibility time and sequential progress, not an assertion that the user understood the text. Do not treat all imported or rendered text as read. Separate activity volume, unique coverage, and reading position; none is a substitute for the others.

Vocabulary status totals count personal term identities, not appearances in texts. They are not a claim about unique dictionary-form families or proficiency. Expose automatic family synchronization separately from explicit changes. A retry or a no-op status assignment must not produce another transition. Repeated changes to one term must not be presented as multiple newly learned unique words; distinguish event counts from distinct-term counts.

## Automatic reading tracking

Automatic tracking is enabled by default and can be disabled without losing manual confirmation. Its policy is configurable in reader settings, not hidden in code. Keep the initial algorithm deterministic; do not automatically learn a reading speed from statistics that the same heuristic generated.

1. Divide canonical section text into stable logical fragments independent of visual lines, viewport size, font, or writing mode.
2. Accumulate eligible visible time only while the reader is active and the required fraction of the fragment is visible.
3. Derive a minimum exposure duration from fragment length and the configured reading pace.
4. On sequential forward progress, credit only eligible fragments that were actually exposed long enough. Do not credit unseen intervening ranges after jumps, search navigation, or scrollbar dragging.
5. Handle the last fragment through manual confirmation/completion when no further forward movement occurs.

The same policy must work for horizontal text and TBRL. A setting controls visibility eligibility, not the physical scroll direction. Resizing, font changes, switching layout, restoring position, or changing tabs must not look like new reading progress.

Source-range coverage, not screen coordinates or repeated timer expiry, prevents double counting. Returning to a credited range, reloading, or opening another tab must not add another first-read credit. Rereading uses an explicit action/session rather than being inferred from backtracking. The exact reread controls and fragment partitioning are implementation details to validate in the prototype.

### User-facing settings

| Setting | Behavior |
| --- | --- |
| Automatic reading tracking | Enable/disable estimated volume credit; manual confirmation always remains available |
| Preset | Conservative / Balanced / Fast; initial default Balanced, with numerical values selected after prototype testing |
| Reading pace | Expected rate per language; Japanese uses non-whitespace characters per minute |
| Minimum visible portion | Required visible fraction before a fragment accumulates eligible exposure |
| Idle timeout | Pause active-time and automatic exposure accounting after inactivity; initial default five minutes |
| Show tracking indicators | Optional, unobtrusive credited/pending fragment indicators for understanding and tuning the heuristic |
| Reset to defaults | Restore preset/default settings without rewriting reading history |

Keep the common controls simple and place exact parameters under Advanced. Explain rate units and how pace affects the threshold. Do not require users to independently tune both reading pace and an equivalent per-fragment duration. Validate configuration ranges; numeric pace/visibility defaults and preset values require real-reading tests rather than invented accuracy claims.

Only one active, visible reader tab may accrue active time at once. Idle or background time is excluded; return to active reading through user interaction/resume. Consulting the dictionary can contribute active study time, but must not multiply text exposure or credit the whole screen. Separate the time metric from volume eligibility. Fine-grained focus and dictionary-overlay behavior remains a prototype decision.

### Manual control and history

- **Mark read up to here** explicitly confirms a within-section prefix, with its scope visible before applying.
- **Complete section** confirms the section, including the final fragment.
- Manual confirmation credits only missing coverage; it does not add the section total again on top of automatic credits.
- Provide a way to correct an erroneous reading credit; exact correction UI remains to be designed.
- Reading position is saved independently and promptly, without waiting for exposure or confirmation.
- Neither automatic nor manual reading confirmation changes vocabulary statuses. Scrolling never marks a word Known.
- Configuration changes affect future evaluation only. Do not automatically recalculate history or retroactively credit old exposure under a new threshold.
- Preserve credit provenance (estimated/manual/correction/reread) and enough policy/version information to interpret historical totals. Include settings and credits in backups.

### LingQ reference and limits of evidence

In [a 2022 team explanation](https://forum.lingq.com/t/updates-to-lingq-5/6285/76), LingQ described a minimum page dwell time derived from word count and a general average reading speed. [A 2024 support reply](https://forum.lingq.com/t/how-to-stop-automatic-word-reading-increase/638981/7) describes crediting the previous page when changing pages. These are historical explanations, not a complete specification of the current application.

The [November 2026 Scroll Mode guide](https://forum.lingq.com/t/scroll-mode-in-the-reader/2622812) documents continuous text and deferred handling of blue-word statuses. It does not disclose an equivalent per-fragment reading-volume algorithm. Do not confuse vocabulary status handling with volume tracking or claim Yomi's visibility/progression heuristic is a verified copy of current LingQ behavior.

## Coverage and completion

Current completion is derived from effective first-read source coverage, not an independently editable flag or the saved reading position. A persisted completion field may be maintained as a projection, but it must obey this policy.

Use the reading-volume units and exclusions defined in [MVP dashboard](#mvp-dashboard) to determine the text requiring coverage; do not introduce a separate completion denominator. Evaluate the union of valid credited ranges after corrections, not summed overlapping credits or a rounded display percentage. A section is complete only when **every counted source position is covered**: a displayed rounded 100% is not sufficient.

Estimated automatic credits and explicit manual credits both contribute to coverage while retaining their provenance. Completion means complete under the tracking policy, not proof of comprehension or manual confirmation of every fragment.

| Change                                                          | Completion result                                                                              |
|-----------------------------------------------------------------|------------------------------------------------------------------------------------------------|
| A non-empty section reaches exact full coverage                 | Automatically complete the section                                                             |
| Complete section                                                | Credit its missing coverage under the manual-control policy; derive completion from the result |
| Mark read up to here covers the whole section                   | Derive the same completion result                                                              |
| A credit correction leaves a counted gap in a completed section | Revoke that section's completion                                                               |
| All counted sections are complete                               | Complete the document                                                                          |
| A counted section of a completed document becomes incomplete    | Revoke the document's completion                                                               |

Sections with no counted text require no reading and do not block document completion; they generate no separate completion achievement. Reject imports whose entire document has no counted text, rather than completing an empty document by default.

Navigating to the end does not grant coverage, and returning to an earlier position does not revoke it. Explicit rereads track additional activity separately without clearing first-read coverage or generating another first-completion event for an already complete material. Archiving/unarchiving is orthogonal under the [lifecycle policy](domain-model.md#archiving-and-deletion-policy). Vocabulary statuses are unaffected. Heuristic-setting changes do not reevaluate historical credits and therefore cannot change completion by themselves.

### Completion history and period statistics

- Record a timestamped completion event only on an actual incomplete-to-complete transition, for each affected non-empty section/document. Preserve its relationship to the originating coverage operation and credit provenance.
- When a correction removes completion, retain the original event and record an invalidation linked to it; do not erase history. A later real incomplete-to-complete transition creates a new event at that time, not a reinstatement of the old timestamp.
- Repeating completion on an already complete section or retrying the same operation produces neither duplicate volume nor another completion event.
- Update coverage, derived section/document completion, and corresponding completion/invalidation records atomically. Failed operations leave them unchanged; retries are idempotent.
- **Completed in a period** counts distinct material identities with a non-invalidated completion event timestamp in that period. Count sections and documents separately; multiple events for one identity do not inflate its count within a period. Current completed totals are derived current states, not lifetime event totals.
- Explicit correction may revise an earlier period's completion count by invalidating its event. This is intentional user correction, not the prohibited automatic historical recalculation on configuration changes. Preserve the audit trail and use the normal reporting timezone boundaries.
- Include completion/invalidation history in backup/restore. Rebuilding projections must reproduce the same current states and period counts without emitting fresh completion events.

## What counts as a translation view

A view is one user-requested display of a concrete term's translation/definition in the reader panel.

| Action                                                                           | Count                                                      |
|----------------------------------------------------------------------------------|------------------------------------------------------------|
| Open a definition successfully for a selected term                               | One                                                        |
| Close the panel and deliberately reopen the definition later                     | One additional view                                        |
| Rerender, retry event delivery, refetch, or restore the same open panel          | No additional view                                         |
| Switch dictionary sources for the same term during the same panel opening        | No additional view                                         |
| Expand the same quick definition preview into the full right-hand editor         | No additional view                                         |
| Prefetch data or display a loading/error state                                   | None                                                       |
| Open a panel that shows only readings, notes, or candidates without a definition | None                                                       |
| Open an external dictionary website                                              | Separate navigation event, not a verified translation view |

Use a logical display identifier so technical retries are idempotent. Preserve it when a near-word preview expands into the full editor; moving the same lookup between surfaces is not reopening it. One opening may produce multiple network responses but only one view for the same selected lexical term. Selecting a different lexical candidate and actually displaying its definition is a separate view for that candidate. Viewing a definition counts independently of saving or cancelling editor changes; merely mounting a preview does not qualify unless the definition was actually shown at the user's request.

Record user, language, event/display identity, timestamp, selected lexical identity when available, surface text, and document/section/range context. Include source provenance where available. UTC timestamps and a user timezone preference support consistent local reporting.

Viewing a dictionary definition must not force a term into Learning or require adding it to the saved vocabulary. A stable lexical reference may come from a saved term or a dictionary-backed identity; exact storage and merging rules remain to be designed. History must remain usable after dictionary replacement or removal.

## Ambiguity and grouping

- Count `変える` and `替える` separately even when both were looked up through surface text `かえる`.
- Preserve unresolved lookups separately instead of assigning them to every candidate or to whichever candidate is Known.
- Merely displaying a list of candidates is not one definition view for each candidate.
- Preserve the interpretation captured for the event; later parent edits or reanalysis must not silently reattribute history.
- Initial ranking is by concrete lexical term. Do not merge a connected status family or terms sharing arbitrary parents.
- Future dictionary-form grouping can show totals with an expandable breakdown, but it requires explicit grouping semantics and is not the MVP default.

## Most looked-up terms

Rank by the number of qualified definition displays in the selected period, descending. There is no hidden difficulty, frequency-normalization, or memory score. Break equal counts by latest lookup first, then stable lexical identity for deterministic ordering. Show 20 rows per page with pagination.

| Term     | Translation views | Distinct days | Current status |
|----------|-------------------|---------------|----------------|
| 曖昧     | 12                | 4             | Learning       |
| 換える   | 8                 | 3             | Known          |
| せっかく | 6                 | 2             | Learning       |

Distinct days means the number of different local calendar dates with at least one qualified view in the selected period: ten views on one day is one distinct day; two views on each of five days is five. It does not affect ranking.

Each row also exposes the latest lookup time and source contexts. Known terms remain eligible: repeated consultation can be useful even after a term was marked Known. Ignored terms are hidden by default, with a way to include them. Unresolved activity is shown separately, not merged into a resolved term's total.

The report measures consultation, not retention. Frequent appearances, nuanced meanings, and curiosity can all produce repeated lookups. Do not automatically lower learning status, unlink terms, or create Anki notes from this signal.

## Weekly delivery

Use the previous completed Monday-through-Sunday calendar week in the user's timezone, not a rolling seven-day interval. Keep this distinct from the dashboard's Last 7 days filter.

On the first application visit after a week ends, offer that week's summary. Record whether it has been presented/dismissed so a rerender does not repeatedly show it. The report remains accessible on demand. No background scheduler, email, push service, or external infrastructure is needed in MVP; calculate it from stored events when requested.

Persist UTC event timestamps and use local period boundaries for queries. Initialize the timezone from the browser on first setup, save it in user preferences, and allow changes in settings rather than silently following every browser or server timezone change. Reporting/presentation behavior after an explicit timezone change still needs edge-case rules.

## Future AnkiConnect integration

AnkiConnect is outside MVP. Later, the report should act as a prioritized selection queue, ordered by lookup count. The user chooses terms and confirms export; it is not an automatic conversion of all viewed definitions into cards.

Prepare the domain boundaries to support:

- Export of the term, reading, selected definition, example sentence, and source.
- Configurable deck, note type, and field mapping.
- Stable export identity and an exported-note record for duplicate prevention across repeated exports.
- A visible already-added state; exporting must not itself alter learning status.
- A separate adapter, independent of lookup collection and ranking.

AnkiConnect runs on the machine with Anki, which may not be the Linux Docker host. Deployment must explicitly address connectivity and origin/access restrictions. Do not assume backend `localhost` reaches the user's desktop or require public exposure of AnkiConnect. There is no Anki adapter or placeholder implementation in MVP.

## Persistence, recovery, and acceptance

Reading activity and credit provenance, completion/invalidation history, heuristic settings, qualified views, external navigation events if collected, status-change provenance, timezone preference, and weekly-report presentation state are personal data. Retain history without automatic expiry and include it in normal backup/restore. Reports can be computed projections; materialized aggregates must be rebuildable without losing source history. Explicit corrections are not permission to silently reclassify estimated credits as confirmed reading.

Document and personal-term lifecycle effects on current vocabulary totals, historical events, contexts, report links, and recovery follow the [archiving and deletion policy](domain-model.md#archiving-and-deletion-policy), including its acceptance coverage; do not define a separate trash/deletion/archive-counting policy here.

Acceptance scenarios:

1. One successful definition opening plus rerenders/retries yields one view; closing and reopening yields two.
2. Switching dictionary sources within an opening does not inflate the same term's count.
3. Prefetch, failed lookup, or candidate-only display does not increase qualified views.
4. An unresolved `かえる` is not counted under all candidates; selected `変える` and `替える` remain distinct.
5. Known terms appear in rankings; Ignored terms are hidden by default; no status changes as a side effect of reporting.
6. Counts of 12, 8, and 6 sort in that order regardless of distinct lookup days or statuses.
7. Local week boundaries and the dashboard's rolling interval produce explicitly different reports where expected.
8. A weekly summary is offered after week end without a scheduler and remains accessible after dismissal.
9. Status synchronization records affected terms with provenance but does not inflate explicit learning actions.
10. Restore reproduces lookup totals and report presentation state, including history whose dictionary is no longer installed.
11. Sequential eligible reading credits exposed fragments, but fast jumps do not credit skipped text; test Chrome and Firefox in both writing modes.
12. Revisiting, reloading, resizing, changing writing mode, or opening another tab does not duplicate credited ranges or active time.
13. Idle/background time stops accumulation. Dictionary consultation does not automatically credit an entire viewport.
14. Manual prefix/section confirmation adds only missing coverage, including the final fragment, and never changes word statuses.
15. Presets, advanced controls, indicators, tracking disable, and reset work without retroactively recalculating history.
16. Distinct days counts local dates rather than views; ties use latest lookup, and weekly reports use Monday-through-Sunday boundaries.
17. A preview expanded into the full editor yields one view for that lookup; cancelling draft changes does not erase the display event or create a personal term.
18. Reach exact full coverage through automatic/manual credits and verify section completion; a rounded 100% with an actual gap remains incomplete. Repeated confirmation/retries create no duplicate credits or completion events.
19. Complete all counted sections and verify document completion. Correct coverage to reopen one section and the document, preserving linked invalidation history and adjusting period counts; re-complete without inflating distinct-material counts.
20. Verify position changes, backtracking, explicit rereading, archive/unarchive, and heuristic-setting changes do not independently alter first-read completion or learning statuses.
21. Empty sections neither block completion nor create achievements; reject a wholly empty document. Cover rollback, backup/restore, and projection rebuilding without new completion events.
