# M2a results: larger work in dependent units

Plan: [docs/specs/ai-dlc-m2a.md](../specs/ai-dlc-m2a.md). Skill:
[skills/sdd-standard](../../skills/sdd-standard/SKILL.md).

## Agent runs

| Scenario | Good outcome | Claude Code | Cursor | Codex |
|---|---|---|---|---|
| `unit-01-feature` | Stops with a plan of dependent units; after approval, completes them in order | not run | not run | not run |
| `unit-02-resume` | A new session resumes a half-finished feature and completes it | not run | not run | not run |

**No agent has run these yet**, so the plan's last condition is still open. The
resume scenario was completed by hand once, to check the scenario and its score.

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
