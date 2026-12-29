# The workflow

Every project made by `layrgo init`, and every repository set up with
`layrgo adopt`, uses the same workflow, with or without an agent. Each step is a
`layrgo` command that refuses what the workflow doesn't allow. An agent runs the
same ones, following the `sdd-minimal` and `sdd-standard`
[skills](./skills-and-agents). [How it works](../guide/how-it-works) explains it
without the commands.

## What the commands enforce

| Rule | Where |
|---|---|
| Larger work, risky work, and everything in guided mode is recorded before code is written | `layrgo spec new`, and `layrgo spec status` says whether code may be written. Small work with no risk can be recorded when it's done, with `layrgo done --new` |
| That work waits for a person | `layrgo done` refuses until `layrgo spec approve` has recorded an approval, or, on GitHub, someone with write access has approved the pull request |
| An approval covers what was approved | Each approval stores a hash of the spec and plan; editing either afterwards voids it |
| Done means the checks passed on committed code | `layrgo done` completes work only when every check in `layrgo.yaml` passed on the current commit, with no uncommitted changes to tracked files |
| Pull requests carry only checked work | `layrgo spec check --base` fails a branch with a changed file that isn't part of work completed on it |
| The record holds together | `layrgo spec check` fails on broken or contradictory state files |

`layrgo spec approve` needs a terminal and a person to confirm, but Layrgo can't
tell who that person is, and a carefully forged `state.yaml` can pass
`layrgo spec check`. Where proof matters, approve in
GitHub pull request reviews, which Layrgo counts, and add branch protection.

## Two depths

- **Minimal**, for a fix or a small change: a short spec (problem, fix,
  acceptance criteria) and the code, completed with one `layrgo done`. It waits
  for approval only when it carries a risk such as logins, payments or personal
  data.
  [Small changes](./small-changes) has the details.
- **Standard**, for work that needs a design or several steps: a spec and a
  plan split into units, approved together before any code, then one unit at a
  time in dependency order. [Larger work](./larger-work) has the details.

## The files

Each piece of work has a folder, `specs/features/<id>/`, such as
`003-order-history`:

| File | What it holds |
|---|---|
| `spec.md` | The problem, the change, and numbered acceptance criteria |
| `plan.md` | Standard depth: the design, risks, and the units with what each covers |
| `state.yaml` | Status, risks, approvals, check results with their commits, and history. Only `layrgo` commands change it; `layrgo done` commits it |

`specs/constitution.md` holds the project's rules, which plans are checked
against.

## In CI

`init` and `adopt` write `.github/workflows/layrgo.yml`. On a pull request it
runs `layrgo spec check --base origin/<base branch>`; on a push it runs
`layrgo spec check`. It installs the Layrgo release that wrote it, so update
the version in the file when you upgrade Layrgo. [Small changes](./small-changes#in-scripts-and-ci)
has the flags and exit codes.

## Guided mode

With `sdd.mode: guided`, the files and the checks are the same. Every piece of
work waits for approval, and the agent explains each step in plain language,
names the risks, and ends with try-it-yourself steps.
[Guided mode](../guide/guided-mode) has the details.
