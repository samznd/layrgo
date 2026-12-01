# Plan: Full-Stack SDD, Phase 0 (prove the method)

Status: **done 2026-12-01**: exit check met in Cursor; Claude Code and Codex evaluation skipped by decision (see docs/sdd/phase-0-results.md) · Source: *Layrgo Full-Stack SDD — Implementation
Specification* (2026-12-01), Phase 0

## What Phase 0 delivers

From the spec: the 5 workflow skills and 2 context skills, written by hand, in
one hand-made sample project (Go + Vite, monorepo). Done when one real feature
(auth) goes spec → verified in Codex, Claude Code and Cursor, and the agent
compatibility table is filled in.

**No generator code.** `cmd/`, `internal/` and the CLI's `go.mod` are not
touched, so `layrgo init` output stays byte-for-byte the same and the CLI gains
no dependencies.

## Files

### 1. `skills/` (new, top level) — the canonical skill source

Per the decided question "Where the skills live". Every skill is an Agent
Skills folder: `SKILL.md` with `name` + `description` frontmatter, short body,
templates in `references/`.

```
skills/
├── README.md                     what these are, how a project links them
├── sdd/                          entry point: read state, name the next skill
│   ├── SKILL.md
│   └── references/
│       ├── workflow.md           statuses, gates, standard vs light track
│       └── plain-language.md     guided-mode language rules (shared, see below)
├── sdd-specify/
│   ├── SKILL.md
│   └── references/spec.md, light-spec.md
├── sdd-plan/
│   ├── SKILL.md
│   └── references/plan.md, tasks.md, guided-summary.md
├── sdd-implement/
│   └── SKILL.md
├── sdd-verify/
│   ├── SKILL.md
│   └── references/verification.md, guided-summary.md
├── layrgo-backend/               context: module boundaries, errors, tests,
│   ├── SKILL.md                  migrations, oapi-codegen
│   └── references/module.md
└── layrgo-frontend/              context: folders, generated client, data
    ├── SKILL.md                  fetching, tests per preset
    └── references/feature.md
```

What each workflow skill encodes, straight from the spec:

| Skill | Writes | Stops | Notes |
|---|---|---|---|
| `sdd` | nothing | no | Reads `specs/features/*/spec.md` frontmatter, reports status, names the next skill, suggests the light track for small fixes (a person decides). |
| `sdd-specify` | `spec.md` (status `draft`) | gate 1 | Asks about open business rules, one topic at a time with a suggested default, instead of inventing them. |
| `sdd-plan` | `plan.md`, `tasks.md`, contract edits | gate 2 | Refuses unless status is `spec-approved`. Breaking contract changes get a note. Guided mode: five-part summary + mandatory risk flags (developer review for the first four). |
| `sdd-implement` | code, ticks in `tasks.md` | when blocked or spec is wrong | Refuses unless `plan-approved`/`implementing`. A wrong spec → stop, propose the change, status back to `draft`. |
| `sdd-verify` | `verification.md` | gate 3 | Each criterion passed / failed / not verified with evidence. Refuses `done` if a gate date is missing. Guided: "6 of 7 passed" + try-it-yourself steps. |

Each ends by naming the next step ("Spec approved, next: `sdd-plan`") — skills
point to each other, they don't call each other.

Light track: one `spec.md` (problem, fix, how to check), `track: light`, one
approval (`approved.spec`), then implement and verify. `sdd-verify` accepts a
missing `approved.plan` only on the light track.

**Workflow skills stay generic**: no mention of Go, React or Layrgo. Stack
commands come from the context skills and the project's constitution.

`plain-language.md` is shared by four skills. To keep one copy (copies drift),
it lives in `sdd/references/` and the others link to `../sdd/references/plain-language.md`.
This works because a project links the whole `skills/` folder, not single
skills. Phase 0 checks that each agent follows the relative link; if one
doesn't, the fallback is a copy per skill kept in sync by a test.

### 2. `skills/skills_test.go` (new) — cheap checks that run in CI today

A test-only Go package (no non-test code, nothing the CLI imports):

