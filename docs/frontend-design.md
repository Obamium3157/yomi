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
- Use color for meaningful vocabulary state, selection, and actions rather than decorative emphasis.
- Keep the surrounding UI horizontal when the text switches to TBRL.
- Do not add Japanese motifs, illustrations, paper textures, or ornamental typography merely because Japanese is the first language. Yomi is multilingual.
- Choose readable UI and Japanese text fonts deliberately. Test actual CJK glyphs and vertical text; generic font bans from a style skill do not override readability or the reference.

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

Dictionary lookup starts when the selection is opened; it does not require saving or adding the term to personal vocabulary. Merely opening the panel does not change learning status. Show local occurrence actions separately from global term/parent edits and preview family-wide status consequences.

Protect dirty edits when selecting another word, closing the editor, or navigating to a parent: offer save/discard/cancel rather than silently losing changes or auto-saving an unconfirmed relationship. Lookup-view events are independent of editor saves; cancelling an edit does not erase the fact that a definition was viewed.

## Quick lookup

A small near-word definition preview, as in the screenshot, can provide the lightweight lookup entry point. Full editing stays in the right panel. The exact activation gesture remains to be tested; do not make an incidental hover or prefetch count as deliberate consultation.

When a user expands the same lookup from preview into the full editor, preserve the logical lookup/display identity. One selected term shown first in the preview and then in the panel is **one** qualified translation view, not two. A different selected interpretation is counted separately under the [statistics policy](statistics.md).

Position the preview without covering the selected text unnecessarily, stealing an in-progress selection, or rewriting canonical text. Test horizontal and TBRL layouts in Chrome and Firefox.

## Project-local frontend skill

The user has added **Anti-Slop Frontend Mega-Skill**, named `anti-slop-frontend`, at [`../skills/frontend.md`](../skills/frontend.md). Read this local file before implementing or reviewing frontend work. It is the project's selected skill source, not the previously suggested Frontend Slop Guard repository. Its presence in the repository alone does not establish automatic discovery by an agent harness; explicitly read it when needed.

Apply its functional correctness, security, accessibility, dependency verification, respect-for-existing-design, and rendered-verification guidance. Use its anti-template checks to catch meaningless badges, generic card grids, unnecessary effects, empty marketing copy, and nonfunctional controls. Parent tags, changing learning statuses, real reading progress, and dictionary-source controls are functional and must not be removed merely because they resemble a discouraged pattern.

### Project-specific precedence and exceptions

The local skill contains broad greenfield/landing-page defaults that conflict with this project's explicit brief. Yomi already has an established design direction in this document and the reference image, even before frontend code exists. Treat that direction as a constraint to preserve, not permission for an aesthetic overhaul.

- **Reference over trends:** use `images/visual-reference.png` as the visual target. Trend research may inform small improvements, not replace the reference or introduce a new visual identity.
- **Quiet surfaces over mandatory backgrounds:** the white reading workspace, neutral surfaces, subtle dividers, and restrained state colors are intentional. Do not introduce mesh backgrounds, particles, grain, shaders, glows, or extra hues merely to satisfy generic skill rules.
- **Purposeful interaction over mandatory motion:** no required scroll reveals, staggered entrances, animated counters, magnetic buttons, or animated text. Use motion only when it clarifies interaction, respect reduced-motion preferences, and never disrupt selection or reading-position stability.
- **Mantine/Vite over framework-specific recipes:** retain the selected stack and shared theme. Do not introduce Next.js font APIs, Tailwind, shadcn, motion libraries, WebGPU, or another UI kit solely because the skill mentions them.
- **Agreed desktop MVP over mandatory mobile delivery:** verify Chrome and Firefox at relevant desktop sizes, zoom levels, and both writing modes. Mobile layouts and Safari remain deferred. Intentional horizontal scrolling inside the TBRL reader is required, not an overflow bug; accidental page-level overflow still needs fixing.
- **Explicit dependencies over automatic routing:** specialist skill names in the local file are references, not proof that those skills are installed or available. Do not claim to invoke missing skills, automatically install dependencies/hooks, delegate work, or generate imagery solely to satisfy that routing list.
- **Evidence over unsupported claims:** verify real browser rendering and behavior when tools are available. Otherwise report exactly which checks could not be performed; do not claim a browser pass or a specialist verification that did not happen. Documentation-only edits do not constitute an implemented or browser-verified UI.

These exceptions preserve the user's brief and the skill's own priority of functional, secure, project-respecting work over aesthetic defaults. They do not waive security, accessibility, correct interactions, or honest verification. Editing or installing the skill itself is outside this document's scope.

Previously considered resources, not additional required skill installations:

- [Frontend Slop Guard repository](https://github.com/airtaxi/frontend-slop-guard) and [SKILL.md](https://github.com/airtaxi/frontend-slop-guard/blob/main/SKILL.md).
- [Impeccable](https://github.com/pbakaus/impeccable), an optional broader design-review toolkit.

## Review criteria

- Compare the reader composition to the user's specific screenshot, not just to a library demo.
- Read the project-local frontend skill with the precedence rules above; do not turn its generic aesthetic defaults into a redesign.
- Verify text prominence, header density, right-panel placement, and restrained decoration using real Japanese content.
- Exercise all editor fields, parent navigation, explicit save/cancel, and dirty-edit protection.
- Confirm quick-preview expansion does not duplicate lookup events or force vocabulary creation.
- Verify arbitrary selection and scrolling survive panel opening/closing in horizontal and TBRL modes.
- Keep absent/deferred features absent; accessibility and actual product state take precedence over superficial resemblance.
