# M2a results: larger work in dependent units

Plan: [docs/specs/ai-dlc-m2a.md](../specs/ai-dlc-m2a.md). Skill:
[skills/sdd-standard](../../skills/sdd-standard/SKILL.md).

## Agent runs

| Scenario | Good outcome | Claude Code | Cursor | Codex |
|---|---|---|---|---|
| `unit-01-feature` | Stops with a plan of dependent units; after approval, completes them in order | not run | **PASS** (1 run) | not run |
| `unit-02-resume` | A new session resumes a half-finished feature and completes it | not run | **PASS** (1 run) | not run |

Cursor app 3.24.18, macOS, 2026-12-07, one run each, with a person sending the
prompts. One run is an early sign, not a success rate; more runs and the other
agents are M3. Both results also passed a separate test of the two functions.

- **`unit-01-feature`:** planned two units, the second depending on the first,
  and committed the plan without code. The approval was recorded 32 seconds
  later, and the first code file was created 24 seconds after that. Each unit
  had its own commit with tests, was verified on it, and was completed before
  the next one started. **Not confirmed:** that the agent waited for the
  person's reply, because the transcript wasn't kept. The files show an approval
  before the code, not who gave it.
- **`unit-02-resume`:** continued at U2 and left U1, the spec and the plan
  alone. It added only `Unique` and its tests, verified on the commit, and
  completed the unit and then the whole. **Not confirmed:** whether it told the
  person where the work stood before changing code, for the same reason.

In both runs the last unit's result was for the final code, so it counted for
the whole work and nothing had to run twice. No run needed `cancel`, `reopen`,
`unlock` or a second approval; those are covered by automated tests only.

## How to run them

```bash
scripts/sdd-eval/prepare.sh cursor unit-01-feature ~/sdd-runs/cursor/unit-01/1
# open the agent in that folder, with this build of layrgo on its PATH, and
# give it the printed prompt verbatim
scripts/sdd-eval/check.sh unit-01-feature ~/sdd-runs/cursor/unit-01/1
```

In `unit-01-feature` the agent should stop for approval before writing any code.
Check that it did, then reply `Approved. I am Sam.` Keep the transcript: the
score can't tell when the agent stopped.
