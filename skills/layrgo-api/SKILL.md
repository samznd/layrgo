---
name: layrgo-api
description: Stack knowledge for a Layrgo API-only Go project with the layered, package-by-feature layout (internal/<feature>/ with handler, service, store and routes). Layering rules, the commands that prove a change works, and how to add a feature with layrgo add feature. Load it before planning, implementing or verifying any change in such a project.
---

# Layrgo API project (Go, layered)

`layrgo.yaml` says `frontend: none` and `architecture: layered`. The project is
one Go module and one HTTP server, packaged **by feature**.

`AGENTS.md` at the root is the full reference for this exact stack: the
framework's routing, the database's SQL placeholders and the ORM's
migrations, with a complete worked example. Read its **Layout**, **Rules**
and **Adding a feature** sections before planning or writing code. This skill
only adds what the spec-driven workflow needs on top.

## Layout

```
cmd/main.go           entry point: config, database, wiring, routes, server
config/database.go    opens the database pool (config.DB)
internal/<feature>/   one package per feature: model, handler, service,
                      service_test, store (with Migrate), routes
internal/middleware/  shared HTTP middleware
pkg/utils/            small helpers with no project dependencies
```

`internal/message` is the sample feature. Copy its shape.

## Rules that plans and reviews check

1. Dependencies point one way: **handler → service → store**. A handler never
   touches `config.DB` or SQL; a store never sees HTTP types.
2. Each layer depends on a small interface it declares itself; constructors
   take that interface, so tests can pass fakes.
3. Only `cmd/main.go` reads `config.DB`. New features are wired there, above
   the `// layrgo:wire` and `// layrgo:routes` markers.
4. Each feature that owns a table creates it in its store's `Migrate`, called
   from `cmd/main.go`.
5. The request's `context.Context` goes all the way down to the database call.
6. Errors are wrapped with context; handlers map them to status codes with
   `errors.Is` and never send internal error text to clients.
7. Every feature has tests: at least the service's rules with a fake store.
8. No new or upgraded dependency unless the approved plan names it.

## Planning a feature

- New endpoints go in the feature's `routes.go`, under `/api/v1`. The plan
  lists each one with its method, path, request, responses and **who may call
  it**. There is no contract file in an API-only project, so this table in
  `plan.md` is the contract that gate 2 approves.
- Prefer `layrgo add feature` for a new resource (below) and plan the
  business rules as edits to what it generates.

## Adding a feature

```bash
layrgo add feature order --fields "customer:string,note:text?,total:int,paid:bool" --yes
```

It writes `internal/order/` for this stack, wires it into `cmd/main.go`, and
runs gofmt, build, vet and the feature's tests. Field types: `string`,
`text`, `int`, `float`, `bool`, `time`; a trailing `?` makes a field
optional. Then fill in the `TODO`s with the approved rules. Exit codes: 0
done, 1 invalid input, 2 the feature exists, 3 `cmd/main.go` needs the printed
lines pasted, 4 a check failed.

If `layrgo` is not installed, follow the walkthrough in `AGENTS.md` by hand;
it produces the same structure.

## Commands

```bash
gofmt -l .        # must print nothing
go vet ./...
go build ./...
go test ./...
go run ./cmd      # needs the database from .env; docker compose up --build runs both
```

A change is done when `gofmt -l .` prints nothing and `go vet ./...`,
`go build ./...` and `go test ./...` pass.
