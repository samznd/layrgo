# Plan: AI-DLC, Milestone 5 (fewer steps, for developers and agents)

Status: **authorized 2026-12-18**, for this milestone only, with the recommended answer to each decision · Takes the M5 slot in
[M1's milestone table](ai-dlc-m1.md); operations and the product handbook
move later · Builds on [M4](ai-dlc-m4.md), whose parts 4–6 are paused

## Why

Layrgo should fit a developer working alone, an agent, and the two together.
Today it fits agents. Building one real feature in Layrgo itself
([write-up](../sdd/m4-layrgo-feature.md)) showed why:

- A small fix takes 4 `layrgo spec` commands and 2 extra commits; a feature
  in three units took 13 commands and 5 commits of state.
- `start` and the separate `verify` and `complete` exist so the tool can
  check the order. The person has to drive each one by hand.
- Untracked local files, such as `.DS_Store`, block completion.
- The pull-request check accepts every changed file once any one piece of
  work on the branch is completed.
- Approving means typing `layrgo spec approve`, while developers already
  approve work in pull request reviews.

The rules stay: work is recorded, risky and larger work waits for a person,
and nothing is done until checks pass on committed code. What changes is how
many steps it takes to follow them.

## Scope

1. **`layrgo done`.** One command after the code is committed. It runs the
   checks on the committed code, completes the work if they pass, and commits
   its own `state.yaml` change (only that file, with a plain message), so
   nobody commits state by hand. If a check fails it shows why and completes
   nothing.
   - **Small work:** `layrgo done` with the title, problem, fix and criteria
     records it too, when it carries no risk. Work with a risk is still
     recorded first, with `layrgo spec new`, and waits for approval.
   - **Larger work:** `layrgo done <id>` completes the next unit whose
     dependencies are done, and completes the whole after the last one,
     without running the checks again on the same commit.
2. **No `start` step.** `done` starts what it completes. `start` keeps
   working, for scripts and for adding a risk mid-way, but nothing requires
   it.
3. **Questions at a terminal.** At a terminal, `layrgo done` and
   `layrgo spec new` ask for anything missing, in plain words ("How will
   someone check this works?"). With `--json`, flags, or no terminal, they
   never ask, so agents and CI behave as today.
4. **Local files don't block.** `done` and `verify` stop treating untracked
   files as uncommitted code (see decision 1).
5. **Commits tied to work.** A commit message line `Layrgo-Work: <id>` ties a
   commit to a piece of work. A git hook that `init` and `adopt` install adds
   it when exactly one piece of work is in progress on the branch. The
   pull-request check then requires each changed file to be touched by a
   commit of completed work, or to be allowed, instead of accepting the whole
   branch once one piece is done.
6. **Approval from the pull request.** On GitHub, the pull-request check
   counts an approving review by someone with write access as the approval of
   the work in that pull request. `layrgo spec approve` stays for everything
   else.
7. **Skills and docs.** `sdd-minimal` and `sdd-standard` use `done`; the
   README, the site and the changelog lead with the shorter loop, for a
   developer first and an agent second.

Excluded: new stacks, MCP, Next.js, operations, and a release. Existing
commands and files keep working; nothing here removes a command or changes
`state.yaml` in a way an older Layrgo can't read.

## The loops it aims for

| Work | Today | After |
|---|---|---|
| Small fix | `new`, `start`, `verify`, `complete`, 2 commits | commit, then `layrgo done` |
| Small risky fix | `new`, approval, `start`, `verify`, `complete`, 2 commits | `new`, approval on the PR or with `approve`, commit, `done` |
| Feature in 3 units | 13 commands, 5 commits | `new` and the plan, approval, then `done` after each unit: 5 commands |

## Order

Each part is useful on its own and lands in its own pull request:

1. `done` and no `start` (1, 2), with the skills updated (part of 7).
2. Local files (4).
3. Questions at a terminal (3).
4. Commits tied to work (5).
5. Approval from the pull request (6).
6. The README, the site and the changelog (the rest of 7).

## Done when

1. A small fix with no risk is completed with one command after its commit,
   and a three-unit feature with at most five, in a test repository and in
   the skills.
2. The existing commands, flags and files still work; the current tests pass
   unchanged.
3. Untracked local files don't stop `done`, and code that only exists in an
   untracked file can't make a check pass.
4. The pull-request check fails a branch with a changed file that no
   completed work's commits touched, in a test repository.
5. On GitHub, an approving review lets risky work in that pull request
   complete, and a review from someone without write access doesn't.
6. The maintainer builds one small change by hand, without an agent, and one
   with an agent, and records the steps each took.
7. The README and the site describe the developer's loop and the agent's as
   the same commands.

## Decisions to make

1. **Untracked files.** (a) Run the checks in a clean temporary checkout of
   the commit, so only committed code counts; it's exact, but slower, and a
   project needing installed packages (such as `node_modules`) has to set them
   up there. (b) Ignore untracked files; it's fast, but a new file someone
   forgot to commit could make a check pass. **Recommended: (a)**, with (b)
   as an option in `layrgo.yaml` for projects where (a) is too slow.
2. **Recording small work at the end.** `done` recording no-risk small work
   after the code relaxes "recorded before code is written" for that case
   only. **Recommended: yes**; risky and larger work still has to be recorded
   first.
3. **The commit line's name.** `Layrgo-Work:` is explicit; `Work:` is
   shorter but more likely to clash. **Recommended: `Layrgo-Work:`.**
4. **A git hook.** Installing a hook touches `.git/hooks`, which isn't
   committed. It's optional: without it, the line can be written by hand, or
   `layrgo done` can name the commits it covers. **Recommended: install it,
   with a way to skip it.**
5. **M4's remaining parts.** Finish this first, then resume M4 parts 4–6, so
   the portfolio feature and the comparison measure the shorter workflow.
   **Recommended: yes.**
