# Domain model

This is a conceptual model, not a finalized SQL schema. Names and storage details may change during implementation.

## Entities

| Entity                     | Responsibility                                                                                                   |
|----------------------------|------------------------------------------------------------------------------------------------------------------|
| `User`                     | Single persistent account identity, password hash, and ownership of personal state                               |
| `Session`                  | Revocable authenticated session for the single user                                                              |
| `Language`                 | Internal identity, display name, optional BCP 47 tag, direction, analyzer configuration, and display preferences |
| `Document`                 | Title, language, source metadata, and reading state                                                              |
| `DocumentSection`          | Ordered immutable canonical text produced by import; source file retained separately                             |
| `Analysis`                 | Analyzer identity/version, configuration, relevant resource versions, and processing state for a section         |
| `Token`                    | Analysis-specific source range and optional reading, dictionary-form candidates, and grammatical metadata        |
| `Term`                     | Personal word, fragment, or expression in one language, with learning state and user-owned information           |
| `TermParent`               | Directed relationship from a child term to a parent term; linking eligibility depends on parent count            |
| `Occurrence`               | Source range with resolution state, candidate terms, and an optional chosen term; automatic/manual provenance    |
| `ParentSuggestion`         | Derived candidate parent information; persistence is optional                                                    |
| `SuggestionDismissal`      | User rejection of a suggestion with explicit occurrence or term-level scope                                      |
| `Note`                     | Unicode Markdown attached to a term or any contextual source range                                               |
| `DictionarySource`         | Local dataset, URL template, or API adapter configuration and provenance                                         |
| `DictionaryEntry`          | Source-owned structured lexical data, where available                                                            |
| `TermDictionaryEntry`      | Optional association between a personal term and dictionary entries                                              |
| `ReadingProgress`          | Position within a document and section                                                                           |
| `ReaderPreferences`        | Font size, horizontal/TBRL layout, tracking enable/preset, per-language pace, visibility/idle settings, and indicators |
| `ReadingActivity`          | Source-range credits with estimated/manual/correction/reread provenance and active intervals, distinct from position |
| `TranslationView`          | Idempotent qualified definition display with captured lexical identity, UTC time, and source context             |
| `DictionaryNavigation`     | Separate external-lookup action, not proof of a translation display; collected only when supported               |
| `TermStatusChange`         | Previous/new status, operation identity, and explicit versus family-synchronized provenance                      |
| `StatisticsPreferences`    | User timezone and reporting settings                                                                             |
| `WeeklyReportPresentation` | Which completed week's summary has been offered or dismissed                                                     |

## Key relationships

```text
Language --< Document --< DocumentSection --< Analysis --< Token
    |                         |
    +--< Term                 +--< Occurrence >-- Term
          |
          +--< TermParent >-- Term
          +--< TermDictionaryEntry >-- DictionaryEntry >-- DictionarySource
```

Sources may support multiple language pairs. The diagram does not require each dictionary to belong to exactly one language.

The diagram omits account ownership, activity records, and candidate associations for readability. Vocabulary, notes, settings, reading activity, and statistics belong to the single account. An unresolved occurrence has no chosen term; the occurrence-to-term edge is optional until resolution.

## Terms are not tokens or dictionary entries

- A token is the analyzer's interpretation of a source range.
- A term is part of the user's vocabulary, even if no dictionary recognizes it.
- A dictionary entry belongs to a particular source and version.
- An occurrence connects a term to one concrete place in a text.

Kagome may produce multiple tokens for `食べなかった`; the user can still save the entire span as one term with `食べる` as a parent.

The model must not enforce uniqueness solely on `(language, written text)`: homographs, readings, and distinct lexical identities may require separate terms. Surface forms are searchable aliases/candidates, not sufficient identity keys. Exact duplicate detection and dictionary-entry merging still need implementation rules.

Do not create a separate personal term for every dictionary sense automatically. The user can explicitly create separate identities and choose relevant definitions when independent study is useful.

## Contextual disambiguation

Surface text `かえる` may refer to `変える`, `買える`, or `替える`. An occurrence stores the selected interpretation, not a global replacement rule for all equal strings. `買える` may itself have dictionary-form parent `買う`.

Before resolution, display New and an ambiguity indicator, regardless of whether one candidate is Known. Ambiguity is a separate resolution attribute, not a fifth learning status. Candidate enumeration and parent relationships are different concepts: do not create parent links simply because several dictionary matches exist.

