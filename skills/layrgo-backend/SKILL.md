---
name: layrgo-backend
description: Stack knowledge for the Go backend of a Layrgo modular-monolith project (backend/), with or without a frontend. Module boundaries, error handling, portable SQL and migrations for the project's database, contract-first code generation with oapi-codegen, and the commands that prove a change works. Load it before planning, implementing or verifying any backend change.
---

# Layrgo backend (Go, modular monolith)

The backend is one Go binary and one database, split into business modules.
The API contract (`api/openapi.yaml`) comes first; Go code follows it.
The HTTP server is the standard library's `net/http`. `layrgo.yaml` names the
database (`backend.database`: PostgreSQL or SQLite); read it before writing SQL.

## Layout

```
backend/
├── cmd/server/main.go        entry point: config, database, migrations, wiring, server
├── internal/
│   ├── api/                  GENERATED from api/openapi.yaml (oapi-codegen). Never edit.
│   ├── app/                  app.go composes the modules; router.go mounts them on net/http
│   ├── modules/<name>/       one folder per business module
│   │   ├── contract/         the ONLY package other modules may import
│   │   ├── handler.go        implements the module's generated API operations
│   │   ├── service.go        business rules
│   │   ├── service_test.go   rules tested with a fake repository
│   │   ├── repository.go     the only file with SQL for this module
│   │   └── migrations/       NNN_name.sql, embedded, applied at startup
│   ├── platform/             config, db (open, migrate, SQL helpers), dbtest, httpx (errors, auth hook)
│   └── archtest/             layout and boundary checks (see below)
└── go.mod
```

The module `internal/modules/notes` is the reference. Copy its shape; the
walkthrough is in [module.md](references/module.md), which also covers changing
a module that exists.

The layout follows the
[Standard Go Project Layout](https://github.com/golang-standards/project-layout),
with these rules. `internal/archtest` checks the first two, except in projects
made before it had that check:

- Every executable (`package main`) has its own folder in `cmd/`, with a small
  `main` that only wires up code from `internal/`.
- Application code goes in `internal/`. There's no `pkg/` and no `src/`.
- Don't add the layout's other folders until there's something to put in them.

## Boundaries (checked by `internal/archtest`)

1. A module imports another module **only through its `contract` package**
   (`internal/modules/<other>/contract`). Never its root package or other
   subpackages.
2. A module **never queries another module's tables**. Each table belongs to
   the module whose migrations create it. Need another module's data? Call
   its contract.
3. `platform/` imports no module. Modules may import `platform/` and
   `internal/api`.
4. Only `cmd/server` and `internal/app` know about every module.

`go test ./internal/archtest/` fails on a cross-module import, a foreign table
name or a broken layout rule. Don't weaken the test to make a change pass; fix the change.

## Contract first

1. Write the exact change to `api/openapi.yaml` in the plan. Once the plan is
   approved, change the file, in the first unit that needs it.
2. Run `make generate` at the repository root. It regenerates
   `backend/internal/api/api.gen.go` (a strict `net/http` server) and, in a full-stack project, the frontend client.
3. Implement the new methods of `api.StrictServerInterface` in the module's
   handler. The compiler lists what's missing.

Every operation in the contract declares `security`: `[]` for anonymous, or a
scheme. `internal/api`'s spec test fails otherwise. Endpoints that need a
signed-in user go through the auth hook in `platform/httpx`.

## Errors

- Wrap with context: `fmt.Errorf("get note %d: %w", id, err)`.
- Each module defines its sentinel errors (`ErrNotFound`, `ErrInvalid`) in
  `contract/` so callers can `errors.Is` them.
- Handlers map errors to the response types the contract defines for each
  status. Never return internal error text to clients; log it.

## Database

Modules use `database/sql` with hand-written SQL, through the helpers in
`platform/db`, so the same code runs on PostgreSQL and SQLite:

- Write `?` placeholders and wrap the query in `db.Rebind(...)`; PostgreSQL
  gets `$1, $2, ...`.
- Insert a row and get its id with `db.InsertReturningID` (PostgreSQL has no
  `LastInsertId`).
- Store times as text in `db.TimeLayout` (UTC, fixed width), so they sort
  correctly as strings on every database.
- Repository tests open a database with `dbtest.Open(t)`: in-memory SQLite,
  or for PostgreSQL the database at `TEST_DATABASE_URL`, which the
  tests wipe first. Without it, those tests are skipped: run `make db`, then
  `make test-db` to include them.

## Migrations

- Files `internal/modules/<name>/migrations/NNN_description.sql`, numbered per
  module, applied once, in order, at startup (`platform/db`).
- Never edit a migration that has been committed; add a new one.
- DDL is written for the project's database: `BIGSERIAL PRIMARY KEY` on
  PostgreSQL, `INTEGER PRIMARY KEY AUTOINCREMENT` on SQLite. The notes module's first
  migration shows the project's form.
- Name tables with the module as prefix when there's any risk of a clash
  (`notes`, `auth_sessions`).

## Commands (run from `backend/`, or `make` targets at the root)

```bash
go build ./...
go vet ./...
go test ./...
go test -race ./...
gofmt -l .            # must print nothing
```

At the root: `make generate`, `make check-generated` (fails when generated code
is stale), `make test`, `make lint`, and for PostgreSQL `make db`
(start the database) and `make test-db` (the tests, database tests included).

A backend change is done when `gofmt -l .` prints nothing, and `go vet ./...`,
`go test -race ./...` and `make check-generated` pass. A change to SQL on
PostgreSQL also needs `make test-db` to pass.
