# Upgrading a project's workflow

::: warning Experimental
The commands and file formats can still change.
:::

Projects made by `layrgo init` in v1.8 and v1.9 keep each feature's status in
its `spec.md`, and their agents follow the `sdd` skills. `layrgo update workflow`
moves such a project to the workflow `layrgo spec` keeps, the one used for
[small changes](./small-changes) and [larger work](./larger-work). Features in
progress carry on where they were.

```bash
git status                        # must be clean
layrgo update workflow --dry-run  # what it would do
layrgo update workflow
git diff                          # review it
layrgo spec check
git commit -am "Upgrade the workflow"
```

It runs only when Git has nothing uncommitted, and makes no backup files: the
upgrade is one change you can review, and undo with
`git checkout -- . && git clean -fd`.

## What changes

- **`layrgo.yaml`** says `workflow: tracked`, and lists the checks
  `layrgo done` runs: `make check-generated`, `make lint` and
  `make test` (the browser tests need the app running, so they aren't one).
  `--check "name=command"`, repeated, sets others. You can edit them later.
- **Each feature** gets a `state.yaml`. The `status` and `approved` lines leave
  its `spec.md`; the rest of the spec stays as it was.
- **Skills:** `sdd`, `sdd-specify`, `sdd-plan`, `sdd-implement` and
  `sdd-verify` are replaced by `sdd-minimal` and `sdd-standard`. The stack
  skills, `layrgo-backend` and `layrgo-frontend`, stay.
- **`AGENTS.md`**, `CLAUDE.md`, `GEMINI.md` and
  `.github/copilot-instructions.md` are rewritten to name the new skills, as
  [`layrgo update agents`](./cli/update-agents) does.

Comments you added to `layrgo.yaml` by hand don't survive the rewrite; the
diff shows them.

## Where features land

| Status in `spec.md` | Becomes |
|---|---|
| `draft` | draft |
| `spec-approved`, light track | ready to start |
| `spec-approved`, standard track | draft: the plan still needs approving |
| `plan-approved` | ready to start, with one unit, U1 |
| `implementing` | active |
| `verified` | active, to verify and complete |
| `done` | completed |

Light-track features become small changes; standard-track ones become larger
work. A standard feature whose plan was approved gets a **Units** section in
its `plan.md` with one unit, U1, that covers every criterion; its `tasks.md`
stays as that unit's checklist.

Approval dates are kept. The old files didn't record who approved, so the
approver is `unrecorded (upgraded)`. Completed features have no check results
from before; `layrgo spec check` accepts that for upgraded features only.

Features marked `verified` were waiting for a person to accept the results. Now
checks decide: run `layrgo done <id>`.

## What it leaves alone

- **A feature it can't move**, such as one whose status says it was approved
  but has no approval date, is listed and left as it was. Fix its `spec.md`,
  commit, and run the command again; it moves only what's left.
- **A skill you edited** is listed and left alone. Move your changes into
  `sdd-minimal` or `sdd-standard`, then delete the old one.
- **Risks** written in an old plan aren't recorded as risks. Read them, and
  record any with `layrgo spec start <id> --risk <risk>`.

Running it again changes nothing else.

## Guided mode

Guided projects keep guided mode. The new skills talk to the person in plain
words, and in guided mode every piece of work, small fixes included, waits for
the person's approval before it starts.

## After upgrading

Use this version of Layrgo or a newer one. An older Layrgo can't tell that a
project was upgraded, and its `layrgo update agents` would bring back the old
instructions.

The upgrade doesn't add the pull-request check that new projects get. To add
it, copy `.github/workflows/layrgo.yml` from a project made by `layrgo init`,
or from a repository set up with `layrgo adopt`. A `layrgo.yml` written
before v2.0.0 runs `github.com/samznd/layrgo/cmd/layrgo`, which stays on
v1.9.0; change it to `github.com/samznd/layrgo/v2/cmd/layrgo`.

## Projects it refuses

Projects on the layered layout, or on Gin, Echo, Chi, Iris, Fiber, MySQL or an
ORM, can't be upgraded: `layrgo update workflow` and `layrgo update agents`
stop and say so. Keep using Layrgo v1.9.0 for them:

```bash
go install github.com/samznd/layrgo/cmd/layrgo@v1.9.0
```
