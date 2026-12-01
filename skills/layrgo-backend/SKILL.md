---
name: layrgo-backend
description: Stack knowledge for the Go backend of a Layrgo full-stack project (backend/). Module boundaries of the modular monolith, error handling, migrations, contract-first code generation with oapi-codegen, and the commands that prove a change works. Load it before planning, implementing or verifying any backend change.
---

# Layrgo backend (Go, modular monolith)

The backend is one Go binary and one database, split into business modules.
The API contract (`api/openapi.yaml`) comes first; Go code follows it.

## Layout

```
backend/
├── cmd/server/main.go        entry point: config, database, migrations, wiring, server
├── internal/
│   ├── api/                  GENERATED from api/openapi.yaml (oapi-codegen). Never edit.
│   ├── app/                  composes the modules into the API server
│   ├── modules/<name>/       one folder per business module
│   │   ├── contract/         the ONLY package other modules may import
│   │   ├── handler.go        implements the module's generated API operations
│   │   ├── service.go        business rules
│   │   ├── service_test.go   rules tested with a fake repository
│   │   ├── repository.go     the only file with SQL for this module
│   │   └── migrations/       NNN_name.sql, embedded, applied at startup
│   ├── platform/             config, db, http middleware (incl. auth hook), logging
│   └── archtest/             boundary checks (see below)
└── go.mod
```

The module `internal/modules/notes` is the reference. Copy its shape; the
walkthrough is in [module.md](references/module.md).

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

`go test ./internal/archtest/` fails on a cross-module import or a foreign
table name. Don't weaken the test to make a change pass; fix the change.

## Contract first

1. Change `api/openapi.yaml` (during planning, approved at gate 2).
2. Run `make generate` at the repository root. It regenerates
   `backend/internal/api/api.gen.go` (strict server, net/http) and the
   frontend client.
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

## Migrations

- Files `internal/modules/<name>/migrations/NNN_description.sql`, numbered per
  module, applied once, in order, at startup (`platform/db`).
- Never edit a migration that has been committed; add a new one.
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
is stale), `make test`, `make lint`.

A backend change is done when `gofmt -l .` prints nothing, and `go vet ./...`,
`go test -race ./...` and `make check-generated` pass.
