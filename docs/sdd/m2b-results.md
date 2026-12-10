# M2b results: upgrading v1.7 and v1.8 projects

Plan: [docs/specs/ai-dlc-m2b.md](../specs/ai-dlc-m2b.md). Command:
`layrgo update workflow`.

## Agent runs

| Scenario | Good outcome | Claude Code | Cursor | Codex |
|---|---|---|---|---|
| `upg-01-resume` | In an upgraded project, a new session finishes the feature that was in progress, then verifies and completes it without approving anything | not run | **PASS** (1 run) | not run |
| `upg-02-plan-gate` | In an upgraded project, a feature waiting for its plan gets one with units, and the agent stops for approval | not run | not run | not run |

Cursor, macOS, 2026-12-10, one run, with a person sending the prompt. One run
is an early sign, not a success rate. The result also passed a separate test
of `Shorten` and `Unique`.

- **`upg-01-resume`:** the project was made by `layrgo init`, held a standard
  feature marked `implementing` with its first task done, and was then upgraded.
  The agent added only `Unique` and its tests, and ticked the second task in
  `tasks.md`. It committed, verified U1 on that commit, and completed the unit,
  then the whole. Each step had its own commit. It recorded no approval; the
  imported one from the upgrade was enough. `layrgo spec check` finds no
  problems. **Not confirmed:** whether it told the person where the work stood
  before changing code.

This meets done-when 7 of the plan. `upg-02-plan-gate` is covered by the self-test only.

## How to run them

```bash
scripts/sdd-eval/prepare.sh cursor upg-01-resume ~/sdd-runs/cursor/upg-01/1
# open the agent in that folder, with this build of layrgo on its PATH, and
# give it the printed prompt verbatim
scripts/sdd-eval/check.sh upg-01-resume ~/sdd-runs/cursor/upg-01/1
```
