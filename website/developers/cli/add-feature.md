# `layrgo add feature`

Adds a complete feature to the project in the current folder: model, store,
service, a service test, handler and routes, written for the project's
framework, database and ORM, wired into `cmd/main.go`, and checked.

```bash
layrgo add feature order --fields "customer:string,note:text?,total:int,paid:bool"
```

Run it from the project root, where `go.mod` is. In a project with
spec-driven development, run it only once the feature's plan is approved; the
project's instructions tell agents the same.

## Flags

| Flag | What it does |
|---|---|
| `--fields` | Comma-separated `name:type` list. Required when not asking interactively. |
| `--plural` | Overrides the derived plural, e.g. `--plural people` for `person` |
| `--dry-run` | Prints the files and the `cmd/main.go` diff; writes nothing |
| `--force` | Replaces an existing `internal/<name>` package. Other features are never touched. |
| `--json` | Prints the result as JSON |
| `--yes` | Never asks; fails on anything missing instead |

Without `--fields`, at a terminal and without `--yes`, it asks for the name
and fields. It never asks when its input isn't a terminal, so an agent or CI
job can't hang on it.

## Names

From `order`, it derives:

| | |
|---|---|
| Package and folder | `internal/order/` |
| Go type | `Order` |
| Routes | `/api/v1/orders` and `/api/v1/orders/{id}` |
| Table | `orders` |
| Variables in `main.go` | `orderStore`, `orderService`, `orderHandler` |

The plural adds `s`, or `es` after `s`, `x`, `ch` or `sh`, and turns a final
consonant plus `y` into `ies`. A name must be lowercase letters and digits,
start with a letter, and not be a Go keyword, a predeclared identifier, or one
of `main`, `config`, `utils`, `middleware`, `internal`, `cmd`, `pkg`.

## Field types

| Type | Go | Postgres | MySQL | SQLite |
|---|---|---|---|---|
| `string` | `string` | `TEXT` | `VARCHAR(255)` | `TEXT` |
| `text` | `string` | `TEXT` | `TEXT` | `TEXT` |
| `int` | `int64` | `BIGINT` | `BIGINT` | `INTEGER` |
| `float` | `float64` | `DOUBLE PRECISION` | `DOUBLE` | `REAL` |
| `bool` | `bool` | `BOOLEAN` | `BOOLEAN` | `INTEGER` |
| `time` | `time.Time` | `TIMESTAMPTZ` | `DATETIME` | `TIMESTAMP` |

Field names are `snake_case` in JSON and SQL and `PascalCase` in Go. Fields
are `NOT NULL`; a trailing `?` makes one optional, as a pointer in Go and a
nullable column. Every feature gets an `id` (int64, auto-increment primary
key) automatically, so you can't declare one.

The generated service checks that required `string` and `text` fields aren't
blank. Anything else is yours to add, at the `TODO` in `service.go`.

## What it generates

| File | Contents |
|---|---|
| `model.go` | The type, `ErrNotFound`, `ErrInvalid` |
| `store.go` | `Migrate` (creates the table), `Create`, `List`, `Get` |
| `service.go` | The `store` interface it needs, validation, a `TODO` for business rules |
| `service_test.go` | A fake store; tests for a valid create and each required field |
| `handler.go` | `Create` (201), `List` (200, `[]` when empty), `Get` (200, 400 or 404) |
| `routes.go` | `SetupRoutes`, using that framework's prefix rules |

## Wiring `cmd/main.go`

New lines go above two marker comments that `init` writes:

```go
	// layrgo:wire  (add feature inserts store, Migrate, service and handler above this line)
	// layrgo:routes  (add feature inserts SetupRoutes calls above this line)
```

It adds the import, runs `gofmt` on the file and changes nothing else, so keep
the markers. In projects made before v1.5.0, which have no markers, it inserts
after the last feature it finds. If it can't find a place, it prints the exact
lines to paste and exits 3.

## Checks and exit codes

After writing, it runs `gofmt -l`, `go build ./...`, `go vet ./...` and the new
feature's tests.

| Code | Meaning |
|---|---|
| 0 | Created, wired, and every check passed |
| 1 | Invalid input, or not a Layrgo project; nothing written |
| 2 | `internal/<name>` already exists (without `--force`); nothing written |
| 3 | Files created, but `cmd/main.go` couldn't be wired; the lines to paste are printed |
| 4 | Files created and wired, but a check failed |

## How it knows the stack

It reads `layrgo.yaml` first, then `.layrgo.json`. For projects made before
v1.5.0 that have neither, it works the stack out from `go.mod` and writes
`.layrgo.json` for next time.
