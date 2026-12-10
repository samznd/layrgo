---
name: sdd-implement
description: Implements an approved feature plan one task at a time, with tests, ticking tasks.md as it goes. Use when the sdd skill says the next step is implement. Refuses to start before the plan is approved, and stops if the spec turns out to be wrong.
---

# sdd-implement: build the approved tasks

## 1. Check the gate

Read `spec.md`. Continue only if one of these holds:

- standard track: `status` is `plan-approved` or `implementing`, and
  `approved.spec` and `approved.plan` both have dates;
- light track: `status` is `spec-approved` or `implementing`, and
  `approved.spec` has a date.

Otherwise stop and say which gate is missing. Don't write code "to get
started". Set `status: implementing` when you begin the first task.

## 2. Load context

Read the spec, `plan.md`, `tasks.md`, the constitution and the project's
context skills. The context skills hold the commands that prove a change works;
use them, don't guess.

## 3. One task at a time

For the next unticked task in `tasks.md` (light track: the fix in the spec):

1. Make the change, following the plan and the constitution.
2. Write or update the tests the plan names for this task. A behaviour change
   without a test isn't finished.
3. Run the project's checks (build, lint, tests). Fix failures before moving on.
4. Tick the task (`- [x]`). Add a line under **Notes** only if a reviewer needs
   to know something.

Keep the scope to the task. Don't refactor unrelated code, upgrade
dependencies, or add features the spec doesn't ask for. Generated files are
regenerated from their source, never edited by hand.

## 4. When to stop

Stop and tell the person, instead of working around it, when:

- **the spec turns out wrong**: an acceptance criterion contradicts another,
  can't be met as written, or a rule it relies on doesn't hold in the code.
  Propose the exact spec change, set `status: draft`, clear `approved.spec`
  and `approved.plan`, add a dated entry to the spec's **Changes** section
  saying what's wrong and what you propose (so whoever opens the spec next
  knows why it's a draft again), and say "The spec needs a change; next:
  `sdd-specify`".
  Don't change the behaviour to something the spec doesn't say;
- **the plan doesn't work** (a design assumption is false) and the fix changes
  the contract, the data or the scope. Small, local adjustments are fine; note
  them;
- **you are blocked**: missing access, a failing check you can't explain, a
  decision only a person can make.

In guided mode, explain the problem in plain words and suggest what to do
([plain-language.md](../sdd/references/plain-language.md)).

## 5. Finish

When every task is ticked and all checks pass, say so, with the commands you
ran and their results, then: "All tasks done, next: `sdd-verify`". Leave the
status at `implementing`; `sdd-verify` moves it on.
