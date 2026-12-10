---
name: sdd-specify
description: Turns a feature request, bug report or change request into a written spec (spec.md) with acceptance criteria and open questions, then stops for a person to approve it. Use when the sdd skill says the next step is specify, or when asked to write or change a spec. Asks about missing business rules instead of inventing them.
---

# sdd-specify: write the spec, then stop

Output: `specs/features/<id>/spec.md` with `status: draft`. No plan, no code.

## 1. Before writing

- Read `AGENTS.md`, the project constitution, and the specs of related
  features in `specs/features/`. Read the code only to understand what exists
  today; the spec describes behaviour, not implementation.
- Pick the id: the next free number plus a short kebab-case name
  (`004-password-reset`).
- Choose the track (`standard` or `light`, see the `sdd` skill) and the scope
  (`backend`, `frontend` or `full-stack`). The person approves the track with
  the spec at gate 1.

## 2. Ask, don't invent

A business rule is anything a product owner would decide: limits, who may do
what, what happens on failure, what data is kept and for how long, defaults.

- If the request doesn't settle a rule, **ask**. Don't pick a plausible value
  and write it down as if it were decided.
- **Who may use a new action is always a business rule**, even when similar
  actions are already open to everyone. Ask about it, especially for actions
  that delete or change data.
- Ask one topic at a time, each with a suggested default and a one-line reason.
- If the person wants to move on, write the rule under **Open questions** with
  your suggested default. The spec can't be approved while a question blocks an
  acceptance criterion; say which ones do.
- Technical choices (libraries, table layout) are not business rules. Leave
  them for `sdd-plan`.

## 3. Write the spec

- Standard track: use [spec.md](references/spec.md).
- Light track: use [light-spec.md](references/light-spec.md).

Acceptance criteria are the heart of the spec. Each one is:

- **numbered** (`AC-1`, `AC-2`, ...) so the plan, tasks and verification can
  refer to it;
- **observable**: a person or a test can check it from outside, with a clear
  pass or fail ("Given ..., when ..., then ...");
- **about behaviour**, not code.

Also state, for each new or changed endpoint or screen, **who may use it**
(anonymous, any signed-in user, a role). The constitution requires it.

## 4. Guided mode

If the project config has `sdd.mode: guided`, follow
[plain-language.md](../sdd/references/plain-language.md):

- write the full spec as usual, but replace the API and data sections' detail
  with a plain-words summary at the top of each section, keeping the detail
  below it;
- write acceptance criteria the person can check themselves, using the app's
  screens and words they would use.

## 5. Stop at gate 1

Set `status: draft`. Then tell the person:

- where the spec is, and a three-line summary of it;
- the open questions, if any, and which ones block approval;
- "Approve the spec and I'll continue with the plan" (standard track) or
  "... with the fix" (light track).

**Stop. Do not write a plan, tasks or code.** When the person approves, set
`status: spec-approved` and `approved.spec: <today>`, then name the next step:
"Spec approved, next: `sdd-plan`" (or `sdd-implement` on the light track).

## Changing an approved spec

If asked to change a spec that is already approved, edit it, set
`status: draft`, clear the `approved:` dates of gates that must run again, and
stop at gate 1 as above. Note what changed in the spec's **Changes** section.
