# Yomi

Yomi is a personal, reading-first language-learning application inspired by LingQ and Lute.

The main workflow is to import a text, read it with dictionary assistance, select any text span, and build a personal vocabulary with notes and related word forms.

## MVP goals

- A single-user application with an English interface and English dictionary definitions.
- Japanese text analysis using Kagome.
- A reader supporting both token clicks and arbitrary text selection, including parts of tokens and spans covering multiple tokens.
- Saved terms with learning statuses, context, and Unicode notes in any language.
- Automatic parent-term suggestions, with manual selection of one or more parents.
- Related forms such as `食べたい` and `食べなかった` connected through `食べる`.
- A language-aware data model without hard-coded assumptions about Japanese or Latin writing.
- TXT and text-based EPUB import, including a built-in furigana-removal tool.
- Horizontal and top-to-bottom, right-to-left-column reading modes (TBRL).
- New, Learning, Known, and Ignored statuses, initially synchronized like Lute for linked single-parent terms.
- Context-specific term disambiguation: an unresolved `かえる` must not become Known just because `変える` is Known.
- User-installed Yomitan-format dictionaries, safe Markdown notes, and manual backup/restore.
- Desktop Chrome and Firefox use on a private network, protected by a single-user login.
- Per-language reading and vocabulary statistics, translation-view history, and a weekly Most looked-up terms report ranked by display count.
- Configurable estimated reading tracking based on visibility time and sequential progress, with presets, advanced settings, optional indicators, and manual confirmation.
- A reader visually close to the user-provided LingQ screenshot, with a Lute v3-inspired term editor in the right panel.

These are planned features, not implemented functionality. See the documentation for scope, behavior, and remaining questions.

## Technology direction

| Area                | Direction                                                      |
|---------------------|----------------------------------------------------------------|
| Backend             | Go modular monolith, `net/http`, REST/OpenAPI                  |
| Frontend            | TypeScript + React, Vite, and Mantine themed to the agreed reference |
| Deployment          | Docker Compose                                                 |
| Japanese analysis   | Kagome                                                         |
| Database            | PostgreSQL, `pgx`, `sqlc`, SQL migrations                      |
| Japanese dictionary | Local English JMdict-derived dictionary; Yomitan v3 ZIP import |

The Go module targets Go 1.27; Go 1.27.1 was verified in the development environment. The deployment target is Linux with a lightweight Debian-based application runtime image.

Audio and synchronization, displayed furigana, mobile layouts, RTL scripts, manga/OCR, user-created languages, and AI grammar explanations are deferred. TBRL is included in MVP and is distinct from RTL script support. Future audio and AI capabilities should fit existing module boundaries without placeholder implementations.

AnkiConnect integration is also deferred. Frequently looked-up terms will be prioritized for user-confirmed export, with duplicate prevention rather than automatic card creation.

## Documentation

- [Requirements and MVP scope](docs/requirements.md)
- [Architecture](docs/architecture.md)
- [Domain model](docs/domain-model.md)
- [Reader behavior](docs/reader.md)
- [Frontend design and UI references](docs/frontend-design.md)
- [Statistics and weekly lookup reports](docs/statistics.md)
- [Technical decisions](docs/technical-decisions.md)
- [Development roadmap](docs/roadmap.md)
- [Open questions](docs/open-questions.md)

## Running the project

Startup instructions will be added when an executable application and Docker configuration exist. No build or deployment commands are available yet.
