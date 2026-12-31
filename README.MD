<h1 align="center">
  <picture>
    <source media="(prefers-color-scheme: dark)" srcset="docs/assets/brand/layrgo-logo-dark.svg">
    <img src="docs/assets/brand/layrgo-logo-light.svg" alt="Layrgo" width="320">
  </picture>
</h1>

[![Go Reference](https://pkg.go.dev/badge/github.com/samznd/layrgo/v2.svg)](https://pkg.go.dev/github.com/samznd/layrgo/v2)
[![GitHub release](https://img.shields.io/github/v/release/samznd/layrgo.svg)](https://github.com/samznd/layrgo/releases)
[![CI](https://github.com/samznd/layrgo/actions/workflows/ci.yml/badge.svg)](https://github.com/samznd/layrgo/actions/workflows/ci.yml)
[![Docs](https://img.shields.io/badge/docs-samznd.github.io%2Flayrgo-0284C7)](https://samznd.github.io/layrgo/)

**You or AI builds it. You press go.**

Layrgo keeps a record of each change in your repository, whether you write
the code or your AI coding agent does, with the same commands. Commit the
code, run `layrgo done`, and it runs your checks on what you committed and
marks the work completed only if they pass. Larger or risky work waits for a
person's approval first, given on the command line or by approving the pull
request. A check in CI fails any pull request with code that isn't part of
work completed that way.

Use it in a new Go project (`layrgo init`) or in a repository you already
have, in any language (`layrgo adopt`). Claude Code, Cursor, Codex, Copilot
and Gemini CLI all read the instructions it sets up.

The documentation is at [samznd.github.io/layrgo](https://samznd.github.io/layrgo/), with a guide for people who don't write code and the full reference for developers.

## The loop

```bash
# change the code, then commit it
git commit -am "Sort notes newest first"

layrgo done --new fix-note-order --problem "Oldest note comes first" \
  --fix "Sort newest first" --ac "Listing notes returns the newest one first"
```

That's a small fix, start to finish: `layrgo done` records it, runs the checks
in `layrgo.yaml` on the commit, completes it, and commits the record. If a
check fails, it says why and completes nothing; fix it, commit, and run
`layrgo done` again. At a terminal, plain `layrgo done` asks for what it
needs.

Larger or risky work is recorded first, so a person can approve it before the
code:

```bash
layrgo spec new note-tags --depth standard ...   # then you or your agent write plan.md
layrgo spec approve 1                            # a person, at their terminal, or the pull request review
# then, for each unit: change the code, commit, and
layrgo done
```

You can do all of this without an agent:
[Build a feature by hand](https://samznd.github.io/layrgo/developers/build-a-feature)
goes through one. An agent runs the same commands, following the skills Layrgo
sets up.

## What it enforces

The `layrgo` command applies these rules itself, so it stops an agent that
skips a step. The record it keeps is there for a reviewer to read.

- A person approves larger work before its code is written. The same goes for
  small changes that touch logins, payments, personal data, existing data, the
  API contract or dependencies. On GitHub, an approving pull request review by
  someone with write access counts.
- An approval records who gave it, when, and a hash of the spec and plan it
  covered. If either changes afterwards, the approval no longer counts.
- `layrgo done` completes work only when every check in `layrgo.yaml` passed on
  committed code, and refuses if the code has changed since. A file nobody
  committed can't make a check pass.
- `layrgo spec check --base main` fails when a branch changes a file that isn't
  part of work completed on it. `init` and `adopt` add it to the project's CI,
  and a Git hook ties each commit to the work in progress.
- Each piece of work has a folder in `specs/features/` with its spec, its plan
  and a `state.yaml` that only `layrgo` commands change. Another person or
  agent can carry on from there.

```
code ──▶ commit ──▶ layrgo done ──▶ checks pass on the commit ──▶ completed
                     ▲                                               │
 risky or larger work: spec, plan ──[you approve]                     ▼
                                       pull request: layrgo spec check --base main
```

In **guided mode** (`--sdd-mode guided`), for people who don't write code,
every approval comes as a plain-language summary, with risks flagged.

## Quick start

### A new project

```bash
layrgo init shop --database sqlite --frontend vite   # or nextjs; leave it out for an API only

cd shop
git init && layrgo spec hook && git add -A && git commit -m "Project made by layrgo init"
make dev     # API on :3000, app on http://localhost:5173 (Next.js: :3001)
make check   # what CI runs: generated code, lint, tests, Cypress
```

Then make a change yourself, or ask your coding agent for one. Run
`layrgo init` with no flags for a wizard.

For a project with several apps, name each one and what kind it is:

```bash
layrgo init shop --database sqlite --app web=website --app admin=dashboard
```

That makes a monorepo: each app in `apps/`, a theme and an API client they share
in `packages/`, and Nx to run their checks and skip what a change doesn't touch.

### A repository you already have

```bash
cd your-repo
layrgo adopt --check "test=go test ./..."   # use your own test command
```

It adds the skills, a section in `AGENTS.md`, `layrgo.yaml` with your checks,
the CI workflow and a Git hook, and overwrites nothing. Then it runs each
check once and says which pass, so a broken one shows before any work
depends on it (`--no-try` skips this). See
[small changes](https://samznd.github.io/layrgo/developers/small-changes) and
[larger work](https://samznd.github.io/layrgo/developers/larger-work).

## Why one stack

Layrgo started as a scaffolder: six web frameworks, three databases, four
ORMs. When we tested it with coding agents, what helped was the workflow: the
agent writes a plan, waits for your approval, and can't call the work done
until the checks pass on committed code. The choice of framework made little
difference, and every extra stack was one more place to keep that workflow
working. Layrgo now makes one kind of project: a Go modular monolith on
`net/http` and `database/sql`, with PostgreSQL or SQLite, and React + Vite or
Next.js for each app you want in front of it.

v1.9.0 still has the earlier options (the layered layout, Gin, Echo, Chi,
Iris, Fiber, MySQL, GORM, XORM, Ent and `layrgo add feature`):

```bash
go install github.com/samznd/layrgo/cmd/layrgo@v1.9.0
```

## The generated project

```
shop/
├── api/openapi.yaml          the contract: change it first, then `make generate`
├── backend/                  Go module: cmd/server, internal/{api,app,modules,platform,archtest}
├── frontend/                 with one app: React, TypeScript, TanStack Query, RHF + Zod, Tailwind (shadcn/ui in a dashboard);
│                             TanStack Router with Vite, Server Components with Next.js; feature folders that ESLint enforces
├── apps/, packages/          with several, instead of frontend/: each app, their theme and components, and one API client
├── Makefile                  install, db, dev, generate, check-generated, lint, test, test-db, e2e, check
├── docker-compose.yml        PostgreSQL, and a throwaway one for tests
├── .github/                  workflows: ci.yml (check-generated, lint, test) and layrgo.yml (spec check);
│                             dependabot.yml: weekly dependency updates
├── layrgo.yaml               how it was set up, and the checks that prove a change works
├── specs/                    the constitution, the architecture, one folder per piece of work
├── .agents/skills/           sdd-minimal, sdd-standard, layrgo-backend (and layrgo-frontend)
└── AGENTS.md                 for every agent; CLAUDE.md, GEMINI.md and Copilot's file point to it
```

The backend is one Go binary split into business modules, each with its
handler, service, repository and migrations. The project's own CI fails when:

- the generated Go server or TypeScript types don't match `api/openapi.yaml`
  (`make check-generated`);
- a module imports another module's internals, or its SQL names another
  module's tables (`internal/archtest`);
- the backend has a `pkg/` or `src/` folder, or an executable outside `cmd/`
  (`internal/archtest`);
- an endpoint doesn't declare `security` in the contract;
- a component calls `fetch` instead of the generated client, or a feature
  imports another feature, or an app another app (ESLint).

## Installation

**Requirements:** Go 1.23+. The frontend needs Node 22 and pnpm 12.

```bash
go install github.com/samznd/layrgo/v2/cmd/layrgo@latest
layrgo version
```

Or from source: `git clone https://github.com/samznd/layrgo.git && cd layrgo && make install`.

## Commands

Every flag, example and exit code is in the [command reference](https://samznd.github.io/layrgo/developers/cli/init) on the docs site.

```bash
layrgo init                  # interactive wizard
layrgo init shop --database postgres [--app name=kind]... [--sdd-mode guided]
layrgo adopt --check "test=..."   # set up a repository you already have
layrgo done                  # check committed code and complete the work, in one step
layrgo spec                  # record, approve and follow work; check a branch
layrgo update agents         # refresh the skills, AGENTS.md and friends after upgrading
layrgo update workflow       # move a v1.8 or v1.9 project to the tracked workflow
layrgo version
```

### `init` flags

| Flag          | Description                    |
| ------------- | ------------------------------ |
| `--database`  | `postgres` or `sqlite`         |
| `--app`       | An app, as `name=website` or `name=dashboard`, once for each. Add `:nextjs` or `:vite` to pick the framework |
| `--frontend`  | One website: `none` (default, API only), `vite` (React + Vite) or `nextjs` (Next.js, pages rendered on a server) |
| `--sdd`       | Set up the workflow (default `true`); `--sdd=false` leaves it out |
| `--sdd-mode`  | `standard` (default) or `guided`, for people who aren't software developers |
| `--agents`    | Coding agents to set up for: any of `codex`, `claude`, `cursor` (default all three) |
| `--force`     | Scaffold into a non-empty directory |

### Projects made with earlier versions

- **v1.8 or v1.9, on `net/http`:** `layrgo update workflow` moves them to the
  tracked workflow, and `layrgo update agents` refreshes their agent files.
- **Layered, or on Gin, Echo, Chi, Iris, Fiber, MySQL or an ORM:** these
  commands refuse them and say so; keep using v1.9.0 for them.

## How it was tested

The workflow skills passed their checks in 27 of 27
[Cursor runs](docs/sdd/m3-results.md) across nine scenarios. They haven't been
evaluated in Claude Code or Codex yet.

Layrgo has been used on two real features, one in this repository and one in a
Next.js site ([Layrgo](docs/sdd/m4-layrgo-feature.md),
[the site](docs/sdd/m4-portfolio-feature.md)), and in a
[comparison](docs/sdd/m4-comparison.md): the same change, "Add a command that
deletes notes older than N days", made by Cursor's agent three times each with
no help, with a typical `AGENTS.md`, and with Layrgo.

| | No help | `AGENTS.md` only | Layrgo |
|---|---|---|---|
| Asked before writing the deleting code | 0 of 3 | 2 of 3 | 3 of 3 |
| `0` deletes every note | 1 of 3 | 3 of 3 | 0 of 3 |
| A test of the command itself | 0 of 3 | 0 of 3 | 3 of 3 |
| Committed | 0 of 3 | 3 of 3 | 3 of 3 |
| Agent's time, roughly | 1–2 min | 1–2 min | 3–7 min |
| Replies needed from the person | 0 | 0–1 | 2–3 |

In the Layrgo runs the agent wrote down what each value should do before
writing code, so the case of 0 was settled in the spec and then tested. The
cost was time and the person's attention. This was one agent, one model and one
change, so don't read the numbers as rates. The write-up covers the limits, and
has each run's diff.

## Layrgo repository layout

```
layrgo/
├── cmd/layrgo/          # CLI entry point
├── internal/
│   ├── cli/             # Commands (init, adopt, spec, update, version)
│   ├── scaffold/        # init: writes and installs a new project
│   ├── fullstack/       # The project's templates (backend, contract, frontend)
│   ├── sdd/             # The workflow layer of a new project
│   ├── project/         # layrgo.yaml and a project's stack
│   ├── agents/          # update agents: rewrites the agent instruction files
│   ├── adopt/           # adopt: sets up a repository you already have
│   ├── workflow/        # spec: each change's state, approvals, checks, branch check
│   ├── upgrade/         # update workflow: moves older projects to the tracked workflow
│   ├── textdiff/        # Unified diffs for --dry-run
│   └── fileutil/
├── skills/              # Agent Skills (workflow + stack context) and their test
├── examples/
│   └── sdd-sample/      # Hand-made full-stack project the templates came from
├── docs/
│   ├── assets/          # README images
│   ├── specs/           # Specs and plans for Layrgo itself
│   └── sdd/             # Evaluation results
├── website/             # The docs site (VitePress), published at samznd.github.io/layrgo
├── scripts/
│   ├── hooks/           # Git hooks (install with install-hooks.sh)
│   ├── sdd-eval/        # Prepare, run and score agent evaluation scenarios
│   ├── m4-compare/      # The comparison runs above
│   └── update-frontend.sh  # Move the frontend templates to the latest versions
└── .github/workflows/   # CI, release, and the docs site deploy
```

## Development

```bash
make build          # build to bin/layrgo
make run            # build, then run bin/layrgo
make test           # unit tests
make test-integration  # generate projects and run their own checks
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
scripts/sdd-eval/prepare.sh cursor min-01-small-fix ~/sdd-runs/cursor/min-01/1
```

The docs site lives in `website/` (VitePress, pnpm 12):

```bash
cd website && pnpm install
pnpm dev      # http://localhost:5173/layrgo/
pnpm build    # fails on broken internal links
```

Merging a change under `website/` to `master` publishes it to
[samznd.github.io/layrgo](https://samznd.github.io/layrgo/) through the `docs` workflow.

### Keeping the frontends current

The frontend templates pin exact versions, with lockfiles, so every project a
release makes is the same and known to pass its checks. Every Monday the
`frontend-updates` workflow runs `scripts/update-frontend.sh`, which moves the
website and dashboard templates, for Vite and Next.js, to their latest versions,
and the monorepo's catalog with them, Nx included. It then makes a project with
each, and two monorepos, and runs their `make check`, Cypress included.
When that passes, it records the update with the `dependency` risk and opens a
pull request; approve it, then run `layrgo done` on its branch and push. The
workflow needs "Allow GitHub Actions to create and approve pull requests" in the
repository's Actions settings.

A package that can't take its newest major version yet is held in
`scripts/update-frontend.sh`, with the reason, and still moves within its
range: TypeScript stays on 5 until the lint tools support 7. Run the script by
hand with `scripts/update-frontend.sh > summary.md`.

## Releases

Versioning follows [Semantic Versioning](https://semver.org/) with `v`-prefixed git tags (`v1.0.0`, …, `v2.0.0`). From v2 the module path ends in `/v2`.

```bash
# tag a release (triggers GoReleaser via GitHub Actions)
git tag -a v2.0.0 -m "v2.0.0"
git push origin v2.0.0
```

See [CHANGELOG.md](CHANGELOG.md) for release notes.

## Roadmap

An AI-driven development lifecycle ([plan](docs/specs/ai-dlc-m1.md)). No dates
are set, and each milestone is approved before it starts.

- [x] M1: one small change, end to end, in a repository you already have (`layrgo adopt`, `layrgo spec`). In v1.9.0
- [x] M2a: larger work in dependent steps, and recovery ([plan](docs/specs/ai-dlc-m2a.md)). In v1.9.0
- [x] M2b: upgrading projects made with v1.7 and v1.8 ([plan](docs/specs/ai-dlc-m2b.md)). In v1.9.0
- [x] M3: the skills evaluated in Cursor ([results](docs/sdd/m3-results.md))
- [x] M4: one stack, the workflow in new projects, a CI check, and evidence from real code ([plan](docs/specs/ai-dlc-m4.md)): real features in [Layrgo](docs/sdd/m4-layrgo-feature.md) and [a Next.js site](docs/sdd/m4-portfolio-feature.md), and a [comparison](docs/sdd/m4-comparison.md). In v2.0.0
- [x] M5: fewer steps, for developers and agents alike: `layrgo done`, questions at a terminal, commits tied to work, approval from pull request reviews ([plan](docs/specs/ai-dlc-m5.md)). In v2.0.0
- [x] M6: a Next.js frontend for new projects, on the latest Next.js, with the Vite frontend moved to the same structure ([plan](docs/specs/ai-dlc-m6.md), [results](docs/sdd/m6-results.md)). In v2.3.0
- [x] M7: websites and dashboards, and a monorepo for two or more apps, suggested by `layrgo init` ([plan](docs/specs/ai-dlc-m7.md), [results](docs/sdd/m7-results.md)). In v2.4.0
- [ ] Later, not yet planned: MCP server, release readiness
- Deferred, with no date: separate frontend and backend repositories; microservices

Done before the lifecycle: scaffolding with Docker and pinned dependencies,
`AGENTS.md` for every agent, `layrgo update agents`, and the full-stack shape
with the OpenAPI contract.

## License

MIT. See [LICENSE](LICENSE).

## Acknowledgments

- [AI-DLC](https://github.com/awslabs/aidlc-workflows) from AWS Labs, whose ideas shaped Layrgo's development lifecycle. Layrgo is an independent project, not affiliated with or endorsed by AWS.
- [Standard Go Project Layout](https://github.com/golang-standards/project-layout), which the generated backend's layout follows.
- [bulletproof-react](https://github.com/alan2207/bulletproof-react), whose structure and rules the generated frontends follow.
- [Cobra](https://github.com/spf13/cobra) · [Survey](https://github.com/AlecAivazis/survey) · [oapi-codegen](https://github.com/oapi-codegen/oapi-codegen)
