# Frontend design

Status: agreed visual direction and intended interactions, not an implemented frontend. See [reader behavior](reader.md) for functional rules and [requirements](requirements.md) for MVP scope.

## Primary reference

The primary visual reference is the user-provided screenshot at [`images/visual-reference.png`](images/visual-reference.png): a LingQ desktop reader with a white workspace, narrow central reading column, compact header, inline word highlights, small contextual lookup, and a tall dictionary panel anchored on the right.

![LingQ desktop reader visual reference: central reading text with inline highlights and a right-hand dictionary panel](images/visual-reference.png)

Use this repository image as the canonical reference during implementation and visual review. Do not substitute a different LingQ version or a component-library demo for it. The screenshot establishes visual direction; the scope exclusions and Lute-inspired editor requirements below still take precedence over individual controls shown in it.

The guiding split is:

- **Visual composition:** close to the supplied LingQ screenshot, not a generic dashboard or an unconstrained redesign.
- **Term editing:** functionally close to Lute v3, with explicit parents, linked status, definitions, reading, and editable notes, plus Yomi's contextual disambiguation and arbitrary-range support.
- **Product scope:** Yomi's agreed MVP, not every control visible in LingQ or every feature of Lute.

## Visual language

- Default to a white, quiet workspace with ample reading margins and a constrained horizontal text measure.
- Keep the title/source header and reader toolbar compact; the text is the primary content.
- Anchor the full term editor on the right rather than opening a blocking modal for each word.
- Use thin neutral boundaries, modest corner radii, and restrained shadows for actual floating surfaces.
- Keep vocabulary highlights inline; do not put each token into a card, button, or outlined box that disturbs text flow or selection.
- Keep the palette calm: white and neutral surfaces with restrained accents for meaningful vocabulary state, selection, and actions. No minimum hue count or decorative color quota is required.
- Keep animation minimal and limited to necessary interaction feedback. No decorative backgrounds, scroll reveals, animated counters, or animated text; respect reduced-motion preferences and preserve selection and reading-position stability.
- Keep the surrounding UI horizontal when the text switches to TBRL.
- Do not add Japanese motifs, illustrations, paper textures, or ornamental typography merely because Japanese is the first language. Yomi is multilingual.
- Choose readable UI and Japanese text fonts deliberately. Test actual CJK glyphs and vertical text; readability and the reference determine font choices, not generic font bans.

Exact tokens, font families, highlight colors, panel dimensions, and breakpoints will be validated in the prototype. The screenshot's blue highlighting does not by itself define every status color. Preserve non-color ways to identify statuses and keyboard focus.

Do not reproduce Premium promotion, coins, streak goals, audio playback controls, an AI mascot, or numbered learning stages from the screenshot. MVP uses continuous scrolling, not the pictured Page Mode. Provide horizontal/TBRL controls instead. Deferred features should not appear as dummy or disabled promotional controls.

## Component foundation: Mantine

Use **Mantine** as the React component foundation, themed to this reference rather than adopting its default look unchanged. Avoid adding a second competing component system.

| Area                              | Reuse                                                                            |
|-----------------------------------|----------------------------------------------------------------------------------|
| Header, navigation, right aside   | Mantine AppShell/layout primitives                                               |
| Library and vocabulary lists      | Tables, navigation, pagination, and reusable list compositions                   |
| Parent search and inline creation | Combobox-based controls with removable, navigable parent tags                    |
| Reader settings                   | Switches, sliders, inputs, segmented controls, and collapsible Advanced settings |
| Import, confirmation, errors      | File inputs, dialogs, modals, and notifications                                  |

Use ready-made compositions as implementation starting points, not templates to copy wholesale. Centralize colors, spacing, radii, typography, and shared control styling in the theme and reusable components.

The text renderer, source-range mapping, selection, annotations, tracking, and TBRL behavior remain custom application code. A standard UI kit does not supply these capabilities. Do not instantiate a heavy interactive library component per token. Prefer native scrolling/selection and verify any overlay or scroll wrapper does not break range capture or edge auto-scroll.

Links:

