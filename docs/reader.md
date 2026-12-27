# Reader behavior

MVP target: desktop Chrome and Firefox, with horizontal text and TBRL. Mobile Safari is deferred with mobile adaptation. Features described here are planned, not implemented.

## Visual shell and full term editor

Use the supplied LingQ screenshot as the primary visual reference and Lute v3 as the functional term-editing reference. The reader has a compact header, quiet white reading surface, inline highlights, and a right-hand full editor, implemented with a customized Mantine theme around the custom text renderer. See [frontend design](frontend-design.md) for component/source links and review rules.

Panel order: exact selected text, lexical interpretation, reading, parents, link-status control, New/Learning/Known/Ignored, definitions, term Markdown note, source context/contextual Markdown note, and Save/Cancel. Parents support search, multiple selection, inline creation, removal, and navigation to their own editor. Keep contextual binding distinct from global vocabulary changes.

Lookup works immediately without requiring a personal-term save or status change. Full-editor changes are explicitly saved/cancelled. Switching words, closing the panel, or opening a parent must protect dirty edits with save/discard/cancel rather than silently losing them or auto-saving parent suggestions. The act of viewing a definition remains a statistics event even if the user later cancels editing.

A lightweight near-word preview can expand into the full panel. Keep one logical display identity across that transition, so the same definition is not counted twice. Avoid blocking native selection or adding a UI component around every token. Do not copy the screenshot's promotional, audio, AI, numbered-stage, or paginated controls into the MVP.

## Two independent entry points

### Click an analyzed word

Clicking a token or a recognized occurrence opens a term panel with the selected source text, available readings, dictionary candidates, and personal vocabulary information.

The analyzer may identify a multi-token word occurrence, but the original tokens remain analysis data rather than mandatory selection boundaries.

### Select any text span

Dragging a selection opens actions for the exact selected text. Selection must not snap to Kagome token boundaries.

Required examples:

| Source         | Allowed selection                                            |
|----------------|--------------------------------------------------------------|
| `食べる`       | `食`                                                         |
| `食べる`       | `食べ`                                                       |
| `食べなかった` | The complete expression, even if analyzed as multiple tokens |
| A sentence     | A phrase covering multiple tokens, spaces, or punctuation    |

Arbitrary selection means independence from tokenization, not intentional splitting of UTF-16 surrogate pairs or combining character sequences. Selection boundaries should follow user-perceived characters.

## Selection actions

- Search the selected text in configured dictionary sources.
- Create or choose a personal term for the selection.
- Review automatic parent suggestions.
- Add one or more existing parents, or create a new parent inline.
- Replace or remove a parent.
- Add a contextual note without requiring a dictionary match.
- Change learning status, subject to the selected family-status policy.

Example panel:

```text
Selected text: 食べなかった

Parents: [食べる ×] [+ Add parent]
[x] Link learning status to parent

Dictionary results: ...
Term note: ...
Context note: ...
```

The link checkbox is enabled only with exactly one parent and is checked by default. It controls bidirectional family synchronization, not one-way inheritance. A form must be unlinked to have an independent status; adding a second parent disables linking. See [technical decisions](technical-decisions.md).

Enabling a link makes the child take the parent's status; disabling/removing a link or adding a second parent preserves the child's current status. Preview affected statuses before saving relationship changes. A parent replacement that leaves linking enabled adopts the new parent's status rather than silently updating the new parent from the old child status.

Parent tags are navigable to their term cards. A new parent's details must be user-controlled; automatic copying of every child field is not required.

## Parent suggestions

1. Inspect the selected source span and its overlapping analysis tokens.
2. Use Japanese morphological information and construction handling to generate candidates.
3. Consult structured dictionaries where available.
4. Present candidates or prefill an unambiguous parent in the editing form.
5. Let the user confirm, change, or remove the choice before saving.

Automatic prefilling is not permission to silently create permanent relationships or alter learning status. Unknown constructions must remain usable through manual entry.

Initial Japanese fixtures should include `食べたい`, `食べなかった`, and `食べました` with `食べる` as the expected ordinary parent, plus ambiguous and unknown expressions where no confident automatic choice should be made.

## Local versus global actions

Binding a selected span to a term applies to that occurrence. It must not reinterpret every matching substring in the library.

For example, selecting `食` inside `食べる` and attaching it to a chosen term does not automatically attach every `食` in every document to that term.

