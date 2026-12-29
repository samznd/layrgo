# The generated project

`layrgo init` makes one kind of project: an OpenAPI contract, a Go backend
split into business modules (a modular monolith) on `net/http` and
`database/sql`, and the React apps you ask for, built from the same contract.
One app is in `frontend/`; two or more make
[a monorepo](#with-several-apps).

```bash
layrgo init shop --database postgres --frontend vite
layrgo init site --database postgres --frontend nextjs
layrgo init shop --database sqlite             # the API only
```

The database is PostgreSQL or SQLite. Routing uses the `http.ServeMux` method
patterns from Go 1.22, so no router is pulled in. Layrgo v1.9.0 has the
layered layout, other frameworks, MySQL and the ORMs
([why they went](../what-works-today#why-one-kind-of-project)).

## Layout

```text
shop/
├── api/openapi.yaml               the contract; both sides are generated from it
├── backend/                       Go module shop/backend
│   ├── cmd/server/main.go         config, database, migrations, server, graceful shutdown
│   └── internal/
│       ├── api/                   GENERATED server code (api.gen.go) and the contract's tests
│       ├── app/                   app.go composes the modules; router.go mounts them on net/http
│       ├── modules/notes/         the sample module: contract/, handler, service, repository, migrations/
│       ├── platform/              config, db (migrations, SQL helpers), dbtest, httpx (errors, auth hook)
│       └── archtest/              fails on cross-module imports, foreign table names and a broken layout
├── frontend/                      with one app
│   ├── src/api/schema.gen.ts      GENERATED types for the client
│   ├── src/app/                   pages and routes; composes the features
│   ├── src/features/notes/        the sample feature: api/ (one file per call) and components/
│   ├── src/lib/                   the one API client (openapi-fetch) and the query client
│   ├── src/testing/               test setup, and MSW answering as the API does
│   └── cypress/                   the end-to-end tests
├── scripts/                       dev.sh, e2e.sh
├── Makefile
├── docker-compose.yml             PostgreSQL: `db`, and `db-test` for the tests
├── .github/
│   ├── dependabot.yml             weekly updates for Go modules, frontend packages and actions
│   └── workflows/
│       ├── ci.yml                 check-generated, lint, test
│       └── layrgo.yml             layrgo spec check, on every pull request but Dependabot's
├── layrgo.yaml                    the setup, and the checks `layrgo done` runs
├── specs/                         constitution.md, architecture/, and features/ for each piece of work
├── .agents/skills/                sdd-minimal, sdd-standard, layrgo-backend (and layrgo-frontend)
├── AGENTS.md                      for every agent; CLAUDE.md, GEMINI.md and
└── .github/copilot-instructions.md   Copilot's file point to it
```

A dashboard also has `src/components/ui/`, with the shadcn/ui components its
screens are built from, and `components.json`, which shadcn's command reads.

### With several apps

::: info This needs the next release
So do dashboards, and [`--app`](./cli/init#apps).
:::

`layrgo init shop --database sqlite --app web=website --app admin=dashboard`
has the same `api/`, `backend/` and files around them, and these in place of
`frontend/`:

```text
shop/
├── apps/
│   ├── web/                       a website: src/ and cypress/, as in frontend/ above
│   └── admin/                     a dashboard
├── packages/
│   ├── api-client/                the one API client, and src/schema.gen.ts, GENERATED
│   └── ui/
│       ├── src/theme.css          colours, corners and type, for every app
│       └── src/components/        the dashboards' shadcn/ui components
├── package.json                   the commands for all of them
├── pnpm-workspace.yaml            the workspace, and one version of each package
├── nx.json                        how Nx runs and caches the type checks, tests and builds
├── eslint.config.js               the rules for every app and package
└── tsconfig.base.json             the TypeScript settings they extend
```

| To change | Go to |
|---|---|
| One app's pages and features | `apps/<name>/src/` |
| Colours, corners and type, everywhere | `packages/ui/src/theme.css` |
| A dashboard component | `packages/ui/src/components/` |
| The API | `api/openapi.yaml`, then `make generate` |

An app never imports another app, and a package never imports an app; ESLint
fails otherwise. The project's `AGENTS.md` lists its apps, with the address of
each.

### The checks and the apps

The checks in `layrgo.yaml` are `make check-generated`, `make lint` and
`make test`. Edit the list to change what proves a change works.

The backend serves the API under `/api/v1` on port 3000. In development the
frontend's dev server forwards `/api` to it: Vite on port 5173, or Next.js on
port 3001. With several apps, a second one on the same framework gets the next
port.

Both frontends use React 19, TypeScript, TanStack Query, React Hook Form with
Zod, Tailwind CSS 4, Vitest with Testing Library and MSW, and Cypress, on
their latest versions, pinned, with a committed `pnpm-lock.yaml`. pnpm itself is
pinned in `package.json`, and CI uses that version. A package may run an
install script only if `pnpm-workspace.yaml` allows it; Cypress is the only one
that does. Both frontends share one structure: `src/app/` composes the features in `src/features/`, which use
shared code in `src/lib/` and `src/testing/`. ESLint enforces it: a feature
never imports another feature or `app/`, names are kebab-case, and every API
call goes through the generated client. They differ in how pages work:

- **React + Vite** is an app that runs in the browser. TanStack Router's
  routes load their data before the page renders.
- **Next.js** renders pages on a server. A page loads its data from the Go
  API inside `<Suspense>` and hands it to TanStack Query, so it arrives with
  its content. Its docs ship with it, in `frontend/node_modules/next/dist/docs/`.

## Makefile

Run everything from the project root.

| Target | What it does |
|---|---|
| `make install` | Go modules, and the apps' packages with `pnpm install --frozen-lockfile` |
| `make db` | Starts the development and test databases with `docker compose` (PostgreSQL) |
| `make dev` | The backend and each app's dev server together; Ctrl-C stops both |
| `make generate` | Regenerates the Go server and the TypeScript types from `api/openapi.yaml` |
| `make check-generated` | Regenerates, and fails if that changed anything |
| `make lint` | gofmt and `go vet`; ESLint, Prettier and the type check for the frontend |
| `make test` | Backend tests with `-race`; Vitest for the frontend, and for Next.js, its production build |
| `make test-db` | `make test`, with the database tests running against the `db-test` database |
| `make e2e` | Cypress against the real backend and the frontend (Vite's dev server, or Next.js's production build) |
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

## Databases

`DATABASE_URL` sets the database; the default matches `docker-compose.yml`
(SQLite: `app.db`). The modules write portable SQL with the helpers in
`platform/db`: `?` placeholders through `db.Rebind`, `db.InsertReturningID` for
new rows, and `db.TimeLayout` for times stored as text. Migrations are plain SQL
files per module, applied in order at startup and recorded in
`schema_migrations`.

Repository tests use `dbtest.Open`. On SQLite that's an in-memory database. On
PostgreSQL it's the database at `TEST_DATABASE_URL`, which the tests
wipe first; without it those tests are skipped. `make test-db` sets it to the
`db-test` container, and the generated CI runs one as a service.

## Adding to a module

[Build a feature by hand](./build-a-feature) adds an endpoint, a migration and a
page to the notes module, with the code for each layer.

## Adding a module

Add a module, in the shape of `internal/modules/notes`: the contract,
then `make generate`, then the module's `contract/` package, migrations,
repository, service and handler, then embed the handler in `internal/app`. The
full walkthrough, with code, is in your project, in
`.agents/skills/layrgo-backend/references/module.md`; people and agents use the
same one.

Modules talk to each other only through their `contract` package, and never
query another module's tables. `internal/archtest` fails the build otherwise.

The backend follows the
[Standard Go Project Layout](https://github.com/golang-standards/project-layout),
and the same test keeps it that way: it fails on a `pkg/` or `src/` folder in
`backend/`, and on an executable outside `cmd/`.

## Without the workflow

With `--sdd=false` the project has no `layrgo.yaml`, `specs/`, skills or
`layrgo.yml` workflow. Its stack is recorded in `.layrgo.json`, and
`AGENTS.md` lists the rules itself. `layrgo update agents` works on both.
