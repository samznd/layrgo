# Adding a backend module

Walkthrough for a new module `orders`, in the shape of `internal/modules/notes`.
Do these in task order; the project builds after each step.

## 1. Contract (approved at gate 2)

Add the paths and schemas to `api/openapi.yaml`. Every operation gets an
`operationId`, a `tags: [orders]`, and `security` (`[]` for anonymous). Then:

```bash
make generate
```

`go build ./...` now fails in `internal/app`: `server` no longer implements
`api.StrictServerInterface`. That's the to-do list.

## 2. `internal/modules/orders/contract/contract.go`

What other modules may use: types, sentinel errors, and a small interface.

```go
package contract

var (
	ErrNotFound = errors.New("order not found")
	ErrInvalid  = errors.New("invalid order")
)

type Order struct {
	ID        int64
	NoteID    int64 // a reference to another module's data is just an id
	Total     int64
	CreatedAt time.Time
}

type Reader interface {
	Get(ctx context.Context, id int64) (Order, error)
}
```

## 3. Migrations

`internal/modules/orders/migrations/001_create_orders.sql`:

```sql
CREATE TABLE orders (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    note_id    INTEGER NOT NULL,   -- no REFERENCES notes(id): that table belongs to notes
    total      INTEGER NOT NULL,
    created_at TEXT    NOT NULL
);
```

Embed them and expose them as `notes` does (`module.go`, `migrations.go`), then
register them in `app.Migrate`:

```go
if err := db.Migrate(ctx, conn, orders.Name, orders.MigrationFiles()); err != nil {
	return fmt.Errorf("migrate %s: %w", orders.Name, err)
}
```

## 4. Repository, service, handler

Copy the three files from `notes` and rename. Keep the layering:

- `repository.go` is the only file with SQL, and only for this module's tables.
  It turns `sql.ErrNoRows` into `contract.ErrNotFound`.
- `service.go` declares the `repository` interface it needs, holds the rules,
  and wraps validation failures with `contract.ErrInvalid`.
- `handler.go` declares the `service` interface it needs and implements the
  generated operations (`ListOrders(ctx, api.ListOrdersRequestObject)`),
  mapping `ErrInvalid` → 400 and `ErrNotFound` → 404 response types. Other
  errors are returned as-is; the response error handler logs them and answers
  500 without details.

Need data from another module? Take its contract interface in the
constructor:

```go
// in orders/module.go
func New(db *sql.DB, notes notescontract.Reader) *Module { ... }
```

```go
// in app.Handler
notesModule := notes.New(conn)
ordersModule := orders.New(conn, notesModule.Reader())
```

## 5. Compose

Embed the handler in `internal/app/app.go`:

```go
type server struct {
	platformHandler
	*notes.Handler
	*orders.Handler
}
```

`go build ./...` passes again when every operation is implemented.

## 6. Tests

- `service_test.go`: the rules, with a fake repository (see `notes`).
- `repository_test.go`: the SQL, against `db.Open(ctx, ":memory:")` and the
  module's migrations.
- `internal/app/app_test.go`: one HTTP flow per new endpoint, including the
  error statuses the contract lists.

Then `make lint && make test`. `internal/archtest` fails if the module imports
another module's non-contract package or names its tables.
