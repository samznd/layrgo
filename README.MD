<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/brand/layrgo-logo-dark.svg">
    <img src="docs/assets/brand/layrgo-logo-light.svg" alt="Layrgo" width="320">
  </picture>
</h1>

[![Go Reference](https://pkg.go.dev/badge/github.com/samznd/layrgo.svg)](https://pkg.go.dev/github.com/samznd/layrgo)
[![GitHub release](https://img.shields.io/github/v/release/samznd/layrgo.svg)](https://github.com/samznd/layrgo/releases)
[![CI](https://github.com/samznd/layrgo/actions/workflows/ci.yml/badge.svg)](https://github.com/samznd/layrgo/actions/workflows/ci.yml)
[![Docs](https://img.shields.io/badge/docs-samznd.github.io%2Flayrgo-0284C7)](https://samznd.github.io/layrgo/)

<p align="center">
  <img src="docs/assets/layrgo-banner.png" width="600" alt="Layrgo v1.9.0. AI builds it. You press go. layrgo init scaffolds a layered Go API and sets up spec-driven development (layrgo.yaml, specs, agent skills); after the spec and plan are approved, the agent runs layrgo add feature order, which wires the feature and passes gofmt, build, vet and tests. New: layrgo adopt, experimental, for a repository you already have.">
</p>

**AI builds it. You press go.**

Layrgo scaffolds a Go project that compiles and is wired from the first command: handler, service and data layers, dependency injection, `.env` config, Docker and pinned dependencies. It also gives AI coding agents the rules to build on it in your project's shape, with tests. Claude Code, Cursor, Codex, Copilot and Gemini CLI all read them.

In our test, agents followed the project's layers **0 times in 5** without those rules and **5 times in 5** with them ([how we measured](#what-we-measured)).

With spec-driven development, on by default, agents also stop for your approval at each step: the spec, the plan, then the code ([how it works](#spec-driven-development)).

📖 **Documentation: [samznd.github.io/layrgo](https://samznd.github.io/layrgo/)**. It explains the workflow for people who don't write code, and has the full reference for developers: every command and flag, the generated files, `layrgo.yaml`, and recipes.

## Why Layrgo?

| Without Layrgo                          | With Layrgo                                  |
| --------------------------------------- | -------------------------------------------- |
| Manually wire handlers, services, stores | Pre-wired `handler → service → store`       |
| Pick framework + DB + ORM from scratch  | Choose your stack interactively or via flags |
| Write Dockerfile and compose yourself   | Docker + compose generated per database      |
| Hope the layout is idiomatic            | Standard Go project layout out of the box    |
| AI agents invent a new structure each time | `AGENTS.md` keeps them in your project's shape |

**Supported stacks:** Fiber · Gin · Echo · Chi · Iris · `net/http` × Postgres · MySQL · SQLite × GORM · XORM · Ent · raw `database/sql`

## Quick start

```bash
go install github.com/samznd/layrgo/cmd/layrgo@latest
layrgo init
```

### Non-interactive (scripts, demos, CI)

```bash
layrgo init myapi \
  --framework gin \
  --database Postgres \
  --orm GORM

cd myapi
go run ./cmd
curl http://localhost:3000/api/v1/message
# {"message":"data from the store"}
```

Then open the project in your AI coding tool and ask it to *"add an orders feature"*.
It reads `AGENTS.md` and builds the feature in the project's own shape, with a test.
See [Works with AI coding agents](#works-with-ai-coding-agents).

### Full stack: React + Vite and a Go API

```bash
layrgo init shop --framework chi --database Postgres --frontend vite

cd shop
make db      # PostgreSQL in docker compose (skip this with SQLite)
make dev     # API on :3000, app on http://localhost:5173
make check   # what CI runs: generated code, lint, tests, Cypress
```

You get an OpenAPI contract, a modular-monolith Go backend and a React +
TypeScript frontend, with code for both sides generated from the contract.
Needs Node and pnpm 8 for the frontend. See [Full-stack projects](#full-stack-projects).

### Dependency-free routing (`net/http`)

`--framework stdlib` generates a project that routes on the standard library, using
the `http.ServeMux` method patterns added in Go 1.22 — so no router is pulled in:

```bash
layrgo init myapi --framework stdlib --database SQLite --no-orm

cd myapi
cat go.mod        # godotenv + the SQLite driver. No router.
go run ./cmd

curl      http://localhost:3000/api/v1/message   # 200 {"message":"data from the store"}
curl -X POST http://localhost:3000/api/v1/message # 405: the GET pattern routes by method
```

The generated `main.go` uses an explicit `http.Server` with read, write, header and
idle timeouts, rather than `http.ListenAndServe`, which sets none.

### Interactive example

```bash
$ layrgo init
? What is your project name? mywebapp
? Choose the frontend: None, API only
? Choose the backend architecture: Layered (recommended)
? Choose your web framework: Gin
? Choose your database system: Postgres
? Would you like to use an ORM? Yes
? Choose your ORM framework: GORM
? Set up spec-driven development? Yes
? Are you a software developer? Yes
? Which coding agents will work on this project? Codex, Claude Code, Cursor

✅ Project "mywebapp" is ready (Gin + Postgres + GORM)

Next steps:
  cd mywebapp
  go run ./cmd
  curl http://localhost:3000/api/v1/message
```

The first answer, **React + Vite (recommended)**, makes a full-stack project
and skips the architecture and ORM questions. Next.js and microservices are
listed as not available yet; picking one says where it stands and asks again.

## Works with AI coding agents

Every generated project includes an `AGENTS.md` written for its exact stack. It
tells an agent how the project is laid out, the rules that keep the layers
apart, the commands that prove a change works, and a complete, compilable
example of adding a feature, using that framework's routing, that database's
SQL placeholders and that ORM's migrations.

One file serves every tool. Codex, Cursor, Windsurf, Zed, Amp and others read
`AGENTS.md` directly; `CLAUDE.md` and `GEMINI.md` import it for Claude Code and
Gemini CLI, and `.github/copilot-instructions.md` points GitHub Copilot to it.
Edit `AGENTS.md` and every tool follows the change.

The sample feature teaches by example too: it ships with a test
(`service_test.go`) and creates its own table at startup (`Migrate`), and agents
copy what they see.

### What we measured

We gave AI agents (Claude Sonnet) the same task, "add an orders feature backed by
Postgres", five times per setup, and tested every result against a real Postgres:

| | Plain Go module | Layrgo + AGENTS.md |
|---|---|---|
| Works end to end | 5/5 | 5/5 |
| Follows `handler → service → store` | 0/5 | 5/5 |
| Wrote tests for the feature | 4/5 | 5/5 |
| Same file layout every run | no | yes |

Before the sample feature shipped with a test, agents working in a Layrgo
project without `AGENTS.md` wrote tests 0 times in 5; with it, 5 times in 5. The
cost of `AGENTS.md` is roughly 7k extra tokens per feature. These are small
samples from one model and one stack, so treat them as a signal, not a benchmark.

## Spec-driven development

`layrgo init` sets up spec-driven development (SDD) by default. Agents write a
spec, a plan and a task list, and stop for a person's approval at each step
before writing code. The docs site has [the plain-language version](https://samznd.github.io/layrgo/guide/how-it-works)
and [the developer reference](https://samznd.github.io/layrgo/developers/sdd-workflow) (statuses, tracks,
file formats).

```
request ──▶ spec.md ──[you approve]──▶ plan.md + tasks.md ──[you approve]──▶ code + tests ──▶ verification.md ──[you accept]──▶ done
```

A feature's state lives in its `spec.md`, so any agent or person can pick it
up. Small bug fixes take a shorter path with a single approval. In **guided
mode** (`--sdd-mode guided`, or answering No to "Are you a software
developer?"), every approval is in plain language: a five-part plan summary,
risks such as logins or personal data flagged with a recommendation for a
developer review, and "try it yourself" steps at the end.

What the project gets, on top of everything above:

| Path | What it is |
|---|---|
| `layrgo.yaml` | How the project was set up; skills and `layrgo` commands read it. Replaces `.layrgo.json`. |
| `specs/constitution.md` | The project's rules, which plans and verifications are checked against |
| `specs/architecture/overview.md` | The architecture, for this exact stack |
| `specs/features/` | One folder per feature: `spec.md`, `plan.md`, `tasks.md`, `verification.md` |
| `.agents/skills/` | The workflow skills (`sdd`, `sdd-specify`, `sdd-plan`, `sdd-implement`, `sdd-verify`) and the stack's context: `layrgo-api` for the layered API, `layrgo-backend` (and `layrgo-frontend` with Vite) for the modular monolith |
| `.claude/skills` | A link to `.agents/skills`, so Claude Code finds them (with `claude` in `--agents`) |
| `AGENTS.md` | Gains a short section: where the setup and rules are, start with the `sdd` skill, and the gate rule |

Cursor finds `.agents/skills` on its own; Codex is pointed there by
`AGENTS.md`. **`--sdd=false` generates the project exactly as before**, byte for
byte: a test compares every file of every stack against the output of the
release before SDD.

### How it was tested

Before any generator code, the skills were written by hand and tested on real
agents with [`scripts/sdd-eval/`](scripts/sdd-eval/) and a hand-made sample
project ([Phase 0 results](docs/sdd/phase-0-results.md)):

| | Claude Code | Cursor | Codex |
|---|---|---|---|
| Finds the skills | yes, through `.claude/skills` | yes, natively in `.agents/skills` | not tested; `AGENTS.md` points it to the skills |
| Pilot scenarios (1 run each) | not run | 10 of 10 pass | not tested |
| Full feature, spec → done (sign-up, sign-in, private notes) | not run | done, 2 corrections at plan review | not tested |

These are single runs from one tool, so treat them as a first signal.

## Existing repositories (experimental)

`layrgo adopt` sets up a Git repository you already have, in any language,
without overwriting anything. Your agent then records each change with
`layrgo spec`, and can complete it only when your checks pass on committed
code.

```bash
cd your-repo
layrgo adopt --check "test=go test ./..."   # use your own test command
```

- **[Small changes](https://samznd.github.io/layrgo/developers/small-changes)** need
  your approval only when they carry a risk, such as personal data.
- **[Larger work](https://samznd.github.io/layrgo/developers/larger-work)** is split
  into units, with a plan you approve before any code.
- **[Projects made with v1.7 or v1.8](https://samznd.github.io/layrgo/developers/upgrading)**
  move to this workflow with `layrgo update workflow`.

The commands and file formats can still change. The skills passed their checks
in 27 of 27 [Cursor runs](docs/sdd/m3-results.md); they haven't been evaluated
in Claude Code or Codex.

## Full-stack projects

Layrgo makes two more shapes besides the layered API:

| Shape | Flags | What you get |
|---|---|---|
| **Full stack** | `--frontend vite` | `api/openapi.yaml`, a modular-monolith Go backend in `backend/`, a React + Vite frontend in `frontend/`, one root `Makefile` |
| **API, modular monolith** | `--architecture modular-monolith` | The same backend and contract, without the frontend |

```
shop/
├── api/openapi.yaml          the contract: change it first, then `make generate`
├── backend/                  Go module: cmd/server, internal/{api,app,modules,platform,archtest}
├── frontend/                 Vite, React, TypeScript, TanStack Router and Query, RHF + Zod, Tailwind
├── Makefile                  install, db, dev, generate, check-generated, lint, test, test-db, e2e, check
├── docker-compose.yml        the database, and a throwaway one for tests (PostgreSQL, MySQL)
├── .github/workflows/ci.yml  check-generated, lint, test
└── layrgo.yaml, specs/, .agents/skills/, AGENTS.md   with SDD
```

Checks built in, which fail the generated project's own CI:

- **Contract drift.** `make check-generated` regenerates the Go server and the
  TypeScript client from `api/openapi.yaml` and fails if either changed.
- **Module boundaries.** `internal/archtest` fails on a cross-module import or
  SQL that names another module's tables.
- **Auth stated.** A contract test fails if an endpoint doesn't declare `security`.
- **No direct `fetch`.** ESLint fails if a component calls `fetch` instead of
  the generated client.

Both shapes support Gin, Echo, Chi, Iris and `stdlib` with PostgreSQL, MySQL or
SQLite, through `database/sql`. Fiber (its code generator targets Fiber v2) and
the ORMs aren't available for the modular monolith yet, and `init` says so
before writing anything. `layrgo add feature` is for layered projects; in a
modular monolith, agents follow the module walkthrough in the `layrgo-backend`
skill. [`examples/sdd-sample/`](examples/sdd-sample/) is the hand-made project
the templates came from.

## Installation

**Requirements:** Go 1.23+ to install the CLI. Generated projects target your local
Go version; the `stdlib` framework needs Go 1.22+ for `net/http` routing (layrgo
refuses the combination on older toolchains rather than generating a project whose
routes silently 404).

```bash
go install github.com/samznd/layrgo/cmd/layrgo@latest
```

Or build from source:

```bash
git clone https://github.com/samznd/layrgo.git
cd layrgo
make install
layrgo version
```

## Generated project layout

Layrgo packages code **by feature**: everything about one feature lives
in one package, so a change to it touches one directory.

```
your-project/
├── cmd/main.go              # Entry point with DI wiring
├── config/database.go       # DB connection for your stack
├── internal/
│   ├── message/             # One package per feature
│   │   ├── handler.go       # HTTP layer
│   │   ├── service.go       # Business logic
│   │   ├── service_test.go  # Service test with a fake store
│   │   ├── store.go         # Data access, plus Migrate for its table
│   │   └── routes.go        # Route registration
│   └── middleware/          # Ready for your middleware
├── pkg/utils/               # Env loader
├── Dockerfile
├── docker-compose.yml
├── .gitignore
├── .env.example
├── .env                     # gitignored; local overrides
├── layrgo.yaml              # How the project was set up (with SDD); commit it
├── .layrgo.json             # Instead of layrgo.yaml, with --sdd=false
├── specs/                   # Constitution, architecture, feature specs (with SDD)
├── .agents/skills/          # Workflow skills and layrgo-api (with SDD)
├── AGENTS.md                # Instructions for AI coding agents
├── CLAUDE.md                # Claude Code: imports AGENTS.md
├── GEMINI.md                # Gemini CLI: imports AGENTS.md
└── .github/copilot-instructions.md  # GitHub Copilot: points to AGENTS.md
```

To add a feature, run `layrgo add feature` (below). It writes `internal/<name>`
for your stack, wires it into `cmd/main.go` above the `// layrgo:wire` and
`// layrgo:routes` markers, and checks that the project still builds and passes
its tests. `AGENTS.md` walks through the same code by hand, for changes the
command does not cover.

Interfaces are declared by the code that uses them, and constructors return
concrete types ("accept interfaces, return structs"). The service declares the
one-method `store` interface it needs; `NewStore` returns a `*Store`. A test can
hand the service a fake store without a database, as the generated
`service_test.go` does.

## Commands

Every flag, example and exit code is in the [command reference](https://samznd.github.io/layrgo/developers/cli/init) on the docs site.

```bash
layrgo init                  # interactive wizard
layrgo init myapp --flags    # non-interactive scaffold
layrgo add feature <name> --fields "..."   # add a feature to the project in .
layrgo update agents         # refresh AGENTS.md and friends after upgrading
layrgo adopt                 # set up a repository you already have (experimental)
layrgo spec                  # record, verify and complete changes (experimental)
layrgo update workflow       # move a v1.7 or v1.8 project to the new workflow (experimental)
layrgo version               # print version
layrgo --help
```

### `init` flags

| Flag          | Description                    |
| ------------- | ------------------------------ |
| `--framework` | Fiber, Gin, Echo, Chi, Iris, or `stdlib` (net/http, no router dependency; needs Go 1.22+) |
| `--database`  | Postgres, MySQL, or SQLite     |
| `--orm`       | GORM, XORM, or Ent             |
| `--no-orm`    | Use `database/sql` instead     |
| `--force`     | Scaffold into a non-empty directory |
| `--sdd`       | Set up spec-driven development (default `true`); `--sdd=false` generates the project as before |
| `--sdd-mode`  | `standard` (default) or `guided`, for people who aren't software developers |
| `--agents`    | Coding agents to set up for: any of `codex`, `claude`, `cursor` (default all three) |
| `--architecture` | `layered` (default) or `modular-monolith`. `microservices` is deferred |
| `--frontend`  | `none` (default, API only) or `vite` (React + Vite; implies `modular-monolith`). `nextjs` is planned |
| `--repo`      | `monorepo` (default). `separate` is deferred |

Choosing one that isn't available fails before anything is written, saying
where it stands.

### `add feature`

Run from the project root (the directory with `go.mod`):

```bash
layrgo add feature order --fields "customer:string,note:text?,total:int,paid:bool"
```

This creates `internal/order/` with `model.go`, `store.go`, `service.go`,
`service_test.go`, `handler.go` and `routes.go`, serving `POST /api/v1/orders`,
`GET /api/v1/orders` and `GET /api/v1/orders/{id}` from an `orders` table.

| Flag | Description |
| --- | --- |
| `--fields` | `name:type` list. Types: `string`, `text`, `int`, `float`, `bool`, `time`. A trailing `?` makes a field optional (nullable). Every feature gets an `id`. |
| `--plural` | Override the derived plural, e.g. `--plural people` for `person` |
| `--dry-run` | Print the files and the `cmd/main.go` diff; write nothing |
| `--force` | Replace an existing `internal/<name>` package |
| `--json` | Print the result as JSON (for agents and scripts) |
| `--yes` | Never prompt; fail on anything missing instead |

Without `--fields`, it asks for them when run at a terminal. It never prompts
when stdin is not a terminal, so agents and CI can't hang on it.

Exit codes: `0` created, wired and checked · `1` invalid input or not a Layrgo
project, nothing written · `2` the feature exists (without `--force`) · `3`
files created but `cmd/main.go` could not be wired (the lines to paste are
printed) · `4` created and wired, but gofmt, build, vet or test failed.

Projects created before v1.5.0 work too: the stack is read from `go.mod` and
saved to `.layrgo.json`, and the feature is wired after the last existing one.

### `update agents`

Projects created by an older Layrgo keep the agent instructions of that
version, so their agents don't know about newer commands such as
`add feature`. After upgrading, run from the project root:

```bash
layrgo update agents --dry-run   # show what would change
layrgo update agents
```

It rewrites `AGENTS.md`, `CLAUDE.md`, `GEMINI.md` and
`.github/copilot-instructions.md` for the project's stack. Each file it
changes is backed up first (`AGENTS.md.bak`, then `AGENTS.md.bak.2`, ...), so
copy anything you added by hand from the backup, then delete it. Files already
up to date are left alone. `--json` prints the result for scripts.

## Layrgo repository layout

```
layrgo/
├── cmd/layrgo/          # CLI entry point
├── internal/
│   ├── cli/             # Commands (init, add feature, adopt, spec, update, version)
│   ├── scaffold/        # Scaffolding engine
│   ├── feature/         # add feature: names, fields, wiring, checks
│   ├── project/         # An existing project's module and stack (.layrgo.json)
│   ├── agents/          # update agents: rewrites the agent instruction files
│   ├── adopt/           # adopt: sets up a repository you already have
│   ├── workflow/        # spec: each change's state, approvals and checks
│   ├── upgrade/         # update workflow: moves older projects to the new workflow
│   ├── textdiff/        # Unified diffs for --dry-run
│   ├── templates/       # Template rendering
│   │   └── files/       # The templates, AGENTS.md's included
│   └── fileutil/
├── skills/              # SDD Agent Skills (workflow + stack context) and their test
├── examples/
│   └── sdd-sample/      # Hand-made full-stack project the skills are tested in
├── docs/
│   ├── assets/          # README images
│   ├── specs/           # Specs and plans for Layrgo itself
│   └── sdd/             # SDD evaluation results
├── website/             # The docs site (VitePress), published at samznd.github.io/layrgo
├── scripts/
│   ├── hooks/           # Git hooks (install with install-hooks.sh)
│   └── sdd-eval/        # Prepare, run and score agent evaluation scenarios
└── .github/workflows/   # CI, release, and the docs site deploy
```

## Development

```bash
make build          # build to bin/layrgo
make run            # build, then run bin/layrgo
make test           # unit tests
make test-integration  # scaffold + go build smoke test
make vet
make clean          # remove bin/
```

Run `scripts/install-hooks.sh` once after cloning to install the repo's git
hooks. Its `commit-msg` hook removes the Cursor and Claude co-author trailers
from commit messages.

`make test` also checks the skills (`go test ./skills/`). The sample project
and the evaluation kit have their own commands:

```bash
cd examples/sdd-sample && make install && make check   # generated code, lint, tests, e2e
scripts/sdd-eval/selftest.sh                           # every scenario still prepares cleanly
scripts/sdd-eval/prepare.sh cursor std-01-no-spec ~/sdd-runs/cursor/std-01/1
```

The docs site lives in `website/` (VitePress, pnpm):

```bash
cd website && pnpm install
pnpm dev      # http://localhost:5173/layrgo/
pnpm build    # fails on broken internal links
```

Merging a change under `website/` to `master` publishes it to
[samznd.github.io/layrgo](https://samznd.github.io/layrgo/) through the `docs` workflow.

## Releases

Versioning follows [Semantic Versioning](https://semver.org/) with `v`-prefixed git tags (`v1.0.0`, `v1.1.0`, …, `v1.9.0`).

```bash
# tag a release (triggers GoReleaser via GitHub Actions)
git tag -a v1.9.0 -m "v1.9.0"
git push origin v1.9.0
```

See [CHANGELOG.md](CHANGELOG.md) for release notes.

## Roadmap

- [x] Multi-framework support (Fiber, Gin, Echo, Chi, Iris, net/http)
- [x] Docker + compose per database
- [x] Compilable generated output with DI
- [x] Non-interactive `init` flags
- [x] AGENTS.md for AI coding agents (Claude Code, Cursor, Codex, Copilot, Gemini)
- [x] Sample feature with a test and startup table setup, for agents to copy
- [x] `layrgo add feature` for agents and humans
- [x] `layrgo update agents`, so older projects get the current agent instructions
- [x] Full-stack, spec-driven Layrgo ([plan](docs/specs/sdd-phase-0.md)):
  - [x] Phase 0: SDD skills and a hand-made sample, tested on real agents (Cursor: 10/10 pilot scenarios and a full auth feature to done; Claude Code: skill discovery only; Codex not evaluated)
  - [x] Phase 1: `layrgo.yaml`, `specs/`, skills and agent files in today's API-only output; `--sdd=false` leaves it unchanged
  - [x] Phase 2: React + Vite frontend, modular monolith, monorepo, OpenAPI generation for both sides
- [ ] An AI-driven development lifecycle ([plan](docs/specs/ai-dlc-m1.md)), which replaces the earlier Phases 3–5. No dates are set, and each milestone is approved before it starts:
  - [x] M1: one small change, end to end, in a repository you already have (`layrgo adopt`, `layrgo spec`). Experimental, in v1.9.0
  - [x] M2a: larger work in dependent steps, and recovery, in the same repositories ([plan](docs/specs/ai-dlc-m2a.md)). Experimental, in v1.9.0
  - [x] M2b: upgrading projects made with v1.7 and v1.8, skills included ([plan](docs/specs/ai-dlc-m2b.md)). Experimental, in v1.9.0
  - [x] M3: the skills evaluated in Cursor ([results](docs/sdd/m3-results.md)); Claude Code and Codex not evaluated
  - [ ] M4: the lifecycle in generated projects; Next.js frontend
  - [ ] M5: release readiness and operations; a product handbook
  - [ ] M6: MCP server, so agents can call Layrgo as a tool
- Deferred, with no date: separate frontend and backend repositories; microservices
- [ ] Sample store test, so agents test their SQL too
- [ ] GraphQL scaffold
- [ ] gRPC scaffold
- [ ] SQLBoiler support

## License

MIT — see [LICENSE](LICENSE).

## Acknowledgments

- [AI-DLC](https://github.com/awslabs/aidlc-workflows) from AWS Labs, whose ideas shaped Layrgo's development lifecycle. Layrgo is an independent project, not affiliated with or endorsed by AWS.
- [Standard Go Project Layout](https://github.com/golang-standards/project-layout)
- [Cobra](https://github.com/spf13/cobra) · [Survey](https://github.com/AlecAivazis/survey)
