# Development roadmap

This is an ordered delivery plan, not an estimate or a record of completed work. Foundational product choices are confirmed; proposed implementation details require review.

## 0. Review the specification

- Review requirements and resolve the blocking items in [open questions](open-questions.md).
- Choose initial import formats, status semantics, dictionary dataset, database, and toolchain.
- Keep confirmed decisions distinct from proposals.

Exit: a coherent, reviewable MVP scope without contradictory learning-state rules.

## 1. Validate Japanese analysis and text coordinates

- Integrate Kagome in a small analysis prototype.
- Test dictionary forms and multi-token parent suggestions on representative Japanese passages.
- Choose a canonical source-coordinate format and test Go/browser conversion.
- Prototype sub-token selection, multi-token selection, and display-only readings.
- Review dictionary licensing and the proposed JMdict import path.

Exit: representative forms connect to `食べる`, uncertain cases permit manual correction, and selections round-trip without source-text corruption.

## 2. Establish the application skeleton

- Set up the Go HTTP application and React frontend.
- Add the selected database and migrations.
- Add Docker development/deployment configuration and CI checks.
- Define initial API contracts and persistent storage locations.
- Establish language profiles and adapter boundaries.

Exit: one documented startup workflow loads the UI and reaches the backend and database.

## 3. Deliver a vertical reading slice

- Import text using the agreed initial formats.
- Store original text and analysis results separately.
- Open a text, click a token, and select arbitrary spans.
- Display structured dictionary results and support manual term creation.

Exit: a user can import a Japanese passage and look up a fragment or whole multi-token expression.

## 4. Deliver personal vocabulary and parents

- Save terms, occurrences, context notes, and term notes.
- Suggest parents and allow manual addition of one or more parents.
- Create parents inline and navigate between related term cards.
- Implement the agreed learning-state policy.
- Preserve manual choices during reanalysis.

Exit: the core learning loop works end to end. This is the first useful personal release, not necessarily the complete MVP.

## 5. Complete reader usability

- Add saved reading position and section navigation.
- Add the approved display settings and vocabulary filters.
- Add basic progress summaries with documented counting rules.
- Verify agreed desktop/mobile and keyboard workflows.
- Test overlaps, failure states, and Unicode edge cases.

Exit: routine reading does not require database edits or developer intervention.

## 6. Prepare for regular use

- Validate input limits and safe rendering.
- Configure access protection for the chosen deployment.
- Test backup, restoration, and container replacement.
- Document setup, updates, dictionary attribution, and recovery procedures.
- Review all MVP acceptance scenarios.

Exit: personal vocabulary is persistent, recoverable, and protected under the documented deployment assumptions.

## Later work, ordered by user value

- User-managed language profiles and additional analyzers.
- External dictionary URL configuration and structured dataset imports.
- CSV/TSV import first if useful; additional formats such as Yomitan through dedicated adapters.
- Additional content formats such as EPUB and web pages.
- Vocabulary export and optional spaced repetition.
- Optional audio attachments and, later, text/time alignment.

These features are extension directions, not delivery commitments. A runtime plugin system, extra services, or a generic media framework is not required to keep these options open.
