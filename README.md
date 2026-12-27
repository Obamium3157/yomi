# Yomi

Yomi is a personal, reading-first language-learning application inspired by LingQ and Lute.

The main workflow is to import a text, read it with dictionary assistance, select any text span, and build a personal vocabulary with notes and related word forms.

## Project status

The repository contains specifications, a visual reference, a frontend skill, and a Go module; the application and build infrastructure are not implemented yet.

The Japanese-first MVP plans TXT/EPUB import, horizontal and TBRL reading, arbitrary text selection, dictionary-assisted personal vocabulary, reading/lookup statistics, and backup/restore. See [requirements](docs/requirements.md) for the full scope and exclusions.

## Technology direction

| Area                | Direction                                                            |
|---------------------|----------------------------------------------------------------------|
| Backend             | Go modular monolith, `net/http`, REST/OpenAPI                        |
| Frontend            | TypeScript + React, Vite, and Mantine themed to the agreed reference |
| Deployment          | Docker Compose                                                       |
| Japanese analysis   | Kagome                                                               |
| Database            | PostgreSQL, `pgx`, `sqlc`, SQL migrations                            |
| Japanese dictionary | Local English JMdict-derived dictionary; Yomitan v3 ZIP import       |

See [technical decisions](docs/technical-decisions.md) for versions, rationale, and deployment choices.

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
