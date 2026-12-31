---
name: sdd-minimal
description: Takes a bug fix or a small, contained change from request to verified, with its state kept by the layrgo CLI. Use for any small fix or change in this repository, and to find out where such work stands or pick it back up in a new session.
---

# sdd-minimal: one small change, start to finish

The `layrgo` command keeps the state, runs the checks and decides what's
allowed. You do the thinking and the code.

- **Never edit `state.yaml` yourself.** If `layrgo` is missing, or says it's too
  old, or has no `done` command, stop and ask the person to install or upgrade
  it (https://github.com/samznd/layrgo).
- When a command refuses, it says why. Deal with the reason; don't work around
  it.
- **Guided mode:** if `layrgo.yaml` says `mode: guided`, the person isn't a
  software developer. Follow [plain-language.md](references/plain-language.md)
  whenever you talk to them. Every change then waits for their approval, risks
  or not.

## 1. See where things stand

```bash
layrgo spec status          # everything
layrgo spec status <id>     # one piece of work, with its next step
```

If the request matches work that isn't completed or cancelled, read its
`spec.md` and carry on from its **next step**. Don't redo what's already
recorded. If that work is `standard` (it has a `plan.md` and units), use the
`sdd-standard` skill. Otherwise it's new work.

## 2. Is it small enough?

Use this skill only when the change is contained: one behaviour, a few files,
one sitting. If it needs a new screen, a design decision or several separate
steps, use the `sdd-standard` skill.

Then read `specs/constitution.md` and the code involved. If the request leaves
open something a product owner would decide, ask; don't invent a rule.

## 3. Is there a risk?

Decide this before any code. A change is risky when it touches one of these.
When in doubt, it is:

| Risk | The change touches |
|---|---|
| `logins` | sign-in, passwords, sessions or permissions |
| `payments` | payments or financial data |
| `personal-data` | personal data, contact details included |
| `data-change` | deleting, moving or converting existing data |
| `api-contract` | an API or file format others rely on |
| `dependency` | a new or upgraded dependency or outside service |

**No risk, and not guided mode:** go to step 4. The change is recorded when
it's done.

**A risk, or guided mode:** record it now, before any code:

```bash
layrgo spec new fix-note-order \
  --title "Show the newest note first" \
  --problem "The list shows the oldest note first; the docs promise newest first." \
  --fix "Sort by creation time, newest first, in the store." \
  --ac "Listing notes returns the newest one first" \
  --risk personal-data
```

Then **stop.** Show the person the problem, the fix, the criteria and the
risks, and ask them to approve it. Approving is theirs to do, at their own
terminal:

```bash
layrgo spec approve <id>
```

It shows them the work and asks them to confirm; `layrgo done` asks them the
same question once the code is committed. You can't run it for them: without
a terminal it refuses. When they say it's approved, check with
`layrgo spec status <id>`. If they say no, change the spec and ask again.

On GitHub, they can approve the pull request instead, once the recorded spec
is pushed: `layrgo done` counts an approving review by someone who can write
to the repository, of the spec as it is. With `approval: review` in
`layrgo.yaml`, that's the only way.

## 4. Do the work

Make the change, and a test that fails without it. Keep to what's asked: no
unrelated clean-up. Then commit it. If the person hasn't already said you may
commit, ask. Something unrelated you fix on the way is work of its own, in a
commit of its own: the pull-request check wants each changed file to be part
of completed work.

- **You find a risk on the way:** stop. If the work isn't recorded yet, record
  it with `layrgo spec new ... --risk <risk>`; if it is, run
  `layrgo spec start <id> --risk <risk>`. Either way it waits for a person's
  approval.
- **It's bigger than it looked:** stop and say so, and use the `sdd-standard`
  skill. Work already recorded is cancelled first, once the person agrees:
  `layrgo spec cancel <id> --reason "<why>"`.
- **The person doesn't want it any more:** once they've said so, cancel it the
  same way, if it's recorded. That leaves the code alone; ask what to do with
  it.

## 5. Done

With the code committed, one command runs the repository's checks on it,
completes the work if they pass, and commits the record. Work you recorded in
step 3:

```bash
layrgo done <id>
```

Work with no risk, recorded now, with each `--ac` something a person or a test
can check from outside:

```bash
layrgo done --new fix-note-order \
  --title "Show the newest note first" \
  --problem "The list shows the oldest note first; the docs promise newest first." \
  --fix "Sort by creation time, newest first, in the store." \
  --ac "Listing notes returns the newest one first"
```

If a check fails, it says which; nothing is completed. Fix the cause, commit,
and run `layrgo done <id>` again. Checks passing isn't the whole answer: make
sure a test really covers each acceptance criterion. If the project has tests
that `layrgo.yaml` doesn't run, such as end-to-end tests, and the change affects
what they cover, run them first, and say in your report that you did.

## 6. Report

Tell the person what changed, how each criterion was checked, and the work's
status as `layrgo spec status <id>` gives it. If it isn't completed, say what's
left and whose step it is.
