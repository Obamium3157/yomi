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

Opening or scrolling a document is not proof of reading. The exact read-confirmation workflow, reread boundaries, and idle-time threshold still need implementation decisions. Do not treat all imported or rendered text as read. Separate activity volume, unique coverage, and reading position; none is a substitute for the others.

Vocabulary status totals count personal term identities, not appearances in texts. They are not a claim about unique dictionary-form families or proficiency. Expose automatic family synchronization separately from explicit changes. A retry or a no-op status assignment must not produce another transition. Repeated changes to one term must not be presented as multiple newly learned unique words; distinguish event counts from distinct-term counts.

## What counts as a translation view

A view is one user-requested display of a concrete term's translation/definition in the reader panel.

| Action                                                                           | Count                                                      |
|----------------------------------------------------------------------------------|------------------------------------------------------------|
| Open a definition successfully for a selected term                               | One                                                        |
| Close the panel and deliberately reopen the definition later                     | One additional view                                        |
| Rerender, retry event delivery, refetch, or restore the same open panel          | No additional view                                         |
| Switch dictionary sources for the same term during the same panel opening        | No additional view                                         |
| Prefetch data or display a loading/error state                                   | None                                                       |
| Open a panel that shows only readings, notes, or candidates without a definition | None                                                       |
| Open an external dictionary website                                              | Separate navigation event, not a verified translation view |

Use a logical display identifier so technical retries are idempotent. One opening may produce multiple network responses but only one view for the same selected lexical term. Selecting a different lexical candidate and actually displaying its definition is a separate view for that candidate.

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

Rank by the number of qualified definition displays in the selected period, descending. There is no hidden difficulty, frequency-normalization, or memory score. Tie-breaking may be deterministic, but must not be described as a different ranking metric.

| Term     | Translation views | Distinct days | Current status |
|----------|-------------------|---------------|----------------|
| 曖昧     | 12                | 4             | Learning       |
| 換える   | 8                 | 3             | Known          |
| せっかく | 6                 | 2             | Learning       |

Each row also exposes the latest lookup time and source contexts. Known terms remain eligible: repeated consultation can be useful even after a term was marked Known. Ignored terms are hidden by default, with a way to include them. Unresolved activity is shown separately, not merged into a resolved term's total.

The report measures consultation, not retention. Frequent appearances, nuanced meanings, and curiosity can all produce repeated lookups. Do not automatically lower learning status, unlink terms, or create Anki notes from this signal.

## Weekly delivery

Use the previous completed calendar week in the user's timezone, not a rolling seven-day interval. Keep this distinct from the dashboard's Last 7 days filter. The exact week-start convention remains an explicit setting/default to choose.

On the first application visit after a week ends, offer that week's summary. Record whether it has been presented/dismissed so a rerender does not repeatedly show it. The report remains accessible on demand. No background scheduler, email, push service, or external infrastructure is needed in MVP; calculate it from stored events when requested.

Persist UTC event timestamps and use local period boundaries for queries. Decide timezone-change behavior before implementation rather than mixing browser and server-local dates.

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

Reading activity, qualified views, external navigation events if collected, status-change provenance, timezone preference, and weekly-report presentation state are personal data. Include them in normal backup/restore. Reports can be computed projections; materialized aggregates must be rebuildable without losing source history.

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
