# Reader behavior

## Two independent entry points

### Click an analyzed word

Clicking a token or a recognized occurrence opens a term panel with the selected source text, available readings, dictionary candidates, and personal vocabulary information.

The analyzer may identify a multi-token word occurrence, but the original tokens remain analysis data rather than mandatory selection boundaries.

### Select any text span

Dragging a selection opens actions for the exact selected text. Selection must not snap to Kagome token boundaries.

Required examples:

| Source | Allowed selection |
| --- | --- |
| `食べる` | `食` |
| `食べる` | `食べ` |
| `食べなかった` | The complete expression, even if analyzed as multiple tokens |
| A sentence | A phrase covering multiple tokens, spaces, or punctuation |

Arbitrary selection means independence from tokenization, not intentional splitting of UTF-16 surrogate pairs or combining character sequences. Selection boundaries should follow user-perceived characters.

## Selection actions

- Search the selected text in configured dictionary sources.
- Create or choose a personal term for the selection.
- Review automatic parent suggestions.
- Add one or more existing parents, or create a new parent inline.
- Replace or remove a parent.
- Add a contextual note without requiring a dictionary match.
- Change learning status, subject to the selected family-status policy.

Example panel, with proposed status-link behavior:

```text
Selected text: 食べなかった

Parents: [食べる ×] [+ Add parent]
[x] Link learning status to parent

Dictionary results: ...
Term note: ...
Context note: ...
```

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

## Rendering and persistence

- Render the original text without dropping whitespace or punctuation.
- Derive highlights from source ranges rather than rewriting the stored text.
- Preserve manual annotations after reanalysis or dictionary updates.
- Keep reading available when analysis or a dictionary source fails.
- Ensure display-only readings/furigana do not contaminate selected source text or saved offsets.
- Prepare rendering for mixed scripts and bidirectional text; do not assume one character equals one code point or one visual position.

Exact behavior for overlapping highlights, cross-section selection, mobile gestures, keyboard interaction, and furigana presentation requires decisions before the corresponding UI is implemented.

## Acceptance scenarios

1. Select part of a Kagome token and save it without changing the source text.
2. Select an entire inflected expression across token boundaries and assign `食べる` as parent.
3. Add two parents, save, reopen, and edit each parent independently.
4. Reject a suggestion, reanalyze, and verify that the manual decision is retained.
5. Bind identical written spans to different terms in different contexts.
6. Round-trip a selection containing supplementary Unicode characters or combining marks without corrupting the range.
7. Remove a dictionary source and verify that personal notes and term relationships remain.