Editing a term's parent relationships is a vocabulary-level action. The panel should make this scope visible so a contextual correction is not confused with a global vocabulary edit.

## Contextual disambiguation

For `かえる`, show candidate interpretations such as `変える`, `買える`, and `替える`. A term such as `買える` can separately connect to its dictionary form `買う`.

Before a choice is made, display New and an ambiguity marker, even if a candidate is Known. Ambiguity is not an additional learning status. After the user chooses a term, show that term's status for this occurrence only. Do not apply a choice to every equal surface string.

Automatic binding is allowed when unambiguous. Manual bindings always win. Parent suggestions and competing lexical candidates are different lists and must not be conflated.

Do not automatically split every dictionary sense into a personal term. Allow user-created separate entries and definition selection where different interpretations need independent study.

## Layout, ranges, and overlaps

- Horizontal mode scrolls vertically. TBRL uses `vertical-rl`, with top-to-bottom characters and right-to-left columns, and scrolls horizontally.
- The surrounding interface and dictionary panel stay horizontal.
- Do not create discrete reading pages in MVP. A viewport boundary is not a text boundary.
- Preserve native selection while scrolling. Do not remount selected content or virtualize away its DOM nodes.
- A note can span arbitrary text and multiple paragraphs within a section, but not sections.
- Store reading position using canonical text coordinates so font size and writing-mode changes do not invalidate it.

Example overlap in `日本語を勉強している。`: saved terms `日本` and `日本語` intersect; a whole-sentence note covers both and other terms. Preserve all records. Use a separate note-decoration layer, prefer manual bindings over automatic matches, and prefer the longest automatic match. If manual term ranges conflict, offer their alternatives in the panel. Arbitrary selection still accesses an inner fragment.

## Status interaction

Offer New, Learning, Known, and Ignored. Learning has one stage. A status change on a linked term applies to its linked family in both directions. The panel should indicate linked status and make the scope of the operation visible.

For example, marking linked `食べます` Known also marks parent `食べる` and linked sibling `食べなかった` Known. Unlink the difficult form before assigning an independent Learning status. Do not implement silent local overrides while linking remains enabled.

## Notes and furigana

Term and contextual notes accept Unicode Markdown, rendered without arbitrary HTML. A contextual note does not require saving a term.

MVP imports remove supported furigana markup before canonical text and offsets are generated. EPUB cleanup preserves ruby base text and excludes reading annotations. TXT cleanup recognizes explicit syntax; ambiguous parentheses require optional previewed cleanup. Do not display furigana in MVP; readings can appear in the dictionary panel.

Later furigana display must allow any combination of New, Learning, Known, and Ignored, plus per-term show/hide overrides. Generated reading markup must never alter source-text selection or offsets.

## Rendering and persistence

- Render the canonical imported text without dropping whitespace or punctuation.
- Derive highlights from source ranges rather than rewriting the stored text.
- Preserve manual annotations after reanalysis or dictionary updates.
- Keep reading available when analysis or a dictionary source fails.
- Convert persisted code-point ranges to browser UTF-16 DOM positions explicitly; keep grapheme-safe selection boundaries.
- Support mixed scripts without assuming one character equals one code point or visual position. RTL-script-specific behavior is deferred.

## Translation-view tracking

When a user actually sees a selected term's definition, record one qualified view for that logical panel opening and lexical identity. Do not count clicks that fail to display a definition, prefetching, loading/error states, React rerenders, or duplicate event delivery. Changing dictionary sources for the same term in the same opening does not add another view; closing and deliberately reopening does.

If the user selects a different lexical candidate and its definition is displayed, record that candidate's view separately. Candidate-list display alone is not a view for every candidate. Unresolved activity must not be assigned to all meanings of `かえる`. External-site navigation is a separate event because the reader cannot verify that a translation was seen there.

Opening a definition does not require saving a term, marking it Learning, or lowering a Known status. Capture context for later review and count concrete identities rather than status-linked families. See [statistics](statistics.md) for the full policy.

The statistics screen provides on-demand reports. At the first visit after a calendar week ends, offer the prior week's Most looked-up terms report, using the user timezone and a persistent presentation marker. It ranks by count, includes Known terms, hides Ignored by default, and opens source contexts. This is a consultation-frequency report, not a memory assessment.

Track active reading time separately from panel-open events; exclude background and idle periods. Only one active visible tab accrues time; the initial idle timeout is five minutes and is configurable. Visibility or scrolling alone is not sufficient to credit reading volume.

