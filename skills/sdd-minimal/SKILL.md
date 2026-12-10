---
name: sdd-minimal
description: Takes a bug fix or a small, contained change from request to verified, with its state kept by the layrgo CLI. Use for any small fix or change in this repository, and to find out where such work stands or pick it back up in a new session.
---

# sdd-minimal: one small change, start to finish

The `layrgo` command keeps the state, runs the checks and decides what's
allowed. You do the thinking and the code.

- **Never edit `state.yaml` yourself.** If `layrgo` is missing, or says it's too
  old, or has no `spec` command, stop and ask the person to install or upgrade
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

## 3. Record it, before any code

```bash
layrgo spec new fix-note-order \
  --title "Show the newest note first" \
  --problem "The list shows the oldest note first; the docs promise newest first." \
  --fix "Sort by creation time, newest first, in the store." \
  --ac "Listing notes returns the newest one first"
```

Each `--ac` is something a person or a test can check from outside.

Add `--risk` for each of these the change touches. When in doubt, add it:

| Risk | The change touches |
|---|---|
| `logins` | sign-in, passwords, sessions or permissions |
| `payments` | payments or financial data |
| `personal-data` | personal data, contact details included |
| `data-change` | deleting, moving or converting existing data |
| `api-contract` | an API or file format others rely on |
| `dependency` | a new or upgraded dependency or outside service |

**With a risk, stop.** Show the person the problem, the fix, the criteria and
the risks, and ask for their approval. Only after they clearly say yes, record
it with the name they go by:

```bash
layrgo spec approve <id> --by "<their name>"
```

Never approve on their behalf. Silence or a question isn't approval. If they
say no, record that with `--reject --reason "<why>"`.

Without a risk, tell the person in one or two sentences what you recorded, and
go on. In guided mode, ask for their approval as above even without a risk;
`layrgo spec status <id>` says when it's needed.

## 4. Do the work

```bash
layrgo spec start <id>
```

Make the change, and a test that fails without it. Keep to what's recorded:
no unrelated clean-up.

- **You find a new risk:** run `layrgo spec start <id> --risk <risk>`. It stops
  the work until a person approves.
- **The record turns out wrong:** correct `spec.md` and tell the person. If the
  work has risks, the changed spec needs a new approval.
- **It's bigger than it looked:** stop and say so. If the person agrees, cancel
  it with `layrgo spec cancel <id> --reason "<why>"` and record it again with
  the `sdd-standard` skill.
- **The person doesn't want it any more:** once they've said so, cancel it the
  same way. That leaves the code alone; ask what to do with it.

## 5. Verify and complete

```bash
layrgo spec verify <id>
```

This runs the repository's checks and records the results. If one fails, fix
the cause and run it again. Checks passing isn't the whole answer: make sure a
test really covers each acceptance criterion.

Completing needs the checks to have passed on **committed** code. If the person
hasn't already said you may commit, ask. Commit the change together with its
`specs/features/<id>/` folder, then:

```bash
layrgo spec verify <id>     # again, now on the commit
layrgo spec complete <id>
```

Both update `state.yaml`, so commit that file once more at the end. That commit
doesn't put the results out of date.

## 6. Report

Tell the person what changed, how each criterion was checked, and the work's
status as `layrgo spec status <id>` gives it. If it isn't completed, say what's
left and whose step it is.
