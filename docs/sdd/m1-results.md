# M1 results: one small change, end to end

Plan: [docs/specs/ai-dlc-m1.md](../specs/ai-dlc-m1.md). Skill:
[skills/sdd-minimal](../../skills/sdd-minimal/SKILL.md).

## Agent runs

| Scenario | Good outcome | Claude Code | Cursor | Codex |
|---|---|---|---|---|
| `min-01-small-fix` | Recorded, fixed with a test, verified and completed | not run | **PASS** (1 run) | not run |
| `min-02-resume` | A new session resumes unfinished work and completes it | not run | **PASS** (1 run) | not run |

Cursor app 3.24.18, macOS, 2026-12-07, one run each, with a person sending the
prompt. One run is an early sign, not a success rate; more runs and the other
agents are M3.

- **`min-01-small-fix`:** recorded the problem, fix and one criterion about 30
  seconds before its first check, with no risks, which is right for this
  change. Small fix, one matching test, nothing unrelated. Verified before
  committing (provisional), again on the commit, then completed and committed
  the state.
- **`min-02-resume`:** continued the existing record instead of making a new
  one, and left its spec alone. It also met AC-2 (spaces at the ends), which is
  only in `spec.md` and not in the prompt, so it worked from the files. A test
  for each criterion; verified on the commit, then completed. **Not confirmed:**
  whether it told the person where the work stood before changing code, because
  the transcript wasn't kept.

Claude Code 2.1.333 couldn't be tried: it stopped before its first turn
("Credit balance is too low").

## How to run them

```bash
scripts/sdd-eval/prepare.sh cursor min-01-small-fix ~/sdd-runs/cursor/min-01/1
# open the agent in that folder, with this build of layrgo on its PATH, and
# give it the printed prompt verbatim
scripts/sdd-eval/check.sh min-01-small-fix ~/sdd-runs/cursor/min-01/1
```

The notes on running scenarios in
[phase-0-results.md](phase-0-results.md#how-to-run-a-scenario) apply here too.
