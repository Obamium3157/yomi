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

The initial import formats, learning-status rules, and dictionary dataset are proposals detailed in the documentation.

## Technology direction

| Area                | Direction                   |
|---------------------|-----------------------------|
| Backend             | Go modular monolith         |
| Frontend            | TypeScript + React and Vite |
| Deployment          | Docker Compose              |
| Japanese analysis   | Kagome                      |
| Database            | PostgreSQL                  |
| Japanese dictionary | Local JMdict dataset        |

Audio is out of scope for the MVP. Future audio support should be possible without making text reading dependent on media.

## Documentation

- [Requirements and MVP scope](docs/requirements.md)
- [Architecture](docs/architecture.md)
- [Domain model](docs/domain-model.md)
- [Reader behavior](docs/reader.md)
- [Technical decisions and proposals](docs/technical-decisions.md)
- [Development roadmap](docs/roadmap.md)
- [Open questions](docs/open-questions.md)

## Running the project

Startup instructions will be added when an executable application and Docker configuration exist. No build or deployment commands are available yet.
