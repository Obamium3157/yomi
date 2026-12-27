# Development roadmap

This is an ordered delivery plan, not an estimate or a record of completed work. Scope and the initial Lute-like status policy are agreed; remaining implementation details are in [open questions](open-questions.md).

## 0. Review the specification

- Review requirements and resolve the blocking items in [open questions](open-questions.md).
- Derive fixtures from [reader acceptance scenarios](reader.md#acceptance-scenarios), [status transitions](domain-model.md#learning-state), and [statistics acceptance scenarios](statistics.md#persistence-recovery-and-acceptance); settle blocking identity/counting details.
- Establish visual acceptance against [frontend design](frontend-design.md).

Exit: a coherent, reviewable MVP scope without contradictory learning-state rules.

## 1. Validate Japanese analysis and text coordinates

- Prototype Kagome dictionary forms, multi-token parent suggestions, and ambiguity on representative Japanese passages, including the [reader fixtures](reader.md#parent-suggestions).
- Validate [source coordinates](domain-model.md#source-ranges), arbitrary selection/edge scrolling in both writing modes, and preview/editor selection stability, lookup identity, and dirty-edit protection before building the full form.
- Prototype [configurable tracking](statistics.md#automatic-reading-tracking) in Chrome/Firefox; tune fragments/defaults with real reading and test jumps, dictionary consultation, and manual confirmation.
- Validate the JMdict-derived Yomitan import subset/provenance without a separate license-audit milestone; prototype EPUB extraction/ruby cleanup and TXT previews.

Exit: representative forms connect to `食べる`, uncertain cases permit manual correction, cleaned imports retain base text, and selections round-trip in both writing modes without source-text corruption.

## 2. Establish the application skeleton

- Establish the [selected stack](technical-decisions.md#selected-implementation-choices), initial API contracts, persistent storage, Docker runtime, and CI checks.
- Build the themed compact shell/right panel with custom text rendering independent of the UI kit; establish language profiles and adapter boundaries.
- Implement the [single-account/session boundary](architecture.md#account-and-statistics), first-run provisioning, and administrator password recovery.

Exit: one documented startup workflow loads the UI and reaches the backend and database.

## 3. Deliver a vertical reading slice

- Deliver [safe import and continuous reading](architecture.md#content-import-and-reader-layout), retaining source and analysis separately, with token clicks and arbitrary selections in both layouts.
- Deliver [dictionary installation/lookup](architecture.md#dictionary-integration) and manual term creation without a dictionary match.
- Implement lookup without vocabulary saves and idempotent [qualified displays](statistics.md#what-counts-as-a-translation-view), including preview expansion, lexical identity, and context.

Exit: a user can import a Japanese passage and look up a fragment or whole multi-token expression.

## 4. Deliver personal vocabulary and parents

- Persist terms, occurrence choices, and safe term/context notes under the [domain model](domain-model.md).
- Complete the [full editor](frontend-design.md#full-term-editor), including parent suggestions, inline creation/navigation, explicit commit/discard, and dirty-edit protection.
- Implement and transactionally verify the complete [status/relationship policy](domain-model.md#learning-state), consequence previews, and explicit versus synchronized provenance.
- Verify manual choices and scoped suggestion dismissals survive reanalysis.
- Deliver confirmed term removal, Trash, and restoration; verify the [term lifecycle policy and acceptance coverage](domain-model.md#personal-term-trash-and-restoration) rather than implementing physical deletion.

Exit: the core learning loop works end to end. This is the first useful personal release, not necessarily the complete MVP.

## 5. Complete reader usability

- Add saved reading position and section navigation.
- Deliver document archive/unarchive and Archived filtering, and verify vocabulary/report context access under the [archiving policy and acceptance coverage](domain-model.md#archiving-and-deletion-policy).
- Implement the reader settings specified in [Reader behavior](reader.md) and [User-facing settings](statistics.md#user-facing-settings).
- Apply [visual review criteria](frontend-design.md#review-criteria); verify desktop Chrome/Firefox, keyboard/accessibility, edge selection scrolling, failure/Unicode cases, and overlap precedence in both writing modes.
- Benchmark prepared sections and local lookup against the [prototype targets](reader.md#keyboard-accessibility-and-performance).
- Deliver the full [statistics scope](statistics.md): dashboard, tracking settings/indicators, manual/correction/reread controls, deduplicated coverage/active time, rankings, and weekly/on-demand reports. Verify its defaults and acceptance scenarios rather than redefining them here.

Exit: routine reading does not require database edits or developer intervention.

## 6. Prepare for regular use

- Validate input limits and safe rendering.
- Configure private-network access, password/session security, and local hostname guidance for `yomi.home.arpa`.
- Implement [backup/restore](architecture.md#persistence-and-background-work) and test snapshot consistency, container replacement, and recovery of all personal history/settings/report state, including removed dictionary sources, under [statistics acceptance scenarios](statistics.md#persistence-recovery-and-acceptance).
- Document setup, updates, dictionary attribution, and recovery procedures.
- Review all MVP acceptance scenarios.

Exit: personal vocabulary is persistent, recoverable, and protected under the documented deployment assumptions.

## Later work

Deferred scope is listed in [Outside MVP](requirements.md#outside-mvp), with [architecture extension boundaries](architecture.md#future-audio) and [AnkiConnect requirements](statistics.md#future-ankiconnect-integration). Further directions include specialized analyzers, vocabulary export, and external dictionary adapters. Manga CBZ/CBR/image-based EPUB needs an image/OCR workflow, not merely image removal.

These features are extension directions, not delivery commitments. A runtime plugin system, extra services, or a generic media framework is not required to keep these options open.
