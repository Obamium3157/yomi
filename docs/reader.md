# Reader behavior

MVP target: desktop Chrome and Firefox, with horizontal text and TBRL. Mobile Safari is deferred with mobile adaptation. Features described here are planned, not implemented.

## Visual shell and full term editor

Follow [frontend design](frontend-design.md) for the visual shell, component foundation, panel field order, and excluded reference controls. This document owns editor interactions and selection behavior. Keep contextual binding distinct from global vocabulary changes.

Lookup works immediately without requiring a personal-term save or status change. Full-editor changes are explicitly saved/cancelled. Switching words, closing the panel, or opening a parent must protect dirty edits with save/discard/cancel rather than silently losing them or auto-saving parent suggestions. The act of viewing a definition remains a statistics event even if the user later cancels editing.

A lightweight near-word preview can expand into the full panel without blocking native selection. Preserve its logical lookup identity across surfaces under the [translation-view policy](statistics.md#what-counts-as-a-translation-view).

For saved personal entries, expose a separately confirmed **Delete term** action and access to Trash/restoration under the [term lifecycle policy](domain-model.md#personal-term-trash-and-restoration). Use that policy for affected bindings, parent links, historical views, and restore behavior rather than treating deletion as a status selection or an ordinary field Save. Unsaved new-term drafts can still be cancelled without creating a vocabulary entry.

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

The link checkbox follows [Learning state](domain-model.md#learning-state), including its eligibility/default and relationship-transition table. Preview affected statuses before saving relationship changes.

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

Present occurrence-specific lexical candidates separately from parent suggestions, following [Contextual disambiguation](domain-model.md#contextual-disambiguation). After resolution, show the chosen term's status for that occurrence. Allow user-created separate entries and definition selection for independent study; do not automatically split dictionary senses.

## Layout, ranges, and overlaps

- Horizontal mode scrolls vertically. TBRL uses `vertical-rl`, with top-to-bottom characters and right-to-left columns, and scrolls horizontally.
- The surrounding interface and dictionary panel stay horizontal.
- Do not create discrete reading pages in MVP. A viewport boundary is not a text boundary.
- Preserve native selection while scrolling. Do not remount selected content or virtualize away its DOM nodes.
- A note can span arbitrary text and multiple paragraphs within a section, but not sections.
- Store reading position using canonical text coordinates so font size and writing-mode changes do not invalidate it.

Example overlap in `日本語を勉強している。`: saved terms `日本` and `日本語` intersect; a whole-sentence note covers both and other terms. Preserve all records. Use a separate note-decoration layer, prefer manual bindings over automatic matches, and prefer the longest automatic match. If manual term ranges conflict, offer their alternatives in the panel. Arbitrary selection still accesses an inner fragment.

## Status interaction

Offer the four statuses from [Learning state](domain-model.md#learning-state). Indicate linking and the family-wide scope of status operations; independent study requires unlinking, not a local override.

## Notes and furigana

Term and contextual notes accept Unicode Markdown, rendered without arbitrary HTML. A contextual note does not require saving a term.

Import cleanup is specified in [Content import and reader layout](architecture.md#content-import-and-reader-layout). Do not display furigana in MVP; readings can appear in the dictionary panel.

Later furigana display must allow any combination of New, Learning, Known, and Ignored, plus per-term show/hide overrides. Generated reading markup must never alter source-text selection or offsets.

## Rendering and persistence

- Render the canonical imported text without dropping whitespace or punctuation.
- Derive highlights from source ranges rather than rewriting the stored text.
- Preserve manual annotations after reanalysis or dictionary updates.
- Keep reading available when analysis or a dictionary source fails.
- Convert persisted code-point ranges to browser UTF-16 DOM positions explicitly; keep grapheme-safe selection boundaries.
- Support mixed scripts without assuming one character equals one code point or visual position. RTL-script-specific behavior is deferred.

## Translation-view tracking

Confirm actual user-requested definition displays at the presentation boundary and retain lookup identity across preview/editor transitions. Capture lexical identity and source context independently of vocabulary saves or status changes. [Statistics](statistics.md#what-counts-as-a-translation-view) owns qualification, retries/reopening, candidate/source changes, external navigation, and report behavior; active time is separate from display events and volume credit.

## Configurable reading tracking

Expose the controls and defaults in [User-facing settings](statistics.md#user-facing-settings), with exact parameters under Advanced and optional unobtrusive credited/pending indicators. Apply the same source-based policy in horizontal and TBRL layouts.

Keep **Mark read up to here**, **Complete section**, correction, and explicit rereading accessible, with action scope clear before applying. Save position promptly regardless of tracking mode. [Automatic reading tracking](statistics.md#automatic-reading-tracking) owns visibility/progression eligibility, deduplication, active time, manual coverage, and prospective-only configuration changes. Neither scrolling nor read confirmation changes word statuses.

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
