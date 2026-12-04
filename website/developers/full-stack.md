# Full-stack projects

Since v1.8.0, `layrgo init` makes two shapes besides the layered API. Both
have an OpenAPI contract and a modular-monolith Go backend; one adds a React +
Vite frontend.

| Shape | Flags |
|---|---|
| Full stack | `--frontend vite` |
| API, modular monolith | `--architecture modular-monolith` |

```bash
layrgo init shop --framework chi --database Postgres --frontend vite
```

Frameworks: Gin, Echo, Chi, Iris and `stdlib`. Databases: PostgreSQL, MySQL
and SQLite, through `database/sql`. Fiber and the ORMs aren't available for
this shape yet ([why](./cli/init#full-stack-and-modular-monolith-projects)).

## Layout

```text
shop/
├── api/openapi.yaml               the contract; both sides are generated from it
├── backend/                       Go module shop/backend
│   ├── cmd/server/main.go         config, database, migrations, server, graceful shutdown
│   └── internal/
│       ├── api/                   GENERATED server code (api.gen.go) and the contract's tests
│       ├── app/                   app.go composes the modules; router.go mounts them on the framework
│       ├── modules/notes/         the sample module: contract/, handler, service, repository, migrations/
│       ├── platform/              config, db (migrations, SQL helpers), dbtest, httpx (errors, auth hook)
│       └── archtest/              fails on cross-module imports and foreign table names
├── frontend/                      full stack only
│   ├── src/api/schema.gen.ts      GENERATED types for the client
│   ├── src/shared/api/            the one API client (openapi-fetch)
│   ├── src/features/notes/        the sample page: queries, form, components, tests
│   └── cypress/                   the end-to-end test
├── scripts/                       dev.sh, e2e.sh
├── Makefile
├── docker-compose.yml             PostgreSQL or MySQL: `db`, and `db-test` for the tests
├── .github/workflows/ci.yml       check-generated, lint, test
└── layrgo.yaml, specs/, .agents/skills/, AGENTS.md
```

The backend serves the API under `/api/v1` on port 3000. In development the
Vite server on port 5173 forwards `/api` to it.

The frontend uses React 19, TypeScript, TanStack Router and Query, React Hook
Form with Zod, Tailwind CSS 4, Vitest with Testing Library, and Cypress.
Versions are pinned, with a committed `pnpm-lock.yaml`.

## Makefile

Run everything from the project root.

| Target | What it does |
|---|---|
| `make install` | Go modules, and frontend packages with `pnpm install --frozen-lockfile` |
| `make db` | Starts the development and test databases with `docker compose` (PostgreSQL and MySQL) |
| `make dev` | The backend and the frontend dev server together; Ctrl-C stops both |
| `make generate` | Regenerates the Go server and the TypeScript types from `api/openapi.yaml` |
| `make check-generated` | Regenerates, and fails if that changed anything |
| `make lint` | gofmt and `go vet`; ESLint, Prettier and the type check for the frontend |
| `make test` | Backend tests with `-race`; Vitest for the frontend |
| `make test-db` | `make test`, with the database tests running against the `db-test` database |
| `make e2e` | Cypress against the real backend and Vite |
| `make check` | Everything CI runs, in order, plus `e2e` |

## The contract workflow

1. Change `api/openapi.yaml`. With spec-driven development, this is part of
   the plan a person approves.
2. Run `make generate`.
3. The compiler lists the operations the backend doesn't implement yet, and
   the type check lists frontend calls that no longer match. Fix those.
4. Commit the contract and the generated files together.

Generated files are committed and never edited by hand. The project's CI runs
`make check-generated`, so a contract change without `make generate` fails.
Every operation must declare `security` (`[]` for anonymous); a test in
`internal/api` fails otherwise.

Gin and Iris projects keep a copy of one oapi-codegen template in
`backend/internal/api/templates/`. It makes handlers receive the request's
context instead of the framework's pooled one, which is reused for the next
request.

## Databases

`DATABASE_URL` sets the database; the default matches `docker-compose.yml`
(SQLite: `app.db`). The modules write portable SQL with the helpers in
`platform/db`: `?` placeholders through `db.Rebind`, `db.InsertReturningID` for
new rows, and `db.TimeLayout` for times stored as text. Migrations are plain SQL
files per module, applied in order at startup and recorded in
`schema_migrations`.

Repository tests use `dbtest.Open`. On SQLite that's an in-memory database. On
PostgreSQL and MySQL it's the database at `TEST_DATABASE_URL`, which the tests
wipe first; without it those tests are skipped. `make test-db` sets it to the
`db-test` container, and the generated CI runs one as a service.

## Adding a module

`layrgo add feature` is for layered projects and refuses a modular monolith.
Add a module by hand, in the shape of `internal/modules/notes`: the contract,
then `make generate`, then the module's `contract/` package, migrations,
repository, service and handler, then embed the handler in `internal/app`. The
`layrgo-backend` skill has the full walkthrough
(`.agents/skills/layrgo-backend/references/module.md`), and agents follow it.

Modules talk to each other only through their `contract` package, and never
query another module's tables. `internal/archtest` fails the build otherwise.

## Without spec-driven development

With `--sdd=false` the project has no `layrgo.yaml`, `specs/` or skills. Its
stack is recorded in `.layrgo.json`, and `AGENTS.md` lists the rules itself.
`layrgo update agents` works on both.
