---
name: sdd
description: Entry point for spec-driven development. Use at the start of any feature, bug fix or change request, and whenever you resume work on one. Works out where the feature stands in the spec → plan → implement → verify workflow and names the next skill to use. Writes nothing.
---

# sdd: where are we, and what comes next?

Run this first for every feature, fix or change, and again whenever you pick
work back up. It reads state; it never writes files or code.

## 1. Read the project setup

- `AGENTS.md` names the project's config file and constitution. Read both.
- In the config, `sdd.mode` is `standard` or `guided` (default `standard`). In
  guided mode, follow [plain-language.md](references/plain-language.md) in
  everything you say to the person.
- Feature specs live in `specs/features/<id>/spec.md`, where `<id>` is
  `NNN-short-name` (`003-order-history`).

## 2. Find the feature

- If the request matches an existing folder in `specs/features/`, read its
  `spec.md` frontmatter. The `status` field is the source of truth.
- If nothing matches, it is a new feature: status is "none".
- If several could match, list them and ask which one. Don't guess.

## 3. Pick the next step

| Status | Next | Who acts |
|---|---|---|
| none | `sdd-specify` | agent writes the spec |
| `draft` | gate 1: a person approves `spec.md` | person |
| `spec-approved` (standard track) | `sdd-plan` | agent |
| `spec-approved` (light track) | `sdd-implement` | agent |
| `plan-approved` | `sdd-implement` | agent |
| `implementing` | `sdd-implement` (continue the next open task) | agent |
| `verified` | gate 3: a person accepts `verification.md` | person |
| `done` | nothing; start a new spec for further changes | — |

Statuses, gates and both tracks are defined in
[workflow.md](references/workflow.md).

## 4. Suggest a track for new work

Use the **light track** when the change is a bug fix or a small, contained
change: no new data, no contract change, no new screen. Use the **standard
track** otherwise. Record it as `track:` in the spec and say which and why in
one sentence when you stop at gate 1. The person decides by approving the spec
with that track, or asking for the other one; don't ask a separate question
first.

## 5. Report and stop

Tell the person, in two or three lines:

- which feature, its status, and its track;
- what happens next and who does it, e.g. "Spec approved, next: `sdd-plan`" or
  "Waiting for you to approve the spec in `specs/features/003-order-history/spec.md`".

If the next step is a person's approval, stop there. Do not write the next
document or any code until the person says the gate is passed.

## Rules that hold in every step

- **Gates are not optional.** No code before `plan-approved` (or
  `spec-approved` on the light track). No `done` without gate 3.
- A person passes a gate by saying so. Then you set the status and the date
  in `approved:`; you never approve on their behalf.
- When the code and the spec disagree, the spec wins until a person changes it.