- [Mantine documentation](https://mantine.dev/)
- [Mantine GitHub](https://github.com/mantinedev/mantine)
- [Theme configuration](https://mantine.dev/theming/mantine-provider/)
- [AppShell](https://mantine.dev/core/app-shell/)
- [Combobox](https://mantine.dev/core/combobox/)
- [Mantine UI compositions](https://ui.mantine.dev/)
- [Navigation examples](https://ui.mantine.dev/category/navbars/)
- [Table examples](https://ui.mantine.dev/category/tables/)

[Radix Themes](https://www.radix-ui.com/themes/docs/overview/getting-started) was considered as an alternative, not a second selected dependency. Mantine provides more of the application-level building blocks required here.

## Full term editor

The right panel should present the following functional order, using compact sections rather than nested decorative cards:

1. **Selected text:** exact source range, independent of tokenizer boundaries.
2. **Term / interpretation:** the lexical identity chosen for this occurrence, with alternatives when ambiguous.
3. **Reading:** available pronunciation/reading information, not furigana above the source text.
4. **Parents:** search existing terms, create a parent inline, add/remove multiple parents, and navigate to a parent's editor.
5. **Link status to parent:** enabled only with exactly one parent, following the agreed synchronization policy.
6. **Status:** New / Learning / Known / Ignored; do not reproduce LingQ's numbered stage controls.
7. **Definitions:** dictionary results and the user-selected definition; allow manual definition entry when needed without overwriting source-owned data.
8. **Term note:** safe Unicode Markdown about the term.
9. **Context:** source sentence/range with the selection identified, and a separate contextual Markdown note.
10. **Save / Cancel:** explicit commit/discard of term-editor changes, including confirmed parent choices and contextual bindings.

Follow [reader behavior](reader.md#visual-shell-and-full-term-editor) for lookup without saving, explicit commit/discard, and dirty-edit protection. Visually distinguish local occurrence actions from global term/parent edits and preview family-wide status consequences under [Learning state](domain-model.md#learning-state).

## Quick lookup

A small near-word definition preview, as in the screenshot, can provide the lightweight lookup entry point. Full editing stays in the right panel. The exact activation gesture remains to be tested; do not make an incidental hover or prefetch count as deliberate consultation.

Preview-to-editor expansion preserves lookup/display identity under the [statistics policy](statistics.md#what-counts-as-a-translation-view); changing surfaces is not reopening the lookup.

Position the preview without covering the selected text unnecessarily, stealing an in-progress selection, or rewriting canonical text. Test horizontal and TBRL layouts in Chrome and Firefox.

## Project-local frontend skill

The project-local **Anti-Slop Frontend for Yomi**, named `anti-slop-frontend`, is at [`../skills/frontend.md`](../skills/frontend.md). Read this file before implementing or reviewing frontend work; its presence alone does not establish automatic discovery by an agent harness. It is a standalone project checklist, not a dependency on other skills.

Apply its functional correctness, security, accessibility, dependency verification, respect-for-existing-design, and rendered-verification guidance. Use its anti-template checks to catch meaningless badges, generic card grids, unnecessary effects, empty marketing copy, and nonfunctional controls. Parent tags, changing learning statuses, real reading progress, and dictionary-source controls are functional and must not be removed merely because they resemble a discouraged pattern.

### Project-specific precedence

Yomi's requirements, this design document, and the user's current instructions take precedence over generic Anti-Slop advice. The reference establishes a design direction even before frontend code exists; the absence of code is not permission for a redesign. Trend research and another design-system source are not prerequisites.

Retain the selected React/Vite/Mantine stack. Do not add a competing UI kit, framework-specific font APIs, animation libraries, tools, or assets merely to follow generic design advice. Additional installations or delegation require authorization under [AGENTS.md](../AGENTS.md#scope-and-change-discipline).

Verify Chrome and Firefox at relevant desktop sizes and zoom in both writing modes. Mobile layouts and Safari remain deferred. Intentional horizontal scrolling inside the TBRL reader is required; accidental page-level overflow must still be fixed. Browser verification uses available tools, not a mandatory external integration. Report unavailable checks honestly; documentation-only edits are not a browser-verified UI.

## Review criteria

- Compare the reader composition to the user's specific screenshot, not just to a library demo.
- Read the project-local frontend checklist and preserve the agreed scope and visual direction.
- Verify text prominence, header density, right-panel placement, and restrained decoration using real Japanese content.
- Exercise all editor fields, parent navigation, explicit save/cancel, and dirty-edit protection.
- Confirm quick-preview expansion does not duplicate lookup events or force vocabulary creation.
- Verify arbitrary selection and scrolling survive panel opening/closing in horizontal and TBRL modes.
- Keep absent/deferred features absent; accessibility and actual product state take precedence over superficial resemblance.
