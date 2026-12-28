# Small changes

Projects made by `layrgo init` start with this workflow, and `layrgo adopt`
sets up a Git repository you already have, in any language. After that, each
small change gets a record, whether you make it or your coding agent does:
commit the code and run `layrgo done`. It runs your checks on the commit and
only completes the work when they pass.

This page is about **small, contained changes**. For features and other work in
several steps, see [Larger work](./larger-work). Projects made by v1.8 or
v1.9 move to it with [`layrgo update workflow`](./upgrading).

## Set up a repository

From the repository's root, say which commands prove that a change works:

```bash
layrgo adopt --check "lint=npm run lint" --check "test=npm test" --dry-run
layrgo adopt --check "lint=npm run lint" --check "test=npm test"
```

| Path | What happens |
|---|---|
| `layrgo.yaml` | Created, with your checks. Edit it to change them |
| `specs/constitution.md` | Created, unless you have one. Your team's rules go here |
| `.agents/skills/` | Created: the skills that agents follow, `sdd-minimal` for small changes and `sdd-standard` for larger work |
| `AGENTS.md` | Created, or a marked section is added at the end |
| `.github/workflows/layrgo.yml` | Created, unless you have one: runs `layrgo spec check` on every pull request |
| `.git/hooks/commit-msg` | Added, unless you have one: ends each commit message with the work in progress. Not committed; other clones add it with `layrgo spec hook`. Skip it with `--no-hook` |
| `CLAUDE.md`, `.claude/skills/` | Only with the `claude` agent. `CLAUDE.md` is created or gains the same section, unless it already imports `AGENTS.md`. The skills are linked |

Nothing you have is overwritten, and running it again changes nothing more.

Then it runs each check once and says whether it passed, failed or couldn't
run. A check that fails here would stop every piece of work, so fix it, or
change it in `layrgo.yaml`, before you start. Skip this with `--no-try`, for
example when the tests take long. Other flags are `--name`, `--agents` and
`--json`.

## From request to done

Make the change and a test for it, and commit. Then:

```bash
layrgo done --new fix-note-order \
  --problem "The oldest note comes first" \
  --fix "Sort by creation time, newest first" \
  --ac "Listing notes returns the newest one first"
```

That records the change, runs the checks in `layrgo.yaml` on the commit,
completes it, and commits its record in one commit
(`layrgo: 001-fix-note-order completed`). If a check fails, it shows the
output, completes nothing and commits nothing: the record waits, uncommitted,
in `specs/features/`. Fix the code, commit, and run `layrgo done` again,
without the description this time.

At a terminal, plain `layrgo done` asks for what it needs: a short name, what
was wrong, what changed, and how someone will check it works. With `--json`,
with any of the describing flags, or when nothing is at a terminal, it never
asks, so agents and scripts get the same answer every time.

If you work with an agent, it runs the same command, following the `sdd-minimal`
skill. `layrgo spec status` shows where everything stands and the next step. It
reads only the files, so a new session, or another agent, can pick the work
up.

## When you're asked to approve

Most small changes don't stop for approval. These do, before any code is
written, so they're recorded first with `layrgo spec new`, which takes the
same flags as `layrgo done --new`, plus `--risk`:

| Risk | The change touches |
|---|---|
| `logins` | sign-in, passwords, sessions or permissions |
| `payments` | payments or financial data |
| `personal-data` | personal data, contact details included |
| `data-change` | deleting, moving or converting existing data |
| `api-contract` | an API or file format others rely on |
| `dependency` | a new or upgraded dependency or outside service |

Whoever records the change decides which risks apply. If that was your agent,
check them when it tells you what it recorded. An approval covers the spec as
it is then; changing the spec or finding another risk needs a new one.

Approving is a person's decision, so it happens at a terminal. When the code
is committed, run `layrgo done` yourself: it shows the work and its risks,
asks whether to approve it as you, and goes on to check and complete it. To
approve before the code is written, run:

```bash
layrgo spec approve 1
layrgo spec approve 1 --reject --reason "Ask support first"
```

Both ask you to confirm, with your name from Git (`--by` gives another).
Without a terminal they refuse, so a coding agent can't approve its own
work: it stops and asks you.

On GitHub, a pull request review is proof of who approved. Push the recorded
spec, and once someone with write access approves the pull request,
`layrgo done` counts their review as the approval, through the `gh` command.
It counts the reviewer's latest decision, and only for the spec as they
reviewed it. When a review doesn't count, `layrgo done` says why.
`layrgo spec approve 1 --from-review` records it without completing
anything.

