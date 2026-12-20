# Plan: AI-DLC, Milestone 4 (one stack, and evidence from real code)

Status: **done 2026-12-20**, after being authorized 2026-12-17 for this milestone only · Replaces the M4 in
[M1's milestone table](ai-dlc-m1.md) ("the lifecycle in generated projects;
Next.js") · Builds on [M3](ai-dlc-m3.md) and v1.9.0

## Why the plan changed

An outside review of v1.9.0 found that:

- what sets Layrgo apart is the checked workflow, not the scaffolding;
- the evidence so far shows that agents follow the steps and keep the
  project's shape, not that the results are better (in the README comparison,
  agents delivered working code 5 times in 5 with and without Layrgo);
- about 130 stack combinations cost more to maintain than they're worth;
- Next.js and MCP should wait until someone needs them.

The stacks are cut now, while the change is cheap; v1.9.0 stays available for
the earlier options. Approvals and check results are
already tied to the spec, plan and commit; the README just doesn't say so.

## Scope

1. **One stack.** `layrgo init` makes only the modular monolith, with or
   without React + Vite, on `net/http`, with PostgreSQL or SQLite and plain
   `database/sql`. Removed: the layered layout, Fiber, Gin, Echo, Chi, Iris,
   MySQL, GORM, XORM and Ent, with their templates, tests and CI jobs.
   Removed with the layered layout: `layrgo add feature` and the `layrgo-api`
   skill, which only work there.
2. **One workflow.** `layrgo init` sets up the workflow `layrgo spec` keeps
   (`sdd-minimal`, `sdd-standard`, `state.yaml`), the one `adopt` already
   uses. The old five `sdd*` skills are no longer installed by any command.
   `layrgo update workflow` and `layrgo update agents` stay for modular-monolith
   projects made by v1.8 and v1.9, and refuse layered ones, pointing to v1.9.0.
3. **A CI check that the workflow was followed.** A pull request whose code
   changes don't belong to a completed change fails. `adopt` and `init` add it
   to the project's CI.
4. **Real use.** One real feature built with `layrgo adopt` in each of two
   repositories: Layrgo itself (Go) and the maintainer's portfolio site (not
   Go). Each gets a short write-up: what the workflow caught, what it missed,
   and what got in the way.
5. **A comparison.** The same small change made by an agent three ways: no
   help, `AGENTS.md` only, and Layrgo. Three runs each, recording corrections
   the reviewer had to make, regressions, time and tokens. "Caught a real
   problem" is recorded as notes, not a score.
6. **The README and website** lead with the workflow and what it enforces, and
   publish the results of 4 and 5, good or bad.

Excluded: Next.js, MCP, new stacks, Comprehensive depth, operations (M5), and
a release (each release is authorized on its own).

## Done when

1. `layrgo init` offers only the stack in 1, and the removed code, templates,
   tests and CI jobs are gone. CI is green.
2. `layrgo init` and `layrgo adopt` set up the same workflow and skills.
3. The CI check fails a pull request with untracked code changes, and passes one
   whose changes are part of a completed change, in a test repository.
4. Both real features are completed through `layrgo spec`, with write-ups.
5. The comparison has 3 scored runs per setup, published as they came out.
6. The README and website match what the code does.

## Decisions

Agreed in discussion on 2026-12-17:

1. **The stack:** modular monolith; `net/http`; PostgreSQL and SQLite;
   `database/sql`; React + Vite optional.
2. **Dropped:** the layered layout and MySQL, with the other frameworks and the
   ORMs. Git history keeps them, and a stack can come back if someone asks.

3a. **Old layered projects** (decided 2026-12-17): the update commands refuse
    them rather than keep the layered templates alive.

Still open:

3. **Version:** removing flags is a breaking change. A `v2` tag would change the
   install path to `.../v2`, so the proposal is to stay on v1 and say so plainly
   in the changelog.
4. **Agents for the comparison:** Cursor by hand, as in M3, unless Claude Code
   has credit, which would let `run.sh` run it unattended and keep transcripts.
5. **Order:** 1 and 2 first, since they shrink everything after them; then 3;
   then 4 and 5, which need the maintainer's time; 6 last.