Manual selection is authoritative. Automatic bindings are permitted only when unambiguous. These rules also apply to other languages, such as distinct senses of English `bank`.

## Parent relationships

Parents are normal terms, not special dictionary-only records. A term can have zero, one, or multiple parents. A parent relationship can express an inflectional connection or another explicit user-defined relationship; it does not assert that every parent is a linguistic lemma.

Invariants:

- No self-parent relationship or directed cycle.
- No duplicate edge between the same child and parent.
- Parent links stay within one language for the initial design; cross-language associations would be a separate feature.
- Automated candidates cannot silently replace user-confirmed relationships.
- Adding a global parent link is distinct from choosing which term applies to a particular occurrence.

Persist scoped suggestion rejections so reanalysis does not repeatedly restore a relationship the user explicitly removed. Scope is explicit: rejecting a candidate for one occurrence is not a language-wide ban on that relationship.

## Learning state

Statuses are **New, Learning, Known, Ignored**. Learning has one stage. Keep the representation extensible enough to add stages later without assuming a numerical proficiency ordering for Ignored.

The initial policy copies Lute's linked-family behavior:

- A term with exactly one parent can enable status linking; defaults depend on the relationship transition below, not parent count alone.
- A term with zero or multiple parents cannot enable status linking.
- Changing a linked child's status updates the parent and other linked family members; changing the parent does the same.
- A linked form cannot retain an independent explicit status. Disable linking before treating a difficult form separately.
- Merely being a candidate for an unresolved occurrence never grants its status to that occurrence.

Treat active status links as synchronization edges over the acyclic parent graph. Apply an explicit status change transactionally to the connected linked family, not through recursive frontend updates. Keep the policy isolated from the analyzer and UI so future changes are local. One-way inheritance and explicit child overrides are not competing defaults.

### Relationship transitions

Evaluate parent counts against the persisted state before the edit and the final state submitted on Save. Changes within an unsaved form have no synchronization side effects.

| Relationship change | Resulting link state | Status consequence |
| --- | --- | --- |
| No parents to one parent | Enabled by default in the form; user may disable before Save | If enabled, adopt the parent's status; otherwise preserve current statuses |
| One parent to no parents | Disabled | Preserve current statuses |
| One parent to multiple parents | Disabled | Preserve current statuses |
| Multiple parents to one parent | Remains disabled unless the user explicitly enables it | If explicitly enabled, adopt the remaining parent's status; otherwise preserve current statuses |
| Multiple parents to multiple parents | Disabled | Preserve current statuses |
| Replace the sole parent with linking retained | Enabled | Adopt the new parent's status; never propagate the old child's status into the new parent |
| Replace the sole parent with linking disabled | Disabled | Preserve current statuses |
| Explicitly enable linking with one parent | Enabled | Adopt the parent's status, including when existing statuses differ |
| Explicitly disable linking | Disabled | Preserve current statuses |

An unchanged sole parent retains the saved link state unless the user explicitly toggles it. Removing extra parents makes linking available but does not restore an earlier enabled state automatically. A replacement is one operation over the final parent set, not two separately committed transitions through zero parents.

### Propagation and transaction scope

Every connected group of active status links must have one shared status. Adopting a parent's status therefore applies to the child **and every descendant reachable through an uninterrupted chain of active status links**, at any depth. An inactive link stops propagation into that branch; ancestry alone does not synchronize statuses.

For relationship edits, detach any old status link before determining the child's resulting linked group. The destination parent's current status wins when a link is enabled or a linked parent is replaced. Its existing linked family already has that status and is not changed to the child's previous status. The former parent's remaining group keeps its current status. Disabling a link splits a group without changing the statuses of either resulting group.

Apply the final relationship set, effective link state, all required status updates, and status-change records atomically:

1. Validate the final parent set and reject self-links, duplicates, or cycles.
2. Resolve the effective link state using the transition table and any explicit user choice.
3. Determine groups after old links are detached and new links are applied; select the destination parent's status for any adoption.
4. Preview all terms whose statuses would change, including linked descendants, before Save. Revalidate against current persisted state on commit so the preview is not permission to apply stale consequences silently.
5. Commit relationships, statuses, and history together, or leave all unchanged on failure. Intermediate form edits and retries must not produce separate propagation or duplicate history.

