# Larger work

Some work is too big for [one small change](./small-changes): it needs a design
decision, or several steps that build on each other. For that, `layrgo spec` has
a **standard** depth. You or your agent write a plan, a person approves it, and
the work is done one **unit** at a time, in the right order.

Projects made by `layrgo init` are ready for it; set up a repository you
already have with [`layrgo adopt`](./small-changes#set-up-a-repository)
first. [Build a feature by hand](./build-a-feature) goes through one with all its
code. An agent uses the `sdd-standard` skill for this kind of work.

## From request to done

```bash
layrgo spec new note-tags --depth standard \
  --problem "Notes can't be grouped" \
  --fix "Notes have tags, and the list can be filtered by one" \
  --ac "A note saved with tags has them when it's read again" \
  --ac "Filtering by a tag returns only the notes that have it"
# write specs/features/001-note-tags/plan.md (see below), or let your agent write it
layrgo spec approve 1                 # a person, at their terminal, or the pull request review

# change the code for U1, with tests, and commit
layrgo done
# the same for U2; the last unit's done completes the whole work too
```

`layrgo done` works on the next unit that can be done: the one in progress,
or the only one whose dependencies are completed. When several could be, it
asks at a terminal, and otherwise wants it named: `layrgo done 1 U2`. It runs
that unit's checks on the commit, completes it, and commits the record. After
the last unit it completes the whole work, without running checks again on
the same commit. You or your agent run the same commands; the agent follows
the `sdd-standard` skill.

`layrgo spec status 1` shows every unit and the next step, so a new session can
pick the work up halfway.

## The plan

`plan.md` is for people to read and for Layrgo to enforce. Create it next to
`spec.md`, with the design in whatever form suits you. Its **Units** section has
a fixed format:

```markdown
## Units

### U1: Store tags with a note

- Criteria: AC-1
- Checks: test

### U2: Filter the list by tag

- Criteria: AC-1, AC-2
- Depends on: U1
```

| Field | Meaning |
|---|---|
| `Criteria` | Required: the acceptance criteria in `spec.md` that the unit works towards. Every criterion needs at least one unit |
| `Depends on` | Units that must be completed first. Default: none |
| `Checks` | Names of checks in `layrgo.yaml`. Default: all of them |

A plan can't be approved if a dependency is missing or circular, or if it leaves
a criterion out.

## Approval

This work always needs your approval before any code, with or without
[risks](./small-changes#when-you-re-asked-to-approve). On GitHub, approving
the pull request that holds the spec and plan counts:
`layrgo spec approve 1 --from-review` records it. One approval covers the
spec, the plan and the risks as they are then. If any of them changes, nothing
more can be started or completed until you approve again.

Approving a changed plan keeps completed units, unless their criteria,
dependencies or listed checks changed. Those are reopened.

## What the rules guarantee

- A unit starts only after the units it depends on are completed.
- One unit is active at a time.
- A unit completes only when its checks passed on committed code.
- The whole work completes only when every unit is completed, and every check
  passed on the **final** code. A result from before a later change doesn't
  count.

As with small changes, passing checks don't prove that a criterion is met.
That's still for you to review.

## When something goes wrong

| Situation | Command |
|---|---|
| A new risk turns up | `layrgo spec start 1 --risk logins` stops the work until it's approved. Then carry on with the same unit |
| A completed unit isn't right | `layrgo spec reopen 1 U1 --reason "Misses empty tags"`. Units started on top of it go back too |
| You don't want the work any more | `layrgo spec cancel 1 --reason "Not needed"`. This is final, and leaves the code alone |
| A crash left the work locked | `layrgo spec unlock 1`. It refuses while the lock is less than 10 seconds old, because another command may be using it |

`cancel` and `unlock` work for small changes too. Completed work can't be
reopened: record further changes as new work.
