# Architecture overview

```
client ──▶ /api/v1 ──▶ backend (one Go binary, :3000)
                         │  generated strict server (oapi-codegen, Gin)
                         ▼
                       modules ──▶ PostgreSQL (one database)
```

- **One contract.** `api/openapi.yaml` describes every endpoint. The backend's
  server interface is generated from it, and CI fails when it is stale. See [ADR 0001](decisions/0001-contract-first.md).
- **Modular monolith.** Business code is split into modules under
  `backend/internal/modules/`. Each owns its tables and migrations, and other
  modules reach it only through its `contract` package. `internal/app` composes
  the modules' handlers into the generated server interface. A module with a
  clean contract can later move into its own service.
- **Auth** is not built in. `internal/platform/httpx/auth.go` is the hook every
  operation passes through; every operation is anonymous today. The first
  feature that needs a signed-in user decides the scheme in its plan.

## Backend packages

| Package | Role |
|---|---|
| `cmd/server` | entry point: config, database, migrations, server, graceful shutdown |
| `internal/api` | generated from the contract; plus the contract's own tests |
| `internal/app` | composes modules into the API; end-to-end HTTP tests |
| `internal/modules/<name>` | business modules |
| `internal/platform/*` | config, database helpers + migration runner, test database, HTTP plumbing, auth hook |
| `internal/archtest` | boundary checks |

Each module keeps its migrations in its own folder
(`internal/modules/<name>/migrations/`), so the rule "a module owns its
tables" is visible in the file tree.

