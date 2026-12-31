# Changelog

All notable changes to this project are documented here.
This project follows [Semantic Versioning](https://semver.org/) (`vMAJOR.MINOR.PATCH`).

## Unreleased

## v2.4.1 — 2026-12-31

### Changed
- **The agent skills cover changing something that exists.** The backend skill
  says how to add a field to a module, with its migration, and the frontend
  skill how to add a button that acts on one row. An agent's
  [trial in a two-app project](docs/sdd/m7-results.md) showed what was missing.
- **The skills and the constitution agree on the API contract.** The plan has the
  exact change, and `api/openapi.yaml` changes once the plan is approved. The
  plan template has a "Breaking changes" section.
- **Agents run the tests `layrgo done` doesn't**, such as Cypress, when a change
  affects what they cover, and say so in their report.
- `layrgo update agents` brings the workflow skills' changes to projects that
  exist. The backend and frontend skills and the constitution change in new
  projects only.

## v2.4.0 — 2026-12-30

### Added
- **Websites and dashboards.** `layrgo init` asks which apps a project has. A
  website is styled with Tailwind CSS, and a dashboard with shadcn/ui
  components. It suggests Next.js for a website and React + Vite for a
  dashboard, says why, and lets you pick the other. In a script, use
  `--app web=website` or `--app admin=dashboard:nextjs`. `--frontend` still
  makes a website.
- **Projects with several apps.** Two or more apps make a monorepo, and the
  wizard shows the layout and the reasons before it writes one. Each app is in
  `apps/`; they share a theme and components in `packages/ui`, and the
  generated API client in `packages/api-client`. ESLint keeps the apps from
  importing each other. Nx runs the type checks, tests and builds on top of a
  pnpm workspace, and skips what a change doesn't touch. With the workflow, a
  decision record says why the project has this layout.
- **Agents know which app a change belongs in.** `AGENTS.md` lists the project's
  apps, with their kind, framework and address, and says where each change goes.
  The constitution and the architecture overview describe the same folders. The
  `layrgo-frontend` skill covers one app or several, and building a dashboard
  from shadcn/ui components.
- **`layrgo.yaml` says which apps a project has**: `kind: dashboard` under
  `frontend`, or a list under `apps` with `version: 2`, which needs this
  release or later.
- **A shorter wizard for people who don't write code.** The wizard asks "Are you
  a software developer?" right after the project's name, and checks the name
  first. Someone who answers No says whether they want a website, a dashboard
  or both, sees what they'll get in plain words, and gets the suggested
  frameworks and layout, SQLite and guided mode.

### Changed
- **The wizard starts on a website with Next.js**, where it used to start on
  React + Vite.
- **New projects use pnpm 12.** The version is pinned in `package.json`, and CI
  installs that one. A package can run an install script only if
  `pnpm-workspace.yaml` allows it; Cypress is the only one that does. `layrgo init` needs pnpm 11 or later to install the
  frontend. With an older one it still makes the project, and says to install
  pnpm 12 and run `make install`. Existing projects keep the pnpm they have.
- **New projects check their backend's layout.** The backend follows the
  Standard Go Project Layout, and its architecture test now fails on a `pkg/`
  or `src/` folder, or an executable outside `cmd/`. The `layrgo-backend`
  skill says so too.

## v2.3.2 — 2026-12-29

### Changed
- **Projects without the workflow don't mention approvals.** With
  `layrgo init --sdd=false`, the note at the top of `api/openapi.yaml` says to
  change the contract first, then write the code that implements it.
- **The help for `adopt`, `spec` and `update workflow` matches the rest**: the
  commands are no longer described as experimental.

## v2.3.1 — 2026-12-29

### Changed
- **Guided mode walks the person through approving.** The agent gives them the
  one command to run, says where to run it, and checks that the approval was
  recorded before it starts. `layrgo update agents` brings this to existing
  projects.

## v2.3.0 — 2026-12-28

### Added
- **A guide to building a feature by hand.** The docs go through one feature
  with no AI assistant: contract, migration, backend, frontend and tests, with
  the Layrgo commands along the way. `layrgo init` now ends by saying how to
  make a change yourself, as well as with an agent.
- **A Next.js frontend for new projects.** `layrgo init --frontend nextjs`,
  or *Next.js* in the wizard, makes the Go API with a Next.js 16 frontend on
  its latest version. Pages are Server Components that load data from the Go
  API inside `<Suspense>` and hand it to TanStack Query, so they arrive with
  their content; the browser calls `/api`, which Next.js forwards to the Go
  server. It shares the React + Vite frontend's structure, ESLint rules,
  notes feature and tests. The dev server is on `:3001`, `make test` also
  runs the production build, and `make e2e` runs Cypress against it.
- **New projects keep their dependencies current.** `layrgo init` adds
  `.github/dependabot.yml`: one pull request a week each for Go modules,
  frontend packages and GitHub Actions, run through the project's checks.
  The Layrgo check in `layrgo.yml` skips Dependabot's pull requests, which a
  person reviews and merges. Layrgo's own frontend templates move to the
  latest versions every week, tested end to end before they're proposed.

### Changed
- **Pull requests can fall behind their base.** The `layrgo.yml` workflow that
  `init` and `adopt` write checks the pull request's own commit, so merging
  other work first doesn't make the check fail. In a repository with an older
  workflow, the check says which line to add. It also counts a renamed file's
  old name as part of the work that renamed it.
- **The React + Vite frontend follows bulletproof-react's structure.** New
  projects put pages and routes in `src/app/`, each feature's calls in
  `features/<name>/api/` and its components in `components/`, and shared code
  in `src/lib/` and `src/testing/`. ESLint enforces it: a feature never
  imports another feature or `app/`, names are kebab-case, and there are no
  `index.ts` files that only re-export. Routes load their data before the
  page renders, tests answer API calls with MSW, `pnpm typecheck` covers the
  Cypress tests, and every package is on its latest version.
- **Project instructions say which work waits for approval.** `AGENTS.md` and
  the constitution separate work with a plan or a risk, which a person approves
  before its code is written, from a small change recorded with
  `layrgo done --new`. Run `layrgo update agents` to refresh `AGENTS.md`; it
  describes the frontend structure your project has.

## v2.2.1 — 2026-12-20

### Changed
- **`layrgo update agents` updates the workflow skills**, in projects made
  with `layrgo init` and in repositories set up with `layrgo adopt`, where it
  failed before. Layrgo knows every version of its skill files it has
  released: a file that matches one is replaced, and one edited by hand is
  left alone and named.

## v2.2.0 — 2026-12-20

### Changed
- **`layrgo done` makes one commit per completed piece of work.** The checks
  run on the code's own commit, and the record is committed once, when the
  work completes: a small fix gets one commit instead of two, and a run whose
  checks fail commits nothing, leaving the record for the next run. Changes
  under `specs/features/` no longer count as uncommitted code.
- **Approving happens at a person's terminal.** When `layrgo done` reaches
  work waiting for approval, it shows the work and its risks and asks whether
  to approve it, then goes on. `layrgo spec approve` asks you to confirm, takes
  your name from Git, and refuses without a terminal, so a coding agent can't
  approve its own work. The skills now ask the person to approve.
- **`approval: review` in `layrgo.yaml`** makes an approving pull request
  review the only approval, and `layrgo spec check --base` fails a pull
  request with risky or larger work that wasn't approved by one.
- **`layrgo --help` describes what Layrgo does now**, and no command is marked
  experimental any more.

## v2.1.1 — 2026-12-20

### Changed
- **Adopting Layrgo isn't counted as work.** On a branch that adopts Layrgo,
  `layrgo spec check --base` treats the commit that adds `layrgo.yaml` as
  setup: its files don't count as changes, so they're no longer credited to
  the first piece of work. A later change to one of them counts as usual.
- **CI runs a released Layrgo.** A build of Layrgo from source now writes
  `@latest`, the newest release, into the CI workflow that `init` and
  `adopt` create, instead of `@master`.

## v2.1.0 — 2026-12-20

### Changed
- **`layrgo adopt` tries each check once.** After setting up, it runs each
  check given with `--check` and says whether it passed, failed or couldn't
  run, so a broken check shows before any work depends on it. `--no-try`
  skips this.
- **Clearer `layrgo spec check`.** When a piece of work was checked at a
  commit the branch doesn't have, as after copying, rebasing or squashing
  commits, it names the commit and says how to bring it in. It also lists
  files with uncommitted changes, which it doesn't look at.
- **`layrgo spec approve` says when the work is already approved.** The same
  person approving the same spec, plan and risks again records nothing.
- **`layrgo done` names the commit it makes when it stops.** When the checks
  fail, the commit that saves their results says "checked, not completed".

## v2.0.1 — 2026-12-20

### Changed
- **The commit-msg hook adds only a work id.** It adds the `Layrgo-Work:`
  line only when `layrgo spec current` prints one work id, so an older
  `layrgo` on the PATH, which prints its help instead, leaves the message as
  it was. `layrgo spec hook` replaces a hook from an earlier version; run it
  once in each clone.

## v2.0.0 — 2026-12-20

Layrgo now makes one stack and puts the workflow first. Testing it with
coding agents showed the useful part wasn't the choice of framework. It was
the workflow: the agent writes a plan, waits for your approval, and can't call
the work done until the checks pass on committed code. Every extra stack
spread the work thinner and made that workflow harder to keep right, so the
effort now goes into the workflow and into showing it works on real code.
The workflow also takes fewer steps now, and fits a developer working alone
as well as an agent: commit the code and run `layrgo done`.
The Go module path is now `github.com/samznd/layrgo/v2`, so install it with
`go install github.com/samznd/layrgo/v2/cmd/layrgo@latest`.
v1.9.0 keeps the earlier options:
`go install github.com/samznd/layrgo/cmd/layrgo@v1.9.0`.

### Added
- **`layrgo done`: committed code to completed, in one step.** For a
  developer and an agent alike. It runs the checks in `layrgo.yaml` on the
  committed code (unless they already passed on it), completes the work, and
  commits its record. Small work with no risk is recorded in the same step
  with `--new`. In larger work it does the next unit that can be done, and
  completes the whole after the last one. It starts what isn't started, so
  `start`, `verify` and `complete` are only needed by scripts that want each
  step. At a terminal, `layrgo done` and `layrgo spec new` ask for what's
  missing, in plain words; with `--json`, describing flags or no terminal,
  they never ask.
- **Untracked files don't get in the way.** With untracked files around, the
  checks run in a clean temporary checkout of the commit, so files such as
  `.DS_Store` don't block completion, and a file nobody committed can't make a
  check pass. `untracked: ignore` in `layrgo.yaml` runs them in place.
- **Approval from a pull request review.** On GitHub, through the `gh`
  command, `layrgo done` counts an approving review of the branch's pull
  request as the approval of its work: the reviewer's latest decision, by
  someone with write access, of the spec and plan as they are.
  `layrgo spec approve --from-review` records it on its own.
- **A CI check that every changed file belongs to completed work.**
  `layrgo spec check --base main` fails a pull request with a changed file
  that isn't part of work completed on the branch, and when no completed work
  was checked on its latest code. A commit is part of the work its
  `Layrgo-Work: <id>` line names, or of the next commit that records or
  completes work. A Git hook adds the line when one piece of work is in
  progress: `layrgo adopt` installs it (`--no-hook` skips it), and
  `layrgo spec hook` adds it in any clone. Files that may change without
  tracked work, such as documentation, are listed as globs under `allow` in
  `layrgo.yaml`, or given with `--allow`. `layrgo init` and `layrgo adopt`
  write `.github/workflows/layrgo.yml`, which runs the check on every pull
  request.
- **New projects use the tracked workflow.** `layrgo init` sets up what
  `layrgo adopt` does: the `sdd-minimal` and `sdd-standard` skills, the
  project's checks in `layrgo.yaml`, and a `state.yaml` for each piece of work,
  kept by `layrgo spec`.

### Changed
- **The module path ends in `/v2`.** Go installs v2 releases only by
  `github.com/samznd/layrgo/v2/cmd/layrgo`, and the CI workflow that
  `layrgo init` and `layrgo adopt` write runs Layrgo by that path. An older
  `.github/workflows/layrgo.yml` keeps running v1.9.0; change
  `layrgo/cmd/layrgo` to `layrgo/v2/cmd/layrgo` in it to move it to v2.
- **One stack.** `layrgo init` makes a Go modular monolith on `net/http` and
  `database/sql`, with PostgreSQL or SQLite, and the React + Vite frontend as
  an option. The flags are `--database`, `--frontend` and the workflow ones.
- `layrgo update agents` and `layrgo update workflow` still upgrade projects
  made by v1.8 and v1.9 on `net/http`, and refuse layered, Gin, Echo, Chi,
  Iris, Fiber, MySQL and ORM projects, pointing to v1.9.0.

### Removed
- The layered layout, Gin, Echo, Chi, Iris, Fiber, MySQL, GORM, XORM and Ent,
  `layrgo add feature`, and the `layrgo-api` skill. `--framework`, `--orm`,
  `--architecture` and `--repo` are hidden, and answer with v1.9.0 when given
  something other than what `init` makes.
- `layrgo init` no longer installs the five older workflow skills (`sdd`,
  `sdd-specify`, `sdd-plan`, `sdd-implement`, `sdd-verify`).

## v1.9.0 — 2026-12-11

The new workflow is experimental, and has been evaluated with agents only in
Cursor ([results](docs/sdd/m3-results.md)).

### Added
- **Experimental: small changes in a repository you already have.**
  `layrgo adopt` sets up any Git repository without overwriting anything, and
  `layrgo spec` (`new`, `status`, `approve`, `start`, `verify`, `complete`,
  `check`) keeps each change's state in `specs/features/<id>/state.yaml`. Work
  with a recorded risk needs an approval before it starts, and completing needs
  every check to have passed on committed code. The commands and file formats
  can still change.
- **Experimental: larger work in dependent steps**, in the same repositories.
  `layrgo spec new --depth standard` records it, `plan.md` splits it into units,
  and a person approves both before any code. Units start only after the ones
  they depend on, and the whole completes only when every check passed on the
  final code.
- **Experimental: upgrading projects made by v1.7 and v1.8.**
  `layrgo update workflow` moves a project made by `layrgo init` to the workflow
  `layrgo spec` keeps: checks in `layrgo.yaml`, a `state.yaml` for every feature
  from the status and approval dates in its `spec.md`, the `sdd-minimal` and
  `sdd-standard` skills in place of the old five, and agent instructions that
  name them. It runs only on a clean Git tree, has `--dry-run`, and reports
  features it can't move and skills edited by hand instead of touching them.
  `layrgo spec` reads `## Acceptance criteria` as well as `## How to check`.
- Guided mode in `sdd-minimal` and `sdd-standard`: they talk in plain words, and
  in a guided project every piece of work waits for a person's approval.
- `layrgo spec cancel`, `reopen` and `unlock`, for work that's no longer wanted,
  a unit that wasn't right, and a lock left by a crash.
- The `sdd-minimal` and `sdd-standard` skills, installed by `layrgo adopt` and
  `layrgo update workflow`.
- Clearer messages: a `layrgo.yaml` from a newer Layrgo asks you to upgrade, and
  `layrgo init` says which options aren't available yet. The projects it
  generates are the same as in v1.8.0.

## v1.8.0 — 2026-12-04

### Added
- **Full-stack projects.** `layrgo init --frontend vite` makes an OpenAPI
  contract (`api/openapi.yaml`), a modular-monolith Go backend (`backend/`) and
  a React + Vite frontend (`frontend/`: TypeScript, TanStack Router and Query,
  React Hook Form + Zod, Tailwind, Vitest, Cypress), with one `Makefile`
  (`install`, `db`, `dev`, `generate`, `check-generated`, `lint`, `test`,
  `test-db`, `e2e`, `check`), `docker-compose.yml` and a CI workflow.
- **The API-only modular monolith**, with `--architecture modular-monolith`:
  the same backend and contract, without the frontend.
- Both run on Gin, Echo, Chi, Iris and `stdlib`, with PostgreSQL, MySQL or
  SQLite through `database/sql`. The Go server and the TypeScript client are
  generated from the contract and committed; `make check-generated` fails in
  the project's CI when they're stale.
- Built-in checks in the generated project: module boundaries
  (`internal/archtest`), every endpoint states its auth (a contract test),
  components never call `fetch` directly (ESLint), and errors never leak
  internal text, on every framework.
- With SDD, these projects get a constitution, architecture overview and
  ADR 0001 for their shape, and the `layrgo-backend` and `layrgo-frontend`
  skills in place of `layrgo-api`.
- The wizard asks for the frontend first and recommends React + Vite; that
  answer skips the architecture and ORM questions.

### Changed
- `--frontend vite` implies `--architecture modular-monolith`. Refused before
  anything is written: `vite` with `layered`, and Fiber or an ORM with the
  modular monolith (not available yet).
- `layrgo update agents` understands full-stack projects (`go.mod` in
  `backend/`). `layrgo add feature` refuses them, pointing to the module
  walkthrough in the `layrgo-backend` skill.
- The default is unchanged: without these flags, `init` makes the same
  layered API as v1.7.0, and `--sdd=false` still matches v1.6.0 byte for byte.

### Dependencies
- Generated modular-monolith projects pin oapi-codegen v2.6.0, its runtime
  v1.2.0, kin-openapi v0.133.0 and, for SQLite, `modernc.org/sqlite` v1.38.2.
  No new dependencies in the CLI.

## v1.7.0 — 2026-12-04

### Added
- **Spec-driven development in `layrgo init`, on by default.** Projects get
  `layrgo.yaml` (how the project was set up), `specs/` (a constitution for the
  layered layout, an architecture overview for the stack, and a folder for
  feature specs), the workflow skills and the new `layrgo-api` context skill
  in `.agents/skills`, a `.claude/skills` link for Claude Code, and a short
  section in `AGENTS.md`: start every change with the `sdd` skill, and write
  no code before a person approves the spec and plan.
- **`init` flags** `--sdd`, `--sdd-mode` (`standard` or `guided`), `--agents`
  (`codex`, `claude`, `cursor`), and `--architecture`, `--frontend` and
  `--repo`. The last three accept every option on the full-stack roadmap and
  refuse the unshipped ones (modular monolith, microservices, Vite, Next.js,
  separate repositories) before writing anything, naming the phase that ships
  them.
- **New wizard questions:** the backend architecture (layered, with the
  planned ones listed and explained), whether to set up spec-driven
  development, "Are you a software developer?" (No turns on guided mode), and
  which coding agents to set up for.

### Changed
- In projects made with spec-driven development, `layrgo.yaml` replaces
  `.layrgo.json`. `add feature` and `update agents` read it first, and still
  fall back to `.layrgo.json` and `go.mod` for older projects.
- `--sdd=false` generates exactly what v1.6.0 did; a test compares every file
  of all 72 framework, database and ORM stacks against that output.

### Dependencies
- Added `go.yaml.in/yaml/v3` v3.0.6 (CLI only; generated projects don't use it).

## v1.6.0 — 2026-11-26

### Added
- **`layrgo update agents`** brings the instructions for AI coding agents in an
  existing project up to date: it rewrites `AGENTS.md`, `CLAUDE.md`, `GEMINI.md`
  and `.github/copilot-instructions.md` for the project's stack, so projects
  made by an older Layrgo learn about `layrgo add feature`. It backs up each file
  it changes (`AGENTS.md.bak`, ...) and never overwrites an earlier backup.
  `--dry-run` shows the diff; `--json` prints the result. For projects without
  `.layrgo.json`, it detects the stack from `go.mod` and records it.

### Changed
- `AGENTS.md` tells agents what to do when `layrgo` is not installed: install it
  with `go install`, or follow the hand-written walkthrough when they can't.
  It also points to `layrgo update agents` for refreshing the file.
- `--dry-run` diffs show a changed line as the old line followed by the new
  one, as `diff` does.

## v1.5.1 — 2026-11-26

### Fixed
- **Generated projects could not connect to Postgres with an empty
  `DB_PASSWORD`**, as is common for a local Postgres. `config/database.go` built
  a `key=value` connection string, so the driver read the next setting
  (`dbname=…`) as the password, and XORM rejected the string outright. It now
  builds a `postgres://` URL with `url.UserPassword`, which also escapes
  passwords containing spaces, quotes, `@` or `/`. MySQL and SQLite are
  unchanged.

## v1.5.0 — 2026-11-26

### Added
- **`layrgo add feature`** adds a complete feature to an existing project in one
  command: `layrgo add feature order --fields "customer:string,total:int,paid:bool"`
  writes `internal/order/` (model, store with `Migrate`, service with validation
  and `TODO`s, a service test, handler and routes) for the project's framework,
  database and ORM, wires it into `cmd/main.go`, and runs gofmt, go build, go vet
  and the feature's tests. It serves `POST`, `GET` (list) and `GET /{id}`. Flags:
  `--plural`, `--dry-run`, `--force`, `--json` and `--yes`; it never prompts when
  stdin is not a terminal. Exit codes 0–4 tell agents what happened.
- **`.layrgo.json`** records the project's stack. `layrgo init` writes it; for
  older projects, `add feature` detects the stack from `go.mod` and writes it.

### Changed
- `cmd/main.go` has `// layrgo:wire` and `// layrgo:routes` markers, where
  `add feature` inserts new features. Older projects without them are wired
  after their last feature.
- `AGENTS.md` tells agents to use `layrgo add feature`, and keeps the bookmark
  walkthrough as the reference for what it generates.

## v1.4.0 — 2026-11-18

### Added
- **Generated projects carry instructions for AI coding agents.** `AGENTS.md` is
  written for the project's exact framework, database and ORM: the commands that
  prove a change works, the layering rules, and a complete, compilable example of
  adding a feature with that stack's routing, SQL placeholders and table setup.
  Codex, Cursor, Windsurf, Zed, Amp and others read it directly. `CLAUDE.md` and
  `GEMINI.md` import it for Claude Code and Gemini CLI, and
  `.github/copilot-instructions.md` points GitHub Copilot to it.
- **The sample feature ships with a test.** `internal/message/service_test.go`
  tests the service against a fake store. Agents copy the sample feature's shape;
  in our runs without `AGENTS.md`, agents went from writing tests for a new
  feature 0 times in 5 to 5 times in 5 once the sample had one.

### Changed
- **The sample store creates its own table.** `internal/message/store.go` now has
  a `Migrate` method that creates and seeds a `messages` table (`message` with
  XORM), and `cmd/main.go` calls it at startup before wiring the feature. It is
  safe to run on every start. The response is unchanged:
  `{"message":"data from the store"}`.
- The XORM store's field is named `db`, like the other stores, instead of `engine`.
- Wiring variables in `cmd/main.go` are prefixed with their feature
  (`messageStore`, `messageService`, `messageHandler`), so a second feature can
  be wired alongside without a name clash.

### Fixed
- **Generated Go was not always gofmt-clean.** In `cmd/main.go`, a project name
  that sorts before `github.com` (for example `api`) left the imports unsorted;
  the project's own imports are now a separate group. `pkg/utils/env_utils.go`
  was missing its final newline.

## v1.3.1 — 2026-11-12

### Fixed
- **A test still expected the pre-v1.3.0 sample response.**
  `TestScaffold_RunsWithoutDotEnv` looked for `"data from repository"`, but v1.3.0
  changed the generated app's response to `"data from the store"`, so the test
  suite failed at the v1.3.0 tag. The generated code was correct; only the
  assertion was stale. No change to the CLI or to generated projects: v1.3.0 and
  v1.3.1 produce identical output.

## v1.3.0 — 2026-11-12

### Changed
- **Generated projects are packaged by feature instead of by layer.** The sample
  endpoint now lives in one package, `internal/message`, holding `handler.go`,
  `service.go`, `store.go` and `routes.go`. The previous `internal/handlers`,
  `internal/services`, `internal/repositories`, `internal/routes` and the empty
  `internal/models` are no longer generated. Projects created by earlier versions
  are unaffected; only the output of `layrgo init` changes.
- **The repository is now a `Store`.** `NewRepository` became `NewStore`, in
  `store.go`. The sample response changed with it, from
  `{"message":"data from repository"}` to `{"message":"data from the store"}`.
- **Interfaces are declared where they are used, and constructors return concrete
  types.** Previously `Repository` and `Service` were interfaces defined beside
  their only implementation, and their constructors returned the interface. Now
  the service declares the one-method `store` interface it needs, the handler
  declares what it needs from the service, and `NewStore`/`NewService` return
  `*Store`/`*Service`.

### Added
- Tests render the feature package for every framework and ORM and require the
  output to be gofmt-clean Go.

## v1.2.1 — 2026-11-09

### Fixed
- **`--framework` help text now lists every supported framework.** v1.2.0 added
  `stdlib` to the validation list and the interactive wizard but not to the flag's
  own description, so `layrgo init --help` still read "Fiber, Gin, Echo, Chi, or
  Iris" and the new framework was undiscoverable from the CLI. The feature itself
  worked. All three now read one `cli.Frameworks` slice, and tests assert the help
  text lists every entry and that every entry has renderable templates behind it.

## v1.2.0 — 2026-11-09

### Added
- **`net/http` as a sixth framework, selected with `--framework stdlib`.** Generated
  projects route with `http.ServeMux` method patterns (`"GET /api/v1/message"`), which
  Go 1.22 added, so the stack pulls in **no router dependency at all** — a SQLite +
  `database/sql` project now needs only `godotenv` and the driver. The generated
  `main.go` uses an explicit `http.Server` with read, write, header and idle timeouts
  rather than `http.ListenAndServe`, which sets none.
- Scaffolding with `--framework stdlib` on a toolchain older than Go 1.22 is now
  refused up front, before any files are written. Pre-1.22 `ServeMux` treats
  `"GET /path"` as a literal path, so the project would compile and run while every
  request 404s; the error names the required version and the alternatives.

## v1.1.1 — 2026-11-09

### Fixed
- **`layrgo version` reports the real version when installed with `go install`.**
  The version, commit and date were supplied exclusively by `-ldflags -X`, which only
  the `Makefile` and GoReleaser pass, so a binary from
  `go install github.com/samznd/layrgo/cmd/layrgo@v1.1.0` — the install method the
  README documents — printed `layrgo dev (commit: none, built: unknown)`. The values
  now fall back to `runtime/debug.ReadBuildInfo()`: the module version for a
  `go install <module>@<version>` build, and the `vcs.revision` / `vcs.time` build
  settings for a build from a working tree. Linker-provided values still win when
  present, so `make build` and release archives are unaffected.

### Changed
- Version output is normalized to the `v`-prefixed form. GoReleaser stamps
  `{{ .Version }}`, which has no leading `v`, so release binaries reported `layrgo 1.1.0`
  while module versions and git tags are written `v1.1.0`; both paths now agree.
- The `(commit: …, built: …)` detail is omitted when neither value is known, instead of
  printing the `none` / `unknown` placeholders. A `go install <module>@<version>` build
  resolves a real version but records no VCS metadata, because a module zip contains no
  repository.
- A build from a modified working tree marks its commit `-dirty`, matching what
  `git describe --dirty` already reported on the `Makefile` path.

## v1.1.0 — 2026-11-09

Correctness release plus an internal restructure. Fixes three bugs in v1.0.0 that
could lose work or produce a project that does not run, hardens the generated code,
and moves template generation onto `text/template`.

### Fixed
- **`init` no longer overwrites an existing project.** Scaffolding into a non-empty
  directory is refused; pass `--force` to override. Previously a mistyped project name
  truncated `main.go`, `config/database.go` and the handler in place while `go.mod`
  kept the old dependencies, leaving the project unbuildable.
- **`docker-compose.yml` now matches the database for lowercase flag values.**
  `--database sqlite` or `--database mysql` silently generated a Postgres service,
  because the compose template compared the database name case-sensitively while input
  was validated case-insensitively. Framework, database and ORM values are now
  normalized to their canonical spelling once, at the input boundary.
- **Generated projects start without a `.env` file.** `InitialEnv()` treated a missing
  `.env` as fatal, so `docker compose up --build` — the command the CLI itself prints —
  failed for every generated project: the image ships only the binary and supplies
  configuration as environment variables. A missing `.env` is now ignored, and real
  environment variables take precedence as before.
- **Generated projects no longer fail to install on Go 1.23.** `go mod tidy` ran after
  `go get` and re-resolved pinned modules to their newest compatible release, selecting
  `gorm.io/driver/postgres` v1.6.3 — a module requiring Go 1.25+. With
  `GOTOOLCHAIN=local` the install aborted, so `--database postgres --orm gorm` could
  not be scaffolded at all. Tidy is now advisory and the pins are re-asserted
  afterwards, so the versions the README promises are the versions you get.
- **Generated handlers no longer return internal error text to clients.** Handlers
  responded with `err.Error()`, leaking driver and query detail; they now return a
  generic message.
- **Invalid project names are rejected before any files are written.** Names containing
  path separators (`../escaped` wrote outside the working directory) or characters
  invalid in a Go module path (`my app`) previously failed only after the directory and
  roughly ten files had been created, leaving debris behind.
- A failed scaffold removes the directory it created instead of leaving a partially
  generated project behind. Pre-existing directories are never removed.

### Added
- `--force` flag on `layrgo init`, to scaffold into a non-empty directory.
- Generated projects include a `.gitignore` (ignoring `.env`, build output and `*.db`)
  and a committed `.env.example`, so the default path no longer leads to committing
  database credentials.
- `scaffold.WriteFiles`, which generates project files without installing
  dependencies, allowing every stack combination to be tested without network access.

### Changed
- **Generated `config.Connect()` returns an `error` instead of calling `log.Fatal`,**
  and a matching `config.Close()` was added. `cmd/main.go` handles the error and defers
  the close, which makes the database layer usable from tests and from callers that
  want to retry. *Regenerating an existing project requires updating any custom caller
  of `config.Connect()`.*
- Generated database setup configures connection-pool limits (`SetMaxOpenConns`,
  `SetMaxIdleConns`, `SetConnMaxLifetime`, `SetConnMaxIdleTime`) rather than leaving
  the pool unbounded.
- `context.Context` is threaded through the generated layers: handlers pass the request
  context to the service, which passes it to the repository, which uses the `...Context`
  query variants. Database work is now cancelled when a request is.
- Generated files are written in a deterministic order, so progress output and any
  failure are reproducible between runs.

### Internal
- Templates moved from `fmt.Sprintf` string literals to `text/template` files embedded
  with `//go:embed` (`internal/templates/files/`). Named fields replace repeated
  positional `%s` arguments — a template referencing an unknown field now fails at
  generation time instead of silently producing misordered imports. Adding a framework
  is a template file plus one map entry.
- Per-database driver, DSN and dialector details are consolidated into a single
  `dbSpecs` table, replacing nine near-identical config literals.
- Removed `internal/scaffold/fs.go` and `internal/fileutil.dirOf`, which reimplemented
  `filepath.Join`, `os.MkdirAll` and `filepath.Dir`; `dirOf` also mishandled mixed path
  separators.
- `fileutil.CreateFile` no longer prints to stdout. Progress reporting moved to the
  caller and is redirectable via `scaffold.SetProgressOutput`, so tests run quietly.
- Unsupported framework/database/ORM combinations return a descriptive error instead of
  an empty template string.

### Testing
- Table-driven coverage of all 60 framework x database x ORM combinations.
- An integration test that builds a generated project, runs the binary with **no**
  `.env` present, and asserts `/api/v1/message` returns the expected payload.
- `TestRepositoryTemplate_XORM_ErrorPath` was tautological — its condition could never
  be true, so it passed regardless of the template's contents. Replaced with assertions
  on the specific error paths.
- Added tests for `internal/fileutil`, which previously had none.
- Regression tests for the directory guard, name validation and case normalization.

### Repo
- Removed the 6.4 MB `goscaf` binary from version control (the file is untouched on
  disk) and extended `.gitignore` to cover build output.
- Pinned the Go version in the release workflow, matching CI, so releases are
  reproducible.

### Upgrade notes
Projects generated with v1.0.0 keep working as they are. Regenerating with v1.1.0
changes the `config` package's API (`Connect() error` plus `Close()`), so update any
custom caller. To pick up only the `.env` fix in an existing project, allow a missing
`.env` in `pkg/utils/env_utils.go`:

```go
if err := godotenv.Load(); err != nil {
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	return fmt.Errorf("load .env file: %w", err)
}
```

## v1.0.0 — 2026-06-24

First stable release under standard versioning after the CLI restructure.

### Added
- Standard Go CLI layout (`cmd/layrgo`, `internal/`)
- Interactive and non-interactive `layrgo init`
- `layrgo version` command
- Compilable generated projects with DI wiring
- Docker and docker-compose per database
- CI workflow (`go test`, `go vet`)
- Pinned dependency versions for generated projects

### Supported stacks
- Frameworks: Fiber, Gin, Echo, Chi, Iris
- Databases: Postgres, MySQL, SQLite
- ORMs: GORM, XORM, Ent, or raw `database/sql`

[Unreleased]: https://github.com/samznd/layrgo/compare/v1.1.0...HEAD
[v1.1.0]: https://github.com/samznd/layrgo/compare/v1.0.0...v1.1.0
[v1.0.0]: https://github.com/samznd/layrgo/releases/tag/v1.0.0
