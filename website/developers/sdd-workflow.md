# The SDD workflow

This is the reference for spec-driven development as the skills implement it:
the files, the statuses, and the rules agents follow. The friendlier version is
[How it works](../guide/how-it-works).

## Files

Each feature gets a folder, `specs/features/<id>/`, where the id is a
three-digit number and a short name, such as `003-order-history`.

| File | Written by | What it holds |
|---|---|---|
| `spec.md` | `sdd-specify` | Why, user stories, behaviour (including failures), who may use what, the data, numbered acceptance criteria (`AC-1`, `AC-2`…), out of scope, open questions, and a log of changes |
| `plan.md` | `sdd-plan` | The design, the endpoints with who may call them, breaking changes, data changes, how each criterion is tested, risks, and anything outside the spec |
| `tasks.md` | `sdd-plan` | Small, ordered tasks, each linked to the criteria it serves; `sdd-implement` ticks them |
| `verification.md` | `sdd-verify` | The checks that ran and their results, and each criterion marked passed, failed or not verified, with evidence |

In an API-only project there's no contract file, so the endpoint table in
`plan.md` is the contract you approve.

## Status

The feature's state lives in the frontmatter of its `spec.md`:

```yaml
---
id: 003-order-history
status: plan-approved   # draft | spec-approved | plan-approved | implementing | verified | done
scope: backend          # backend | frontend | full-stack
track: standard         # standard | light
approved:
  spec: 2026-12-03
  plan: 2026-12-04
  verification:
---
```

| Status | Meaning | Next |
|---|---|---|
| `draft` | The spec is written, or being changed | A person approves it (gate 1) |
| `spec-approved` | Gate 1 passed | `sdd-plan` (standard track) or `sdd-implement` (light track) |
| `plan-approved` | Gate 2 passed | `sdd-implement` |
| `implementing` | Tasks in progress | `sdd-implement` until every task is ticked, then `sdd-verify` |
| `verified` | Every criterion checked | A person accepts it (gate 3) |
| `done` | Accepted | A new spec for further changes |

Only a person passes a gate, by saying so. The agent then sets the status and
today's date under `approved:`, and nothing else.

## Tracks

**Standard** goes through all three gates: spec, plan, then verification.

**Light** is for bug fixes and small changes with no new data, contract change
or screen. The spec is one short page (problem, fix, how to check), there's no
`plan.md` or `tasks.md`, and there are two gates: the spec and the
verification. An empty `approved.plan` is expected on this track.

The agent chooses the track and gives its reason when it asks for the first
approval. Approving the spec approves the track, and you can ask for the other
one instead.

## Rules agents follow

- No application code, and no `layrgo add feature`, before `plan-approved`
  (light track: `spec-approved`).
- A business rule the request leaves open is a question, asked one at a time
  with a suggested default. Who may use a new action always counts as one.
- If the spec turns out to be wrong during implementation, the agent stops,
  sets the status back to `draft`, clears the approval dates, writes why under
  **Changes** in the spec, and proposes the fix.
- `sdd-verify` fixes nothing. Failures are recorded with their output and go
  back to `sdd-implement`. A check that couldn't run is "not run", never
  "passed".
- `sdd-verify` refuses to mark a feature done if a required gate date is
  missing.

These are instructions, not locks: nothing technically stops an agent that
ignores them. The experimental `layrgo spec` commands do enforce some rules, but
only for [small changes in a repository you already have](./small-changes), not
in these projects yet.

## Guided mode

With `sdd.mode: guided`, the files are the same and as complete. What changes
is what the person sees: plain-language summaries at each gate, a five-part
plan summary, a mandatory list of risks with a developer review recommended
for logins, payments, sensitive personal data and data deletion, and
try-it-yourself steps at verification. [Guided mode](../guide/guided-mode)
has the details.
