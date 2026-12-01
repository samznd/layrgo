---
name: sdd-plan
description: Writes the technical plan (plan.md), any API contract changes, and an ordered task list (tasks.md) for a feature whose spec is approved, then stops for a person to approve them. Use when the sdd skill says the next step is plan. Writes no application code.
---

# sdd-plan: plan, contract, tasks, then stop

Output: `plan.md` and `tasks.md` next to the spec, plus edits to the API
contract file if the feature changes the API. **No application code.**

## 1. Check the gate

Read `specs/features/<id>/spec.md`. Continue only if `status: spec-approved`
and `approved.spec` has a date. Otherwise stop and say what is missing
("The spec is still a draft; approve it first").

On the light track there is no plan: say "Light track, next: `sdd-implement`"
and stop.

## 2. Read before planning

- The constitution, `AGENTS.md`, and the project's context skills (they hold
  the stack's rules, commands and patterns; load them now).
- The code the feature touches, and the API contract file.
- Open questions in the spec. If one is still open and affects the plan, stop
  and ask; don't settle a business rule in the plan.

## 3. Write `plan.md`

Use [plan.md](references/plan.md). It must cover:

- the design, in terms of the project's existing structure (which modules or
  feature folders change, what is new);
- **contract changes**: the exact additions or changes to the API contract.
  Write them into the contract file now, so they are reviewed at gate 2. Mark
  any **breaking change** (removed or renamed field, endpoint or value; a new
  required input; a changed meaning) under "Breaking changes", with who is
  affected and how they move over;
- data changes and migrations, including what happens to existing data;
- how each acceptance criterion will be tested (unit, integration, end to end);
- **risks**, with the flags in step 5 when they apply.

Trace everything to the spec. If the plan needs something the spec doesn't
ask for, list it under "Outside the spec" and ask; don't add it silently.

## 4. Write `tasks.md`

Use [tasks.md](references/tasks.md). Tasks are:

- small: one focused change plus its tests, reviewable on its own;
- ordered so the project builds and its tests pass after each task;
- linked to the acceptance criteria they serve (`AC-2`);
- contract and generated code first, then the server side, then the client
  side, then end-to-end checks.

## 5. Guided mode

If `sdd.mode: guided`, write the full plan and tasks as above, and also put
the **five-part summary** from [guided-summary.md](references/guided-summary.md)
at the top of `plan.md`. Show the person only the summary at gate 2.

Under **Risks**, always list any of these that apply, and for the first four
recommend that a developer reviews the change before it ships:

1. Logins, passwords or sessions
2. Payments or financial data
3. Sensitive personal data (health, ID, children's data, contact details such
   as phone numbers or addresses)
4. Deleting, moving or converting existing data
5. A new third-party service (cost, and data leaving the app)
6. Anything outside the approved spec

Language rules: [plain-language.md](../sdd/references/plain-language.md).

## 6. Stop at gate 2

Tell the person: where the plan and tasks are, the contract changes (and any
breaking ones), the risks, and the number of tasks. Then:
"Approve the plan and the contract change and I'll start implementing."

**Stop. Do not write application code**, not even scaffolding. When the
person approves, set `status: plan-approved` and `approved.plan: <today>`, and
say "Plan approved, next: `sdd-implement`".
