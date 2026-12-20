# M4: a real feature in Layrgo, through its own workflow

Part 4 of the [M4 plan](../specs/ai-dlc-m4.md): one real feature, built with
`layrgo adopt` and `layrgo spec` in Layrgo's own repository. The agent was
Claude Code; the maintainer approved the plan. Written 2026-12-17.

## The setup

- `layrgo adopt` on Layrgo, with three checks: `gofmt`, `go vet` and
  `go test -short ./...`, the same as CI's test job. The longer integration
  tests stayed in CI.
- The generated `.github/workflows/layrgo.yml` was changed by hand to run
  `go run ./cmd/layrgo`, so a pull request that changes `spec check` is
  checked by its own code.
- The constitution gained four of Layrgo's own rules, among them "a change to
  a command, flag or file format updates the docs in the same piece of work".

## The feature

[`001-allow-list-in-config`](../../specs/features/001-allow-list-in-config/):
`layrgo.yaml` gets an `allow` list of globs that `layrgo spec check --base`
leaves out, so a repository no longer edits its CI file to let documentation
change without tracked work. Standard depth, five acceptance criteria, three
units, one recorded risk (`api-contract`), approved before any code.

About 200 lines of code, tests and docs in 3 commits, plus 5 commits of
`state.yaml` and the spec. Every check passed the first time it ran on each
unit.

## What the workflow caught

- **A bug, before it was written.** Writing the plan meant listing everything
  that writes `layrgo.yaml`. `layrgo update workflow` rewrites the file from
  the parsed config, so a new key that `Marshal` didn't write would have been
  silently dropped on upgrade. It became a criterion (AC-4) and a test that
  fails without the fix.
- **A compatibility risk, by being asked for one.** Recording `api-contract`
  led to the plan's note that an older Layrgo ignores unknown keys, so a CI job
  pinned to one would fail pull requests the list allows. The changelog and
  the docs say so.
- **Docs in the same work.** The constitution's rule put the reference page,
  the recipes, the changelog and the generated CI comment into a unit with
  its own criterion, rather than "later".

All three came from writing the spec and plan, not from a command refusing
something. In this run, `layrgo` itself refused only one thing, which follows.

## What got in the way

- **Untracked files block completion.** The maintainer's own `.DS_Store` and
  `.claude/launch.json`, not part of the work and not committed, made every
  check "provisional", so the first unit couldn't complete. The way round it
  was listing them in `.git/info/exclude`. It's correct by the rule (checks on
  committed code), but a developer's machine nearly always has such files.
- **The ceremony.** One feature took 13 `layrgo spec` commands (`new`,
  `approve`, then `start`, `verify` and `complete` per unit, one repeated
  `verify`, and the final `complete`) and 5 commits of state. An agent doesn't
  mind; a developer doing the same by hand would.
- **The write-up needed tracked work of its own.** Writing this file after the
  feature was completed changes the branch, so `spec check --base` would fail
  it. Loosening the rule in `layrgo.yaml` on the same branch fails too,
  because `layrgo.yaml` is itself a changed file. Both are the rule working,
  and both are friction.
- **`adopt` points CI at `@master` when built from source,** which is wrong
  for Layrgo's own repository; it was edited by hand. `layrgo adopt --help`
  doesn't mention that it writes the CI workflow at all.

## What it missed

- **Coverage is all or nothing.** The branch check reported "23 changed files
  were checked by 001-allow-list-in-config/U3". Some of those files were the
  adoption itself, which no piece of work describes. Any one completed piece of
  work covers every file on the branch, so unrelated code can ride along with
  it.
- **Approval is a record, not proof.** The agent ran
  `layrgo spec approve --by "Sam"` after the maintainer said so in chat.
  `layrgo` can't tell who typed it.
- **Test quality was the agent's own discipline.** Each unit's tests were
  checked to fail without the change by temporarily removing it, by hand.
  Nothing in the workflow asks for that or knows it happened.
- **Not every check was a check.** The docs site build, which catches broken
  links, isn't in `layrgo.yaml` (it needs pnpm), so it was run by hand.

## What this suggests

1. Let `verify` ignore untracked files outside the changed paths, or say how
   to exclude them, instead of marking every check provisional.
2. Check coverage per file: each changed file should belong to a piece of
   work's commits, not just to a branch that has one.
3. A shorter path for developers, such as one command that records,
   verifies and completes a small change that's already committed.
4. Count a pull request review as the approval, where there is one.

M5 built all four: untracked files no longer get in the way, each changed
file must belong to completed work, `layrgo done` is the shorter path, and a
pull request review can count as the approval.

## The same feature again, after M5

After M5 was merged, the feature was replayed onto `master` and recorded
again with `layrgo done`, with the same spec, plan and code (conflicts with
M5's own changes resolved by hand).

| | Before M5 | After M5 |
|---|---|---|
| Layrgo commands | 13 | 5: `new`, `approve`, then one `done` per unit |
| Commits of state by hand | 5 | 2: the record, and the approval |
| Untracked files | Blocked completion until excluded | Checks ran in a clean checkout; nothing to exclude |
| Re-running after `done` was stopped part-way | Not tried | `done` picked up where it stopped |

The last `layrgo done` completed U3 and the whole work at once, and
`layrgo spec check --base master` passed on all 61 changed files. The repo's
own commit-msg hook, which strips AI co-author lines, was kept, so these
commits link to the work by the commits that record it rather than by a
`Layrgo-Work:` line.
