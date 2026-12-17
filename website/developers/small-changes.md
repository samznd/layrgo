# Small changes

::: warning Experimental
The commands and file formats can still change.
:::

Projects made by `layrgo init` start with this workflow, and `layrgo adopt`
sets up a Git repository you already have, in any language. After that, your
coding agent records each small change before making it, and
`layrgo spec` keeps track of where it stands, runs your checks, and only lets
it be completed when they pass on committed code.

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
| `CLAUDE.md`, `.claude/skills/` | Only with the `claude` agent. `CLAUDE.md` is created or gains the same section, unless it already imports `AGENTS.md`. The skills are linked |

Nothing you have is overwritten, and running it again changes nothing more.
Other flags are `--name`, `--agents` and `--json`.

## From request to done

Ask your agent for a fix as usual. These are the commands it runs:

```bash
layrgo spec new fix-note-order \
  --problem "The oldest note comes first" \
  --fix "Sort by creation time, newest first" \
  --ac "Listing notes returns the newest one first"
layrgo spec start 1
# the agent changes the code, adds a test, and commits
layrgo spec verify 1
layrgo spec complete 1
```

`layrgo spec status` shows where everything stands and the next step. It reads
only the files, so a new session, or another agent, can pick the work up.

## When you're asked to approve

Most small changes don't stop for approval. These do, before any code is
written:

| Risk | The change touches |
|---|---|
| `logins` | sign-in, passwords, sessions or permissions |
| `payments` | payments or financial data |
| `personal-data` | personal data, contact details included |
| `data-change` | deleting, moving or converting existing data |
| `api-contract` | an API or file format others rely on |
| `dependency` | a new or upgraded dependency or outside service |

The agent decides which risks apply, so check that when it tells you what it
recorded. An approval covers the spec as it is then; changing the spec or
finding another risk needs a new one.

```bash
layrgo spec approve 1 --by "Ana"
layrgo spec approve 1 --by "Ana" --reject --reason "Ask support first"
```

This is a record, not proof: Layrgo can't tell who typed the command. Where
proof matters, use your Git host's pull request reviews.

## What counts as verified

`verify` runs the commands in `layrgo.yaml` and records the result and the
commit. Their output is shown, but not saved, because it could contain secrets.
`complete` refuses when a check:

- failed, couldn't run, or never ran;
- ran with uncommitted changes, which makes its result provisional;
- is out of date, because the code, the spec or its command changed.

Passing checks don't prove that a criterion is met. Whether a test really
covers it is still for you to review.

## The files

Each change has a folder, such as `specs/features/001-fix-note-order/`:

- **`spec.md`**: the problem, the fix, and the acceptance criteria. You can
  edit it.
- **`state.yaml`**: status, risks, approvals, check results and history. Only
  `layrgo spec` should change it. Commit it with your code.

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

With `--base`, it also checks a branch the way a pull request needs: if the
branch changes files since it left the base, a piece of work completed on the
branch must have passed its checks on the branch's current files. Code with no
recorded work, or changed after its work was completed, fails.

```bash
layrgo spec check --base origin/main
layrgo spec check --base origin/main --allow 'docs/**' --allow '*.md'
```

Files under `specs/` never count. `--allow` takes globs of other files that
may change without tracked work. In CI the checkout needs the branch's
history (`fetch-depth: 0` on GitHub); the `layrgo.yml` workflow that `init`
and `adopt` write has it.

Every `spec` command takes `--json`. The ones that change existing work also
take `--revision`, which refuses if the state has changed since you read it.

| Exit code | Meaning |
|---|---|
| 0 | Done |
| 1 | Invalid input, or files that can't be used |
| 2 | Something else changed the state first; look again, then retry |
| 3 | The workflow's rules don't allow it now |
| 4 | A check didn't pass (`verify`), or problems were found (`check`) |