## Configurable reading tracking

Estimate read coverage using time of eligible visibility together with sequential forward progress over stable logical source fragments. Do not equate scroll distance with read text or infer unseen ranges from a jump. Apply the same source-based rules to horizontal and TBRL modes.

Default to automatic tracking with manual controls always available. Reader settings offer:

- **Automatic reading tracking** on/off.
- **Conservative / Balanced / Fast** presets; numerical parameters are tuned in the prototype, with Balanced as the initial default.
- **Reading pace**, separately per language; Japanese uses non-whitespace characters per minute.
- **Minimum visible portion** and **Idle timeout** under Advanced.
- **Show tracking indicators** for unobtrusive credited/pending fragment feedback.
- **Reset to defaults**, without resetting reading history.

Derive exposure duration from fragment length and configured pace, rather than asking users to tune equivalent pace and duration fields independently. Do not automatically calibrate pace from the same uncertain reading estimates. Switching settings affects subsequent evaluation only; do not reprocess past exposure to change historical totals.

**Mark read up to here** confirms a section prefix; **Complete section** confirms the whole section, including the final fragment. Make the action scope clear. Both add only uncovered ranges, so completion cannot double-charge previously estimated volume. Provide a correction path for wrong credits. Neither manual confirmation nor scrolling changes word statuses.

Save reading position promptly regardless of tracking mode. Revisit/reload, font or viewport changes, and writing-mode switches must not duplicate credits. Rereading uses an explicit action/session rather than ordinary backward navigation. Dictionary consultation can count as active study time, but must not automatically credit every visible fragment. See [statistics](statistics.md) for the canonical counting policy and remaining tuning details.

## Keyboard, accessibility, and performance

Provide keyboard access to lookup, panels, and status changes; retain visible focus and avoid intercepting shortcuts while typing notes. Do not communicate status through color alone. Test desktop Chrome and Firefox; exact supported versions and bindings remain implementation details. Selection at the edge should auto-scroll the reader without breaking the selection in either writing mode.

Prototype targets: open a prepared section of 50,000 code points in approximately one second and complete local lookup in approximately 200 ms on an agreed reference machine. These targets exclude initial import/analysis and are not measured guarantees. Check both writing modes before introducing virtualization. Mobile gestures and responsive layouts are deferred.

## Acceptance scenarios

1. Select part of a Kagome token and save it without changing the source text.
2. Select an entire inflected expression across token boundaries and assign `食べる` as parent.
3. Add two parents, save, reopen, and edit each parent independently.
4. Reject a suggestion, reanalyze, and verify that the manual decision is retained.
5. Bind identical written spans to different terms in different contexts.
6. Round-trip a selection containing supplementary Unicode characters or combining marks without corrupting the range.
7. Remove a dictionary source and verify that personal notes and term relationships remain.
8. Select text across paragraphs and beyond the viewport in horizontal and TBRL modes; section boundaries remain hard limits.
9. Keep an unresolved `かえる` New when `変える` is Known, then resolve only one occurrence to `替える`.
10. Change a linked child's status and verify parent/sibling synchronization; unlink a difficult form and verify independence.
11. Import ruby-bearing EPUB and explicitly annotated TXT without reading text entering canonical content; preview ambiguous cleanup.
12. Display overlapping term and note ranges without losing access to inner terms.
13. Render Markdown safely and preserve multilingual note content after reopening.
14. Count one qualified view across source-tab changes, rerenders, and delivery retries; count a deliberate reopening again.
15. View two homograph definitions and verify separate identities and contexts in reports, without forced vocabulary/status changes.
16. Offer the completed-week report once without a scheduler and retain access after dismissal. Additional statistics scenarios are listed in [statistics](statistics.md).
17. Tune tracking through presets/Advanced and inspect optional indicators without any code changes or historical recalculation.
18. Scroll normally, jump, backtrack, reload, and change layout; credit eligible sequential coverage only once. Complete manually without duplicating that coverage.
19. Disable tracking and verify manual confirmation, position saving, dictionary lookup tracking, and unchanged vocabulary statuses still work.
20. Expand a quick definition preview into the right panel and verify one translation view for the same lookup, not two.
21. Navigate to another word/parent or close the editor with dirty edits; verify save/discard/cancel protection and correct action scope.
22. Compare the reader shell against the supplied screenshot while retaining the agreed Lute-like editor functions and excluding deferred controls.
