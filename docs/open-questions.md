# Open questions

Only unresolved details belong in the question lists. Consult the linked specifications rather than reopening agreed defaults.

## Before vocabulary persistence and synchronization

- Specify the preview UI for the agreed [relationship transitions and transaction scope](domain-model.md#relationship-transitions); implement the fixtures defined there rather than reopening the policy.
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

- Finalize theme tokens, CJK/UI fonts, status colors, and right-panel sizing against [the repository screenshot](images/visual-reference.png). The calm palette, minimal animation, and visual direction are agreed; exact tokens and dimensions still need prototype validation.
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

- Before adding permanent document/term deletion or term-Trash purging, decide how dependent annotations, parent links, contexts/snapshots, history, and report references are removed, retained, or anonymized. Reversible MVP operations are already defined in the [archiving and deletion policy](domain-model.md#archiving-and-deletion-policy).
- Which external dictionary URL and API adapters should follow local lookup?
- Which Yomitan extensions or additional dictionary formats matter next?
- How should future per-term furigana overrides interact with status-category filters when statuses change?
- How will canonical-text editing relocate annotations and reading position?
- Which additional languages/analyzers and RTL-script validation targets should come next? User-created language profiles are low priority.
- Which manga/image/OCR workflows justify implementation?
- Which AI provider and explanation persistence model should be used? The intended grammar-explanation workflow is agreed; no agent stub is needed now.
- Which audio synchronization workflow should be implemented when audio becomes a priority?
- How should the later AnkiConnect adapter reach the desktop Anki instance, and which decks/note types/field mappings and duplicate-update behavior should it support? Export priority and user confirmation are already agreed.

## Settled-decision references

- [Requirements](requirements.md): MVP and exclusions.
- [Technical decisions](technical-decisions.md): stack and deployment choices.
- [Domain model](domain-model.md): lexical identity, status transitions, source coordinates, and manual-data authority.
- [Reader](reader.md) and [frontend design](frontend-design.md): interactions and visual direction.
- [Statistics](statistics.md): required metrics, counting defaults, history, reports, and future export.
- [Project-local frontend checklist](../skills/frontend.md): implementation/review guidance subordinate to Yomi's requirements; no additional skills are required.
