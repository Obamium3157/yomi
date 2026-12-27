# Development roadmap

This is an ordered delivery plan, not an estimate or a record of completed work. Scope and the initial Lute-like status policy are agreed; remaining implementation details are in [open questions](open-questions.md).

## 0. Review the specification

- Review requirements and resolve the blocking items in [open questions](open-questions.md).
- Turn the agreed TXT/EPUB, TBRL, ambiguity, and bidirectional status rules into acceptance fixtures.
- Add fixtures for accepted parent-wins-on-link and preserve-on-unlink rules, second-parent disabling, replacement, and deeper-chain effects.
- Turn the agreed reading/lookup metrics and weekly report rules into acceptance fixtures; settle remaining counting and identity details.
- Use the user's supplied LingQ screenshot for visual acceptance and Lute v3 for full-editor functionality; follow [frontend design](frontend-design.md), not a generic dashboard template.

Exit: a coherent, reviewable MVP scope without contradictory learning-state rules.

## 1. Validate Japanese analysis and text coordinates

- Integrate Kagome in a small analysis prototype.
- Test dictionary forms and multi-token parent suggestions on representative Japanese passages.
- Validate code-point source coordinates and UTF-8/UTF-16 conversion.
- Prototype sub-token and multi-token selection, including scrolling in horizontal and TBRL modes.
- Check that quick lookup and a right-hand editor preserve text selection and shared lookup identity; validate dirty-edit protection before building the full form.
- Prototype configurable visibility/progression tracking in desktop Chrome and Firefox, including presets, indicators, jumps, dictionary consultation, and manual confirmation. Tune fragment size and numeric defaults using real reading rather than claiming precise detection.
- Test ambiguous forms such as `かえる` without inheriting Known from a candidate.
- Validate the JMdict-derived Yomitan dictionary import path and supported schema subset; record source metadata without a separate license-audit milestone.
- Prototype EPUB text extraction and ruby cleanup; verify TXT cleanup previews.

Exit: representative forms connect to `食べる`, uncertain cases permit manual correction, cleaned imports retain base text, and selections round-trip in both writing modes without source-text corruption.

## 2. Establish the application skeleton

- Set up the Go HTTP application and React/TypeScript/Vite frontend with Mantine and a shared reference-aligned theme.
- Build the compact shell and right-hand panel from reusable controls; keep custom text rendering independent of the UI kit.
- Add PostgreSQL, `pgx`, `sqlc`, SQL migrations, and the REST/OpenAPI boundary.
- Add Linux Docker Compose configuration, a small Debian-based application runtime, and CI checks.
- Define initial API contracts and persistent storage locations.
- Establish language profiles and adapter boundaries.
- Add one persistent account, password login, sessions, and protected application endpoints.
- Provide one-time first-run account setup and an administrator password-recovery command.

Exit: one documented startup workflow loads the UI and reaches the backend and database.

## 3. Deliver a vertical reading slice

- Import pasted text, TXT, and text-based EPUB in spine order, with safe extraction and furigana cleanup.
- Store original text and analysis results separately.
- Open a text in horizontal or TBRL mode, click a token, and select arbitrary spans.
- Add recommended dictionary links and installation of one or more Yomitan v3 ZIPs.
- Display supported structured dictionary results and support manual term creation even with no dictionary match.
- Support lookup without saving a personal term; keep preview expansion into the full panel within one logical definition view.
- Capture qualified definition displays idempotently with lexical identity and source context; exclude renders, prefetches, failed lookups, and same-opening source changes.

Exit: a user can import a Japanese passage and look up a fragment or whole multi-token expression.

## 4. Deliver personal vocabulary and parents