Status changes caused by relationship edits are synchronized effects of that operation, not independent manual learning actions. Follow the [statistics provenance and counting policy](statistics.md#mvp-dashboard); do not emit a transition for a term whose status did not change.

Examples (arrows run from parent to child and denote active status links):

- Explicit status update: with `食べます` and `食べなかった` linked to `食べる`, setting `食べます` to Known makes all three Known. Unlink `食べなかった` first to study it independently as Learning.
- Parent replacement: initially `A: Learning -> B: Learning -> C: Learning`, with separate `X: Known`. Replacing B's parent A with X while retaining linking yields `X: Known -> B: Known -> C: Known`; A remains Learning. If B-to-C linking is disabled, C keeps its own status instead.

Transaction-level fixtures must cover each table row, manual opt-out/opt-in, multiple-to-single reduction without automatic re-enabling, linked descendants at multiple depths, inactive branch boundaries, preservation of the former parent's group, and atomic replacement without transient zero-parent effects. Also verify rollback and retry deduplication.

Vocabulary totals count personal term identities, not occurrences or arbitrary parent families. Record explicit changes separately from synchronized effects and distinguish repeated transition events from distinct terms entering Known. See [statistics](statistics.md); lookup ranking never changes status.

## Activity and lookup history

Keep reading position, estimated/manual credits, unique coverage, explicit rereads, corrections, and active intervals distinct. [Statistics](statistics.md) defines metric units and counting policy; analyzer changes must not rewrite history.

Stable logical tracking fragments reference canonical source ranges, not DOM lines, token IDs, page numbers, or physical scroll coordinates. Fragment granularity is an implementation choice; it does not require persisting high-frequency viewport telemetry. Persist credited ranges and enough policy/version metadata to interpret them. Deduplicate overlapping first-read credits across retries, tabs, reloads, and manual completion. Explicit rereads are separate from first-read coverage.

Tracking configuration is user-owned and backed up; historical credits retain their provenance when it changes. Unsaved exposure accumulation is not authoritative read coverage. See [settings and history](statistics.md#user-facing-settings) for prospective-only evaluation rules.

A `TranslationView` follows the [display qualification policy](statistics.md#what-counts-as-a-translation-view). Store its logical display/event identifier, captured lexical identity when resolved, surface text, language, UTC time, and section/range context. A saved `Term` reference may be absent; a durable dictionary-backed identity must support ranking without forcing vocabulary creation or Learning status.

Keep unresolved displays separate. A later parent edit, reanalysis, or different interpretation of another occurrence must not silently reattribute an earlier event. Dictionary replacement/removal must leave history interpretable. The exact stable lookup identity and merge policy remains an implementation detail.

Weekly reports are derived from events by concrete lexical identity, not parent family. Their presentation state is persistent user data, while aggregates may be rebuilt. Store the user timezone separately from UTC timestamps. History and presentation state must survive backup/restore.

Future Anki export records will map stable lexical/export identities to Anki note IDs for duplicate prevention. They are outside the MVP schema; do not add an empty integration model now.

## Source ranges

Persist and exchange ranges consistently as half-open intervals `[start, end)` in Unicode code points within an identified canonical section text revision. Convert explicitly to/from Go UTF-8 byte positions and DOM UTF-16 offsets. UI selection boundaries must respect grapheme clusters.

Range validity must be checked against the exact source text. An occurrence must not derive its permanent position from token sequence numbers or browser-generated markup.

Section text is immutable in MVP. Furigana cleanup and EPUB text extraction happen before this text and its ranges are created. Later text editing requires revisions and annotation migration rather than silent offset reuse.

Overlapping occurrences and notes are allowed. Manual bindings take priority over automatic matches; automatic matches prefer the longest span, while conflicting manual choices remain selectable. Notes use a separate visual layer. See [reader behavior](reader.md).

## Notes and dictionary data

Term notes express general user knowledge. Context notes refer to any particular text range, including multiple paragraphs, and can exist without a saved term. They cannot span sections. Store Markdown source and render it safely without arbitrary HTML.

Dictionary definitions are not user notes. Related parents' definitions can be displayed without copying records. Personal terms and notes must survive dictionary removal; dangling source references must be handled explicitly.

## Derived and authoritative data

- Original text and explicit user edits are authoritative.
- Tokens and unconfirmed suggestions are reproducible analysis outputs.
- Confirmed term relationships and manual occurrence bindings are user data, even when initially suggested automatically.
- Automatic annotations may be regenerated, but must not overwrite manual bindings.
