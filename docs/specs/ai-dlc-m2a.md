# Plan: AI-DLC, Milestone 2a (larger work and recovery)

Status: **authorized 2026-12-07**, for this milestone only · Builds on
[Milestone 1](ai-dlc-m1.md), which has the approved baseline

M2 is split in two. Upgrading rewrites files in people's projects, so the format
it moves them to is proven first. **M2b**, upgrading v1.7 and v1.8 projects,
needs its own authorization.

## Scope

**Goal:** take a feature that needs several dependent steps from request to
verified, in a repository set up with `layrgo adopt`, and recover when
something goes wrong on the way.

Included:

- **Standard depth.** A feature has units of work, each with its own criteria,
  checks and dependencies.
- **Order.** A unit can't start before the units it depends on are completed.
  Missing and circular dependencies are refused. One unit is active at a time.
- **Plan approval.** Standard work always needs its spec and plan approved
  before coding. Changing either needs a new approval.
- **A final check.** The feature completes only when every required check
  passed on the final commit.
- **Recovery.** Cancel work with a reason, reopen a completed unit while its
  feature is open, and clear a lock left by a crash.
- One new skill, `sdd-standard`, installed only by `adopt`; tests, agent
  scenarios and developer docs marked experimental.

Excluded: Comprehensive depth, guided mode, parallel units, changes to `init`
output, upgrading existing projects, MCP, and a release.

## Done when

1. A unit can't start before its dependencies are completed, or while another
   unit is active.
2. A plan is refused if its dependencies are missing or circular, or if it
   leaves an acceptance criterion out.
3. Standard work can't start, and nothing in it can be completed, without an
   approval of the spec and plan as they are now.
4. The feature can't be completed while a unit is open, or on results from an
   earlier commit.
5. Cancelled work can't go on; reopening a unit also reopens the completed
   units that depend on it; a lock that may still be in use isn't cleared.
6. Existing M1 `state.yaml` files keep working, and Minimal work behaves as
   before.
7. One real agent finishes a feature with dependent units, including resuming
   it in a new session.

## How it works

**`plan.md` defines the units**, next to `spec.md`, so a person approves what
the CLI enforces:

```markdown
## Units

### U1: Store the tags

- Criteria: AC-1
- Checks: test

### U2: Filter by tag

- Criteria: AC-1, AC-2
- Depends on: U1
```

- `Criteria` is required. Units can share one, and every criterion in the spec
  needs a unit.
- `Depends on` defaults to none, and `Checks` to every check in `layrgo.yaml`.
- Approving copies the units into `state.yaml`, which holds their status.

**One approval covers the spec, the plan and the recorded risks.**

**Approving a changed plan keeps finished work** where it still applies. A
completed unit is reopened if its criteria (their text included), dependencies
or listed checks changed. A completed unit can't be dropped from the plan before
it's reopened.

**Evidence.** A unit completes on its own checks, like Minimal work. Later
units change the code, so the feature needs the newest result of each check to
be a pass on the final code. If nothing changed after the last unit, its results
count and nothing has to run twice.

**Stopping on a risk.** A risk found on the way blocks the feature. The unit
stays active, so a new session knows which one to go on with after approval.

**Cancelling** is final, like completing. It records why, and leaves the code
alone.

**Locks** are held only while a file is written. `layrgo spec unlock` removes
one once it's at least 10 seconds old.

**The state format stays at version 1.** It only gains optional fields, a depth
and a status, and no release has written it yet. A build from M1 refuses files
that use them.
