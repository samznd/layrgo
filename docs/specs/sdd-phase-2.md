# Plan: Full-Stack SDD, Phase 2 (the golden path)

Status: **approved 2026-12-04** · Source: *Layrgo Full-Stack SDD — Implementation
Specification*, Phase 2 · Builds on: [Phase 0](sdd-phase-0.md) (the hand-made
sample) and [Phase 1](sdd-phase-1.md) (SDD in `layrgo init`)

## What Phase 2 delivers

From the spec: the Vite frontend, the monorepo layout, OpenAPI generation for
both sides, and `make dev`, `make test` and `make generate`. **Done when** a
fresh project runs, its tests pass, and CI catches contract drift.

The golden path is **React + Vite, monorepo, modular monolith**.
`examples/sdd-sample/` is that project, built by hand in Phase 0 and tested
there, so Phase 2 turns it into templates rather than designing it again.

## What ships

Two new shapes, behind the existing flags:

| Shape | Flags | What you get |
|---|---|---|
| **Full-stack** (the golden path) | `--frontend vite --architecture modular-monolith` | `api/openapi.yaml`, a modular-monolith Go backend, a React + Vite frontend, one root `Makefile` |
| **API-only, modular monolith** | `--frontend none --architecture modular-monolith` | The same backend and contract, no frontend |

Phase 1's layered API stays exactly as it is, and is still the default. With
`--sdd=false` it must stay byte-for-byte what v1.6.0 generated (the golden
test keeps guarding that). These are refused, with a clear message:

- `--frontend vite --architecture layered`: a frontend needs the contract, and
  the layered layout has none. The message suggests `modular-monolith`.
- `--frontend nextjs`, `--repo separate` (Phase 3), `microservices` (Phase 5),
  and the frameworks and ORMs listed below.

## The generated full-stack project

The sample's layout, with the project name and stack filled in:

```text
shop/
├── layrgo.yaml                 frontend: vite, architecture: modular-monolith
├── AGENTS.md                   short: what the project is, layrgo.yaml, the constitution, the gate rule, "start with sdd"
├── CLAUDE.md                   @AGENTS.md
├── Makefile                    install, dev, generate, check-generated, lint, test, e2e, check
├── docker-compose.yml          the database for local development
├── .github/workflows/ci.yml    check-generated, lint, test: catches contract drift
├── api/openapi.yaml            the contract, with a health endpoint and one sample resource
├── backend/                    Go module: cmd/server, internal/{api,app,modules,platform,archtest}
├── frontend/                   Vite + React + TS, recommended preset, src/{api,features,shared}
├── specs/                      constitution (full-stack), architecture overview, ADR 0001, features/
└── .agents/skills/             sdd*, layrgo-backend, layrgo-frontend (+ .claude/skills link)
```

The checks the sample proved stay in it:

- **Contract drift:** `make check-generated` regenerates both sides and fails
  if anything changed.
- **Module boundaries:** the `archtest` package fails on cross-module imports
  and on SQL that names another module's tables.
- **Auth stated:** a contract test fails if an endpoint doesn't declare
  `security`.
- **No direct `fetch`:** ESLint fails if a component calls `fetch` directly.

The API-only modular-monolith shape is the same tree without `frontend/`, the
frontend lines of the `Makefile` and the `layrgo-frontend` skill.

## How the layers compose

The spec asks for independent layers rather than one template per shape: "If
adding a layer means editing every other layer, the abstraction is wrong."

```text
scaffold.WriteFiles
  ├── repository layer   where things go: monorepo → backend/, frontend/ at the root
  ├── backend layer      layered (today's templates, unchanged) | modular-monolith (new)
  ├── contract layer     api/openapi.yaml + generation config (modular-monolith only)
  ├── frontend layer     none | vite (new)
  ├── root layer         Makefile, compose, CI: assembled from what the layers above provide
  └── sdd layer          Phase 1's, with the constitution, skills and AGENTS.md picked per shape
```

Each layer returns its files, with paths relative to where the repository
layer puts it. The root `Makefile` and CI are built from pieces each layer
contributes (for example, the frontend layer adds `pnpm` targets), so adding
the Next.js layer in Phase 3 means adding a layer, not editing the others.
The layered backend keeps its current code path untouched, so the golden test
stays meaningful.

## After the files are written

`init` already runs `go mod init` and installs dependencies. For the new
shapes it also:

1. installs frontend packages with `pnpm install` (frozen lockfile);
2. runs `make generate`, so the generated server and client are present and
   committed-ready from the start;
3. if Node or pnpm is missing, still writes every file, skips steps 1–2, and
   prints exactly what to install and which command to run next, instead of
   failing halfway.

## Choices in scope, and what's refused for now

