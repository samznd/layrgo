# Plan: AI-DLC, Milestone 1 (one small change, end to end)

Status: **authorized 2026-12-07**, for this milestone only · Source: *Layrgo
AI-DLC Architecture Plan v1.0*, with the amendments below (architecture
approved 2026-12-06)

Milestones are M0–M6, so they can't be confused with the earlier full-stack
Phases 0–5. Each later milestone needs its own authorization.

## The approved baseline

| Decision | Baseline |
|---|---|
| Lifecycle | Inception → Construction → Operations, with stages used as needed |
| Depth | Minimal, Standard, Comprehensive. Minimal keeps a short record |
| Work | The Unit of Work is the main concept; "Bolt" is deferred |
| Files | Keep `layrgo.yaml` and `specs/`. Each feature folder gets a `state.yaml`, the only source of its status |
| Concurrency | One active writer per feature |
| Approvals | Risk-based. Guided mode always asks before coding; other projects can choose to. Records don't claim to prove that a person approved; use pull request reviews where that matters |
| Core | One shared core. The CLI is required to change state and complete work, never to build or run the app |
| Evidence | Completion needs checks run on a clean commit; results from uncommitted work are provisional |
| Skills | Evolve the `sdd*` skills and keep guided mode; add a skill only when a milestone needs one |
| OpenAPI | Written directly, not generated from Go code |
| MCP | A thin adapter, once the core is stable |
| Operations | Release readiness and feedback; no autonomous deployment |

| Milestone | Focus |
|---|---|
| M0 | Assessment, state format, migration map (done) |
| **M1** | **One small change from request to verified, resumable in a new session** |
| M2 | Dependencies, evidence and recovery; upgrading v1.7 and v1.8 projects |
| M3 | Skills evaluated in Codex, Claude Code and Cursor |
| M4 | The lifecycle in generated projects; Next.js |
| M5 | Operations foundation; product handbook |
| M6 | MCP |

Separate repositories and microservices are deferred with no date.

## M1 scope

**Goal:** take one small, low-risk fix in an existing Git repository from
request to verified, and have a new agent session read the result correctly.

Included:

- `layrgo adopt` sets up an existing repository, with `--dry-run`. It never
  overwrites a file, and only adds a marked section to an existing `AGENTS.md`
  or `CLAUDE.md`.
- `layrgo.yaml` gains a list of checks, and needs no Go stack in an adopted
  repository.
- `layrgo spec new`, `status`, `approve`, `start`, `verify`, `complete` and
  `check`, with JSON output.
- `internal/workflow`, the core package with the rules: atomic writes and
  stale-update detection.
- One new skill, `sdd-minimal`, installed only by `adopt`. The existing skills
  stay untouched, because editing them changes what `init` installs.
- Tests, two agent scenarios (a small fix; resuming in a new session) and
  developer docs marked experimental.

Excluded: Standard and Comprehensive depth, guided mode in adopted
repositories, several units of work per feature, migration, any change to
`init` output, MCP, public roadmap corrections, and a release.

## Done when

1. `adopt` leaves existing content intact, and running it twice changes
   nothing more.
2. Invalid state changes and stale updates are refused, with a clear reason.
3. Work with a recorded risk can't start without a recorded approval.
4. Completion is refused if a required check failed, never ran, is out of date
   or ran on uncommitted code.
5. A new session can report the status and next step from the files alone.
6. The full path passes in an automated test and in at least one real agent.
7. Existing tests still pass, including the one that pins `--sdd=false` output.

## How the rules work

- **The CLI runs the checks**, so a result is never an agent's claim. Commands
  come only from `layrgo.yaml`.
- **Check output isn't saved**: it could contain secrets.
- **Evidence goes out of date** when the code, the spec or the check's command
  changes. Changes to `state.yaml` files don't count, or recording evidence
  would invalidate it.
- **An approval covers one version of the spec and its recorded risks.**
  Changing the spec or finding a new risk needs a new approval.
- **Limits.** Passing checks don't prove a criterion is met; whether a test
  covers `AC-1` is a judgement for review. `state.yaml` is a text file, so it
  can be edited by hand: `layrgo spec check` finds inconsistent edits, not
  carefully forged ones.

## Migration map (M2, not built here)

| Status in `spec.md` | New state |
|---|---|
| `draft` | `draft` |
| `spec-approved`, light track | `ready` |
| `spec-approved`, standard track | `draft`, spec approved, plan approval pending |
| `plan-approved` | `ready` |
| `implementing` | `active` |
| `verified` | `active`, work finished, acceptance pending |
| `done` | `completed` |

`tasks.md` stays as a checklist inside one unit of work. Old approval dates are
kept, with the approver marked "unrecorded". `verification.md` is linked as
older evidence. A feature missing a required approval date is reported, not
migrated. Until then, `layrgo spec` refuses projects made by `layrgo init`, so
a feature never has its status in two places.