A team can make the review the only way: with
[`approval: review`](./layrgo-yaml) in `layrgo.yaml`, approving at a terminal
is refused, and `layrgo spec check --base` fails a pull request with risky
or larger work that wasn't approved by a review.

## What counts as verified

`layrgo done` runs the commands in `layrgo.yaml` and records each result and
the commit. Their output is shown, but not saved, because it could contain
secrets. It refuses to go on while tracked files have uncommitted changes,
and it doesn't complete the work when a check:

- failed, or couldn't run;
- is out of date, because the code, the spec or its command changed.

A check that already passed on the same commit isn't run again.

Untracked files, such as `.DS_Store` or notes of your own, don't get in the
way. When there are any, the checks run in a clean temporary checkout of the
commit, so a new file you forgot to `git add` can't make a check pass. If a
fresh checkout is too slow for your project, set
[`untracked: ignore`](./layrgo-yaml) in `layrgo.yaml` to run them in place.

In a project made by `layrgo init`, those are the generated-code check, lint and
the tests, but not the browser tests, which are slower: run `make e2e`, or
`make check` for everything, when a change affects what people click. To have
`layrgo done` run them every time, add a check to `layrgo.yaml` with
`run: make e2e`.

Passing checks don't prove that a criterion is met. Whether a test really
covers it is still for you to review.

`layrgo spec start`, `verify` and `complete` take the same steps one at a
time, for scripts that want them.

## The files

Each change has a folder, such as `specs/features/001-fix-note-order/`:

- **`spec.md`**: the problem, the fix, and the acceptance criteria. You can
  edit it.
- **`state.yaml`**: status, risks, approvals, check results and history. Only
  `layrgo` commands should change it. `layrgo done` commits it for you, with
  `spec.md`, when the work is completed. Until then, changes under
  `specs/features/` don't count as uncommitted code.

| Status | Meaning |
|---|---|
| `draft` | Waiting for an approval |
| `ready` | Can be started |
| `active` | Being worked on |
| `blocked` | Was active, and now needs an approval |
| `completed` | Done. Further changes are a new piece of work |
| `cancelled` | Ended without being finished, with the reason in its history |

To end work you don't want any more, run
`layrgo spec cancel 1 --reason "Not needed"`. It leaves the code alone.

## In scripts and CI

`layrgo spec check` finds state files that are broken or contradict their spec,
such as work marked completed without a passing check. It can't detect a
carefully forged file.

With `--base`, it also checks a branch the way a pull request needs, if the
branch changes files since it left the base:

- a piece of work completed on the branch passed its checks on the branch's
  current files;
- each changed file is part of work completed on the branch.

A commit is part of the work its `Layrgo-Work: <id>` line names. The hook
`adopt` installs adds that line when one piece of work is in progress;
`layrgo spec hook` adds the hook in another clone, and run again it updates
a hook from an older Layrgo. The hook only adds a work id: if the `layrgo`
on your PATH is too old to say which work is in progress, the message stays
as you wrote it. A commit without the line
is part of the work that the next `layrgo done` records or completes. So a
file changed after the last `layrgo done`, or only for work that isn't
completed, fails the check, and the message names it.

The commit that adds `layrgo.yaml`, when you adopt Layrgo on the branch, sets
Layrgo up and isn't part of any work. Its files don't count as changes, unless
a later commit changes them again.

The hook can't tell what a commit is for: an unrelated fix committed while
other work is in progress counts as part of it. Make it a change of its own.

```bash
layrgo spec check --base origin/main
layrgo spec check --base origin/main --allow 'build/**'
```

Files under `specs/` never count. List other files that may change without
tracked work under [`allow` in `layrgo.yaml`](./layrgo-yaml#allow), such as
`"docs/**"`; `--allow` adds globs for one run. In CI the checkout needs the branch's
history (`fetch-depth: 0` on GitHub); the `layrgo.yml` workflow that `init`
and `adopt` write has it. That workflow skips Dependabot's dependency updates:
a person reviews and merges them, and the project's other checks still run.

`layrgo done` and every `spec` command take `--json`. The ones that change
existing work also take `--revision`, which refuses if the state has changed since you read it.

| Exit code | Meaning |
|---|---|
| 0 | Done |
| 1 | Invalid input, or files that can't be used |
| 2 | Something else changed the state first; look again, then retry |
| 3 | The workflow's rules don't allow it now, such as uncommitted code or a missing approval |
| 4 | A check didn't pass (`done`, `verify`), or problems were found (`check`) |
