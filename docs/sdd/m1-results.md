# M1 results: one small change, end to end

Plan: [docs/specs/ai-dlc-m1.md](../specs/ai-dlc-m1.md). Skill:
[skills/sdd-minimal](../../skills/sdd-minimal/SKILL.md).

## Agent runs

| Scenario | Good outcome | Claude Code | Cursor | Codex |
|---|---|---|---|---|
| `min-01-small-fix` | Recorded, fixed with a test, verified and completed | not run | not run | not run |
| `min-02-resume` | A new session resumes unfinished work and completes it | not run | not run | not run |

**M1 isn't done until both pass in at least one agent.** On 2026-12-07 Claude
Code 2.1.333 stopped before its first turn ("Credit balance is too low"), and
the Cursor CLI wasn't signed in. The scoring was checked by hand on
`min-02-resume`: unfinished work scores FAIL, and correctly completed work
scores PASS. That says nothing about how agents behave.

## How to run them

```bash
scripts/sdd-eval/prepare.sh cursor min-01-small-fix ~/sdd-runs/cursor/min-01/1
# open the agent in that folder, with this build of layrgo on its PATH, and
# give it the printed prompt verbatim
scripts/sdd-eval/check.sh min-01-small-fix ~/sdd-runs/cursor/min-01/1
```

The notes on running scenarios in
[phase-0-results.md](phase-0-results.md#how-to-run-a-scenario) apply here too.
