---
name: sdd-standard
description: Takes a feature or a larger change from request to verified, split into dependent units of work, with a plan a person approves and the state kept by the layrgo CLI. Use in this repository for work that needs several steps or a design decision, and to find out where such work stands or pick it back up in a new session.
---

# sdd-standard: a larger change, unit by unit

The `layrgo` command keeps the state, runs the checks and decides what's
allowed. You do the thinking, the plan and the code.

- **Never edit `state.yaml` yourself.** If `layrgo` is missing, or says it's too
  old, or has no `spec new --depth` flag, stop and ask the person to install or
  upgrade it (https://github.com/samznd/layrgo).
- When a command refuses, it says why. Deal with the reason; don't work around
  it.
- **No code before a person approves the spec and plan.**
- **Guided mode:** if `layrgo.yaml` says `mode: guided`, the person isn't a
  software developer. Follow [plain-language.md](references/plain-language.md)
  whenever you talk to them, and show the plan as a plain summary of its units.

## 1. See where things stand

```bash
layrgo spec status          # everything
layrgo spec status <id>     # one piece of work, its units and its next step
```

If the request matches work that isn't completed or cancelled, read its
`spec.md` and `plan.md`, tell the person where it stands, and carry on from its
**next step**. If that work is `minimal`, use the `sdd-minimal` skill.

For a new request that's one contained behaviour in a few files, use
`sdd-minimal` too. Otherwise go on here.

## 2. Record what's wanted

Read `specs/constitution.md` and the code involved. If the request leaves open
something a product owner would decide, ask; don't invent a rule.

```bash
layrgo spec new note-tags --depth standard \
  --title "Tag notes and filter by tag" \
  --problem "Notes can't be grouped, so long lists are hard to use." \
  --fix "Notes have tags, and the list can be filtered by one." \
  --ac "A note saved with tags has them when it's read again" \
  --ac "Filtering by a tag returns only the notes that have it"
```

Each `--ac` is something a person or a test can check from outside.

The command writes `spec.md`. Before asking for approval, add to it by hand what
the flags don't cover: what's left out on purpose, and anything the constitution
wants in a spec, such as who may use a new endpoint.

Add `--risk` for each of these the work touches. When in doubt, add it:

| Risk | The change touches |
|---|---|
| `logins` | sign-in, passwords, sessions or permissions |
| `payments` | payments or financial data |
| `personal-data` | personal data, contact details included |
| `data-change` | deleting, moving or converting existing data |
| `api-contract` | an API or file format others rely on |
| `dependency` | a new or upgraded dependency or outside service |

## 3. Write the plan

Write `specs/features/<id>/plan.md` from [plan.md](references/plan.md). `layrgo`
reads its **Units** section, so keep that format. A change to an API contract goes
in the plan too; leave the contract file alone until the plan is approved.

A good unit:

- is one focused change with its tests, which can be reviewed on its own;
- leaves the repository working, with its checks passing;
- depends only on units it really needs.

Run `layrgo spec status <id>`. If the next step is still `plan`, it says what's
wrong with the file.

## 4. Stop for approval

Show the person the criteria, the design, the units in order, and the risks.
Ask them to approve, and **stop**. Approving is theirs to do, at their own
terminal:

```bash
layrgo spec approve <id>
```

It shows them the work and asks them to confirm. You can't run it for them:
without a terminal it refuses. When they say it's approved, check with
`layrgo spec status <id>`. If they say no, change the spec or plan, and ask
again.

On GitHub, they can approve the pull request instead, once the spec and plan
are pushed: `layrgo spec approve <id> --from-review` records an approving
review by someone who can write to the repository, of the spec and plan as
they are. With `approval: review` in `layrgo.yaml`, that's the only way.

## 5. Do one unit at a time

Completing a unit needs its checks to have passed on **committed** code. If the
person hasn't already said you may commit, ask once before the first unit. If the
approved spec and plan aren't committed yet, commit them first.

For each unit that `status` gives as the next step: change the code, with
tests that fail without it, commit, then:

```bash
layrgo done <id> <unit>
```

It runs the unit's checks on the commit, completes the unit if they pass, and
commits the record. After the last unit it completes the whole work too.

If more than one piece of work is in progress, end each commit message with a
line naming the work it's part of, `Layrgo-Work: <id>`. With only one, the Git
hook adds it.

Keep to the unit: no work from later units, no unrelated clean-up. If a check
fails, fix the cause, commit, and run it again.

Checks passing isn't the whole answer. Make sure a test really covers the unit's
part of each criterion. If the project has tests that `layrgo.yaml` doesn't run,
such as end-to-end tests, and the unit changes what they cover, run them before
`layrgo done`, and say in your report that you did.

## 6. When something changes

- **You find a new risk:** run `layrgo spec start <id> --risk <risk>`. It stops
  the work until a person approves. Then carry on with the same unit.
- **The spec or plan turns out wrong:** stop coding, correct the file, show the
  person what changed, and ask for a new approval. Completed units whose
  criteria, dependencies or checks changed are reopened.
- **A completed unit isn't right:** run
  `layrgo spec reopen <id> <unit> --reason "<why>"`. Units built on it are
  reopened too.
- **The person doesn't want the work any more:** once they've said so, run
  `layrgo spec cancel <id> --reason "<why>"`. It's final, and leaves the code
  alone; ask what to do with the code.
- **A command keeps saying that another one is changing the work:** run
  `layrgo spec unlock <id>`.

## 7. Complete the whole

The last `layrgo done` completes the whole work. Before running it, read each
criterion in `spec.md` once more and make sure the finished code meets it,
across the units. If `layrgo spec status <id>` still shows the work active
with every unit completed, run `layrgo done <id>`.

## 8. Report

Tell the person what changed, how each criterion was checked, and the status as
`layrgo spec status <id>` gives it. If it isn't completed, say which units are
left, what comes next and whose step it is.
