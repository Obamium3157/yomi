# Yomi

Yomi is a personal, reading-first language-learning application inspired by LingQ and Lute.

The main workflow is to import a text, read it with dictionary assistance, select any text span, and build a personal vocabulary with notes and related word forms.

## Project status

The Go backend runtime, PostgreSQL development environment, health API, migrations, and backend CI are implemented. The reading application, authentication, and frontend are not implemented yet.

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

Prerequisite: Docker Engine with Compose v2 (Linux containers; on Windows, start Docker Desktop).

1. Copy `.env.example` to `.env` (`cp .env.example .env`, or `Copy-Item .env.example .env` in PowerShell).
2. Set `POSTGRES_PASSWORD` in `.env` to a unique local password. Never commit this file.
3. From the repository root, run:

```sh
docker compose up --build --wait --wait-timeout 180 backend
```

This builds the backend, starts PostgreSQL, applies migrations, and waits for readiness. Check `http://localhost:8080/health/live` and `http://localhost:8080/health/ready`. There is no UI yet. PostgreSQL is not exposed on the host; HTTP binds only to loopback.

`docker compose down` stops the environment without deleting database data. See [backend development](docs/backend-development.md) for configuration, migrations, tests, production-image usage, and recovery limitations.
