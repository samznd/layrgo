# The SDD workflow

A feature's state lives in the frontmatter of its `spec.md`, so any agent or
person can see where it stands without a workflow engine.

```yaml
---
id: 003-order-history
status: plan-approved   # draft | spec-approved | plan-approved | implementing | verified | done
scope: full-stack       # backend | frontend | full-stack
track: standard         # standard | light
approved:
  spec: 2026-12-03
  plan: 2026-12-04
  verification:         # filled at gate 3
---
```

## Files per feature

```
specs/features/003-order-history/
├── spec.md           what and why: user stories, acceptance criteria, open questions
├── plan.md           how: design, contract changes, data changes, risks   (standard track)
├── tasks.md          ordered, checkable tasks                             (standard track)
└── verification.md   evidence for every acceptance criterion
```

## Standard track

| Step | Skill | Status after |
|---|---|---|
| 1. Specify | `sdd-specify` writes `spec.md` | `draft` |
| 2. **Gate 1** | a person approves the spec | `spec-approved`, `approved.spec` set |
| 3. Plan | `sdd-plan` writes `plan.md`, contract changes, `tasks.md` | unchanged |
| 4. **Gate 2** | a person approves the plan and contract change | `plan-approved`, `approved.plan` set |
| 5. Implement | `sdd-implement`, task by task | `implementing` |
| 6. Verify | `sdd-verify` writes `verification.md` | `verified` |
| 7. **Gate 3** | a person accepts the verification | `done`, `approved.verification` set |

## Light track

For bug fixes and small changes. One short `spec.md`: the problem, the fix,
how to check it. No `plan.md` or `tasks.md`.

| Step | Status after |
|---|---|
| Specify (light template) | `draft` |
| **Gate 1** | `spec-approved`, `approved.spec` set |
| Implement | `implementing` |
| Verify | `verified` |
| **Gate 3** | `done`, `approved.verification` set |

`approved.plan` stays empty on the light track; that is not a missing gate.

## Going back

- If implementation shows the spec is wrong, stop, propose the change, and set
  the status back to `draft`. Clear `approved.spec` and `approved.plan`, and
  record why in the spec's **Changes** section; the gates run again for the
  changed spec.
- If a light-track change turns out bigger than it looked, stop and propose
  switching to the standard track.

## Gate rules

- Only a person passes a gate, by saying so in plain words ("approved", "looks
  good, go ahead"). Silence, or a question, is not approval.
- When they do, set `status` and today's date in `approved:`, and nothing else.
- Gates are instructions, not locks. Nothing technical stops an agent that
  ignores them, so never treat a missing gate as a formality.
