# Template: plan.md

Copy the part inside the block, and replace the example.

```markdown
# Plan: Tag notes and filter by tag

## Design

How it fits the code that's there: what changes, what's new, and why this way.
Include changes to data and to anything others rely on.

## Units

### U1: Store tags with a note

- Criteria: AC-1
- Checks: test

What to change, and how it will be tested.

### U2: Filter the list by tag

- Criteria: AC-1, AC-2
- Depends on: U1

What to change, and how it will be tested.

## Risks

What could go wrong, and what to do about it. "None" if there are none.
```

Rules for **Units**, which `layrgo` checks:

- Each unit has a heading like `### U1: Short title`.
- `Criteria` is required. Units can share a criterion, and every criterion in
  `spec.md` needs at least one unit. For groundwork, name the criterion it's for.
- `Depends on` lists units that must be completed first. Leave it out if there
  are none.
- `Checks` lists names from `layrgo.yaml`. Leave it out to need all of them.
- Keep a unit's number when you change the plan: its progress goes with it.