- Save terms, occurrence-specific lexical choices, and safe multilingual Markdown notes on terms or arbitrary within-section ranges.
- Suggest parents and allow manual addition of one or more parents.
- Create parents inline and navigate between related term cards.
- Complete the Lute-inspired editor sections: selected text/interpretation, reading, parents/linking, status, definitions, term note, context/context note, and explicit Save/Cancel. Guard dirty changes during navigation and closure.
- Implement New/Learning/Known/Ignored and optional single-parent bidirectional synchronization as in Lute.
- Verify linked sibling updates, multi-parent disabling, and independent unlinked forms.
- Preview relationship-change consequences and test parent adoption, retained unlink status, and parent replacement.
- Preserve manual choices and scoped suggestion dismissals during reanalysis.
- Record explicit versus synchronized status changes for statistics without treating family propagation as independent learning actions.

Exit: the core learning loop works end to end. This is the first useful personal release, not necessarily the complete MVP.

## 5. Complete reader usability

- Add saved reading position and section navigation.
- Add the approved display settings and vocabulary filters.
- Compare the reader to the supplied screenshot, review restrained styling and meaningful controls, and remove unnecessary badges/cards/decorative UI. Do not reproduce deferred features from the reference.
- Verify Chrome/Firefox desktop and keyboard workflows, accessible status indicators, and edge auto-scroll for selections in both writing modes. Mobile Safari remains deferred.
- Implement overlap precedence without losing inner terms or notes.
- Benchmark prepared sections and local lookup on a reference machine.
- Test failures and Unicode edge cases in both writing modes; furigana display remains deferred.
- Add the per-language reading/vocabulary dashboard, estimated/manually confirmed volume, explicit rereads, active time, and material completion using the agreed [statistics scope](statistics.md).
- Add tracking enable/disable, Conservative/Balanced/Fast presets, per-language pace, Advanced visibility/idle settings, optional indicators, reset, manual confirmation, and correction UI.
- Prevent duplicate read credits on reloads/backtracking/layout changes or completion, use one active visible tab, and keep historical credits unchanged when settings change. Distinguish estimated/manual provenance and explicit rereads.
- Add Most looked-up terms by display count, context access, Known inclusion, and default Ignored exclusion; preserve unresolved lookup activity separately.
- Offer completed-week summaries at the next visit using the user timezone, without a scheduler; keep on-demand reports accessible.
- Use Monday-through-Sunday weeks, browser-initialized saved timezone, 20-row pagination, latest-lookup tie-breaking, and no automatic history expiry.

Exit: routine reading does not require database edits or developer intervention.

## 6. Prepare for regular use

- Validate input limits and safe rendering.
- Configure private-network access, password/session security, and local hostname guidance for `yomi.home.arpa`.
- Provide manual backup download to the user device and validated restoration; make reinstallable dictionaries optional in archives.
- Test snapshot consistency, restoration, and container replacement.
- Verify backup/restore of reading/lookup history, credit and status provenance, heuristic settings, timezone, and weekly-report presentation state, including removed dictionary sources.
- Document setup, updates, dictionary attribution, and recovery procedures.
- Review all MVP acceptance scenarios.

Exit: personal vocabulary is persistent, recoverable, and protected under the documented deployment assumptions.

## Later work

- Selective furigana display: any status-category combination and individual term overrides.
- Responsive mobile layouts and later RTL-script support.
- Imported-text editing with revisions and annotation relocation.
- Additional specialized language analyzers; user-created language profiles are low priority.
- External dictionary URL configuration, API adapters, expanded Yomitan compatibility, other file formats, and updates.
- Web-page/PDF/video imports where useful; manga CBZ/CBR/image-based EPUB requires an image/OCR workflow, not merely image removal.
- Vocabulary export and optional spaced repetition.
- AnkiConnect export from lookup rankings: user confirmation, configurable deck/note fields, context, duplicate prevention, and connectivity to the device running Anki rather than assuming container localhost.
- Optional audio with eventual text/time synchronization.
- An explicitly invoked AI grammar-explanation assistant using existing context, analysis, lookup, and note operations; no placeholder implementation in MVP.

These features are extension directions, not delivery commitments. A runtime plugin system, extra services, or a generic media framework is not required to keep these options open.
