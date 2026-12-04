# Project layout

This page is the layered API, Layrgo's default. Full-stack and
modular-monolith projects have [their own layout](./full-stack).

A project from `layrgo init shop --framework gin --database Postgres --no-orm`
looks like this. The code is packaged **by feature**: everything about one
feature lives in one folder.

```text
shop/
├── cmd/main.go               entry point: config, database, Migrate, wiring, routes, server on :3000
├── config/database.go        opens the database pool (config.DB) and nothing else
├── internal/
│   ├── message/              the sample feature; copy its shape
│   │   ├── handler.go        HTTP only: parse input, call the service, write the response
│   │   ├── service.go        business rules and validation
│   │   ├── service_test.go   tests the service with a fake store
│   │   ├── store.go          the only file with SQL or ORM calls; Migrate creates its table
│   │   └── routes.go         SetupRoutes: the feature's URLs
│   └── middleware/           shared HTTP middleware (empty to start)
├── pkg/utils/env_utils.go    loads .env in development
├── scripts/                  empty, for your own scripts
├── .env                      local settings; git-ignored
├── .env.example              every variable the app reads; commit this one
├── Dockerfile
├── docker-compose.yml        the app plus your database
├── go.mod, go.sum            pinned dependency versions
├── AGENTS.md                 instructions for AI coding agents, written for this exact stack
├── CLAUDE.md                 imports AGENTS.md for Claude Code
├── GEMINI.md                 imports AGENTS.md for Gemini CLI
└── .github/copilot-instructions.md   points GitHub Copilot to AGENTS.md
```

The app listens on port 3000 and serves its API under `/api/v1`. The sample
endpoint is `GET /api/v1/message`. Delete `internal/message` and its lines in
`cmd/main.go` once you have features of your own.

## With spec-driven development (the default)

These are added, and `layrgo.yaml` takes the place of `.layrgo.json`:

```text
shop/
├── layrgo.yaml               how the project was set up; see the layrgo.yaml page
├── specs/
│   ├── constitution.md       the project's rules; plans and reviews are checked against it
│   ├── architecture/
│   │   └── overview.md       the architecture, for this stack
│   └── features/             one folder per feature (spec, plan, tasks, verification)
├── .agents/skills/           sdd, sdd-specify, sdd-plan, sdd-implement, sdd-verify, layrgo-api
└── .claude/skills            a link to ../.agents/skills (only with claude in --agents)
```

`AGENTS.md` also gains a short "How work happens here" section that points to
`layrgo.yaml`, the constitution and the `sdd` skill, and states the gate rule.
Commit all of it. The files under `specs/features/` are the record of what
was agreed for each feature.

## With `--sdd=false`

Exactly the first tree, plus `.layrgo.json`, which records the stack for
`layrgo add feature`:

```json
{
  "version": 1,
  "framework": "gin",
  "database": "postgres",
  "orm": "none"
}
```

## Settings

The app reads its settings from environment variables, loaded from `.env` in
development. Under Docker, compose sets them instead.

| Database | Variables in `.env.example` |
|---|---|
| Postgres | `DB_USER`, `DB_PASSWORD`, `DB_HOST`, `DB_PORT` (5432), `DB_NAME` |
| MySQL | `DB_USER`, `DB_PASSWORD`, `DB_HOST`, `DB_PORT` (3306), `DB_NAME` |
| SQLite | `DB_NAME`, the database file |

When you add a variable, add it to `.env.example` too, and never commit
`.env`.

## Rules the layout depends on

These are written into `AGENTS.md` and, in SDD projects, the constitution, so
agents follow them too:

- Dependencies point one way: handler → service → store.
- Each layer depends on a small interface it declares itself, so tests can pass
  fakes.
- Only `cmd/main.go` reads `config.DB` and wires features, above the
  `// layrgo:wire` and `// layrgo:routes` markers that `add feature` uses.
- A feature that owns a table creates it in its store's `Migrate`.
- Every feature has tests, at least for the service's rules.
