# Plan: AI-DLC, Milestone 2b (upgrading v1.7 and v1.8 projects)

Status: **authorized 2026-12-10**, for this milestone only · Builds on
[Milestone 1](ai-dlc-m1.md), which has the approved baseline and the migration
map, and [Milestone 2a](ai-dlc-m2a.md)

## Scope

**Goal:** a project made by `layrgo init` in v1.7 or v1.8, with spec-driven
development on, moves to the workflow that `layrgo spec` enforces. Its existing
features keep their history, and nothing is lost.

Included:

- **`layrgo update workflow`**, with `--dry-run`. It refuses to run with
  uncommitted changes, so the upgrade is one Git diff to review or undo.
- **Checks in `layrgo.yaml`**: `go build ./...` and `go test ./...` for
  API-only projects; `make check-generated`, `make lint` and `make test` for
  full-stack ones (not the browser tests, which need a running app). `--check`
  sets others.
- **Each feature gets a `state.yaml`**, following the M1 migration map. Light
  features become Minimal work, standard ones Standard work with one unit that
  covers all their criteria; `tasks.md` stays that unit's checklist. `status`
  and `approved` leave `spec.md`. Done features are completed without check
  results, which `spec check` accepts only for upgraded features. A feature with
  a missing approval date is reported and left as it was.
- **Skills:** `sdd`, `sdd-specify`, `sdd-plan`, `sdd-implement` and
  `sdd-verify` are replaced by `sdd-minimal` and `sdd-standard`. Context skills
  stay. A workflow skill that was edited by hand is kept and reported.
- **`AGENTS.md`** and the files that point to it get the new workflow, as
  `layrgo update agents` writes them, with the same backup.
- **Guided mode** in the new skills, and in `layrgo spec`: in guided projects
  every piece of work waits for a person's approval before it starts.
- Tests on real v1.7.0 and v1.8.0 output, agent scenarios, and docs marked
  experimental.

Excluded: changing what `layrgo init` generates (M4), projects without
`layrgo.yaml`, Comprehensive depth, MCP, and a release.

## Done when

1. A dry run shows exactly what the real run then does, and a second run
   changes nothing.
2. Each old status lands in the right new state, and existing approval dates
   are kept.
3. Features with a missing approval, and skills edited by hand, are reported
   and left alone.
4. Running with uncommitted changes is refused before anything is written.
5. `layrgo spec check` finds no problems right after an upgrade.
6. What `layrgo init` generates is unchanged; the test that pins `--sdd=false`
   output still passes.
7. One real agent continues an upgraded project's unfinished feature to
   completed.

## Decisions

These were agreed with the authorization.

1. **Old approvals are imported.** They keep their dates, the approver is
   recorded as `unrecorded (upgraded)`, and they cover the spec and plan as the
   upgrade leaves them. Removing the status lines changes the files, so asking
   again would block every feature in progress.
2. **Guided mode is included**, so guided projects can be upgraded.
3. **The old "accept the verification" gate goes.** Work completes on passing
   checks, and a person approves before coding. Features that were `verified`
   become active, and need `verify` and `complete`.

## How statuses move

| Status in `spec.md` | Track | New state |
|---|---|---|
| `draft` | any | `draft` |
| `spec-approved` | light | `ready`, the spec approval imported |
| `spec-approved` | standard | `draft`: the plan still needs approving |
| `plan-approved` | standard | `ready`, unit U1 pending |
| `implementing` | any | `active` (U1 active) |
| `verified` | any | `active` (U1 active), to verify and complete |
| `done` | any | `completed` (U1 completed), without check results |

A required approval is the spec's for light work, and the spec's and plan's for
standard work; `done` also needs its verification date. A feature that's
missing one, has an unknown status, or whose criteria can't be read is reported
and left alone, without a `state.yaml`.

For a standard feature whose plan was approved, the upgrade adds a **Units**
section to `plan.md` with one unit, U1, that covers every criterion and points
to `tasks.md`.

## Limits

- `layrgo.yaml` is rewritten in Layrgo's format, so comments added by hand go;
  the diff shows them.
- Risks written in old plans aren't recorded as risks in `state.yaml`. Review
  them; `layrgo spec start <id> --risk <risk>` records one.
- An older Layrgo can't tell that a project was upgraded. Its
  `layrgo update agents` would bring back the old instructions, so use this
  version or newer once a project is upgraded.