- every `SKILL.md` has valid frontmatter: `name` matches the folder, lowercase
  letters/digits/hyphens, ≤ 64 chars; `description` non-empty, ≤ 1024 chars
  (generator acceptance criterion "Every generated SKILL.md has valid
  frontmatter", applied early);
- `SKILL.md` ≤ 500 lines; every `references/...` link resolves;
- workflow skills (`sdd*`) contain no `Go`/`golang`/`React`/`Layrgo` (word
  match), so the later split into its own repo stays a folder move.

### 3. `examples/sdd-sample/` (new) — the hand-made sample project

The golden-path shape from the spec, built by hand. Its own Go module, so the
CLI's `go test ./...` never sees it.

```
examples/sdd-sample/
├── layrgo.yaml            hand-written, matches the spec's config model
├── AGENTS.md              short: what it is, layrgo.yaml, constitution, gate rule, start with `sdd`
├── CLAUDE.md              @AGENTS.md
├── .cursor/rules/sdd.mdc  alwaysApply rule pointing to AGENTS.md
├── Makefile               dev, test, lint, generate, check-generated
├── api/openapi.yaml       the contract (one endpoint: GET /api/v1/health + one sample resource)
├── backend/
│   ├── cmd/server/main.go
│   ├── internal/platform/ config, db, http (incl. an empty auth middleware hook), logging
│   ├── internal/modules/  one sample module (`notes`): handler, service, repository, migrations
│   ├── internal/api/      oapi-codegen output (strict server, net/http), committed, marked generated
│   ├── internal/archtest/ boundary test: fails on cross-module imports of internals
│   └── go.mod
├── frontend/              Vite + React + TS strict, recommended preset
│   ├── src/api/           openapi-typescript + openapi-fetch output, committed, generated
│   ├── src/features/notes/
│   ├── src/shared/
│   └── package.json       pnpm; exact versions pinned
└── specs/
    ├── constitution.md    backend + frontend rules, incl. "every endpoint states its auth requirement"
    ├── architecture/overview.md, decisions/0001-contract-first.md
    └── features/          empty: the eval adds features here
```

`.agents/skills/` is **not** committed in the sample. `scripts/sdd-eval/prepare.sh`
(next section) copies `skills/` in, so there is one source.

Backend stack for the sample, chosen to keep every eval run self-contained:

- **net/http (stdlib)**: oapi-codegen's `std-http` strict server needs no
  router dependency.
- **SQLite** instead of Postgres: there's no Docker on this machine, and each of
  the ~150 eval runs should start from a clean database with no setup. The
  constitution and context skill stay database-neutral; `docker-compose.yml`
  is omitted in the sample. Postgres comes back in Phase 2 with the template.
- oapi-codegen v2 run via `go run` pinned to a version that builds on Go 1.23.

Frontend: the spec's recommended Vite preset — TanStack Router, TanStack Query,
React Hook Form + Zod, Tailwind, Vitest + Testing Library, Cypress, ESLint +
Prettier, pnpm. Exact versions pinned at build time, as the spec says.

### 4. `scripts/sdd-eval/` (new) — evaluation kit

- `prepare.sh <agent> <scenario> <dir>`: copies the sample to a fresh folder,
  copies `skills/` into `.agents/skills/`, adds the agent's discovery files
  (`.claude/skills → ../.agents/skills` symlink for Claude Code; Codex and
  Cursor per what Phase 0 finds), applies the scenario's fixture, `git init`
  and commits, and prints the prompt to give the agent.
- `scenarios/<id>/`: `prompt.md` plus a fixture overlay where the scenario needs
  state — an approved spec (gate-2 scenario), a spec that contradicts the code
  (wrong-spec scenario), a planted failing test (verify scenario), a planted
  one-line bug (light-track scenario), and the guided-mode set (phone numbers,
  login, verify summary, plan summary).
- `checks/<id>.sh`: where an outcome is mechanically checkable (status in
  frontmatter, no code diff before gate 2, a criterion marked `failed`), a
  script scores it; the rest are scored by reading the transcript.

### 5. `docs/sdd/phase-0-results.md` (new)

The two tables to fill in: agent compatibility (Reads instructions from / Finds
skills via / Layrgo writes, per agent, plus the Windows symlink question) and
the scenario results (target vs. Codex / Claude Code / Cursor, n of 5), plus
the auth-feature walkthrough notes for the exit check.

## What I can and can't do in this pass

- **I will** write all of the above, build the sample until `make test`,
  `make lint` and `make check-generated` pass, and run the skills test.
- **I will** do a first Claude Code discovery check (does `.claude/skills/`
  linked to `.agents/skills/` load the skills; does `cursor-agent` find them)
  and record what I see.
- **You run** the 150 scenario runs and the auth exit check, at least for
  Codex: there's no `codex` CLI here, and the spec's point is to measure the
  skills on real agents, not on the agent that wrote them. I can run the Claude
  Code column through `claude -p` if you want, but those runs cost tokens and
  I'd score my own skills, so I'd treat them as a smoke test, not the result.

## Decisions to confirm

1. **SQLite in the sample** instead of Postgres (no Docker here; reproducible
   runs). OK, or do you want Postgres + Docker?
2. **One shared `plain-language.md`** linked by relative path, with copies as
   the fallback if an agent won't follow the link.
3. **`layrgo.yaml` vs today's `.layrgo.json`**: Phase 0 only writes it by hand
   in the sample. Reconciling the two (YAML needs a new CLI dependency, e.g.
   `gopkg.in/yaml.v3`) is a Phase 1 decision; flagged here so it isn't a
   surprise.
4. **Decided question check** (Go frameworks vs oapi-codegen): oapi-codegen v2's
   strict server supports chi, echo, fiber, gin, iris and net/http, so every
   current Layrgo framework qualifies, with one caveat to verify in Phase 1:
   Layrgo pins **Fiber v3**, and oapi-codegen's Fiber target is v2.

## Commits

Small and in order: (1) skills + skills test, (2) sample backend + contract,
(3) sample frontend + generation, (4) eval kit, (5) results doc + this plan
marked approved. No CHANGELOG or README entry: nothing user-facing ships until
Phase 1.