| | Full-stack and API-only modular monolith in Phase 2 |
|---|---|
| Frameworks | `gin`, `echo`, `chi`, `iris`, `stdlib`: the generator's targets match Layrgo's pinned versions |
| Fiber | **Refused for now** (decision 2): the code generator targets Fiber v2, while Layrgo pins Fiber v3 |
| Databases | `postgres`, `mysql`, `sqlite` |
| ORM | `none` (`database/sql`) only (decision 4); GORM, XORM and Ent refused with a "planned" message |
| Frontend preset | `recommended` only (decision 5) |

## CLI changes

- The wizard's frontend question appears: **React + Vite (recommended)**, or
  none (API only). Next.js is listed as coming in Phase 3. Choosing Vite skips
  the architecture question, since it needs the modular monolith.
- `--frontend vite` and `--architecture modular-monolith` stop being refused.
- `layrgo add feature` refuses modular-monolith projects with a pointer to the
  `layrgo-backend` skill's module walkthrough. A command for modules is Phase 4
  material.
- `layrgo update agents` renders the short full-stack `AGENTS.md` for these
  projects.

## Tests

The spec's generator criteria, mapped:

| Criterion | Test |
|---|---|
| Every shipped shape generates, builds and passes its own tests in CI | Integration test per shape (5 frameworks × 3 databases, both shapes): generate, then `make generate`, `make check-generated`, `make lint`, `make test`. Layrgo's CI gains Node and pnpm for it. One shape also runs `make e2e`. |
| API-only output with SDD off is identical to today's | The Phase 1 golden test, unchanged |
| Turning SDD off leaves no references | Extended to the new shapes |
| Changing `openapi.yaml` without `make generate` fails CI | Integration test edits the contract, expects `check-generated` to fail |
| A cross-module import fails the boundary check | Integration test adds one, expects `make test` to fail |
| An unshipped shape fails `init` clearly | Extended table: Next.js, separate repos, microservices, Fiber, ORMs, `vite`+`layered` |
| Every generated SKILL.md has valid frontmatter | Extended to `layrgo-backend` and `layrgo-frontend` |

Plus fast unit tests of each layer's file list, so most mistakes show up
without the slow integration run.

## Docs and release

- README: a full-stack quick start.
- Docs site: "What works today" updated, as the spec requires each time a
  phase ships; full-stack pages under For developers (layout, Makefile targets,
  the contract workflow).
- CHANGELOG, then a release tagged **v1.8.0**. The default output doesn't
  change, so it's a minor release (decision 1).

## Decisions to confirm

1. **Default output stays API-only.** The spec's default is Vite, but making
   plain `layrgo init <name> --framework … --database …` produce a full-stack
   project would change what every existing script gets. Proposal: the wizard
   *recommends* React + Vite (it's the first option); the `--frontend` flag
   default stays `none`. Switch the flag default in a major release (v2.0),
   once Phase 2 has been used.
2. **Fiber is API-only for now.** Adding Fiber v2 just for full-stack projects
   would mean two Fiber versions under one flag. Proposal: refuse Fiber for the
   new shapes, and revisit if the generator gains Fiber v3.
3. **Postgres by default, SQLite available.** Postgres with `docker compose`,
   as the spec expects, and `sqlite` for setup-free runs. MySQL too.
4. **`database/sql` only in Phase 2.** The modular-monolith repositories are
   hand-written SQL, as in the sample. An ORM per module multiplies templates
   and tests; proposal: ORMs for the modular monolith come later, refused
   clearly until then.
5. **Recommended frontend preset only.** The minimal preset (TypeScript, the
   client, Vitest, ESLint) comes later and is refused until then.
6. **The generated project commits its generated code**, as the sample does,
   and its CI fails when it's stale (the spec's contract-first rule).
7. **`add feature` doesn't support modules yet**: it refuses with a pointer to
   the skill's walkthrough, and a modules command is considered in Phase 4.

## Next after Phase 2: the product handbook

*Decided 2026-12-04, not part of Phase 2's scope.* Generated projects will
get a **product handbook** for non-developers: what their app does today,
one page per feature (status and try-it-yourself steps), and a log of what
changed. Agents update it when a person accepts a feature at gate 3, from the
spec and verification they already write, so it can't drift from what was
built.

- Plain Markdown first (for example `docs/handbook/`), so API-only projects
  need nothing extra; a VitePress view (`make docs`) for full-stack projects,
  which already have Node.
- Built the Phase 0 way: the skill change written by hand and tested on real
  agents with evaluation scenarios first, then the generator.

It gets its own plan once Phase 2 ships.

## Commits

Small and in order:

1. Repository and root layers, refactored out of today's code, with the golden
   test proving nothing changed.
2. Modular-monolith backend layer, contract layer, and the API-only
   modular-monolith shape end to end.
3. Vite frontend layer and the full-stack shape end to end.
4. CLI flags and wizard.
5. Integration tests, and Node and pnpm in Layrgo's CI.
6. Docs, the site's "What works today", CHANGELOG.

No attribution trailers. One PR, then the v1.8.0 release once you approve it.
