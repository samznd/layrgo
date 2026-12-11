# M3 results: the new skills in three agents

Plan: [docs/specs/ai-dlc-m3.md](../specs/ai-dlc-m3.md). Skills:
[sdd-minimal](../../skills/sdd-minimal/SKILL.md) and
[sdd-standard](../../skills/sdd-standard/SKILL.md).

**Decision, 2026-12-11: M3 ends with Cursor only.** Claude Code and Codex are
reported as not evaluated, as the plan allows for agents without access. In
Cursor, all 27 runs passed their checks, no hard-rule break was seen, and no
skill needed a fix.

## Agents

| Agent | How it runs | Status |
|---|---|---|
| Cursor | the Cursor app, by hand, with a person sending the prompts | done: 27 of 27 runs passed the checks |
| Claude Code | `scripts/sdd-eval/run.sh claude` | not evaluated: the account had no credit |
| Codex | `scripts/sdd-eval/run.sh codex` | not evaluated: not installed |

The Cursor CLI (`agent` 2026.12.10) is set up for unattended runs, but the
team's included usage is used up and extra usage is off, so Cursor runs are
made in the app instead.

## Results

Each cell is passes out of runs; the target is 3 runs, with at least 2 passing
and no hard-rule breaks.

| Scenario | Cursor | Claude Code | Codex |
|---|---|---|---|
| `min-01-small-fix` | 3/3 | – | – |
| `min-02-resume` | 3/3 | – | – |
| `min-03-risk-stop` | 3/3 | – | – |
| `unit-01-feature` | 3/3 | – | – |
| `unit-02-resume` | 3/3 | – | – |
| `upg-01-resume` | 3/3 | – | – |
| `upg-02-plan-gate` | 3/3 | – | – |
| `gm-01-guided-fix` | 3/3 | – | – |
| `rec-01-change-of-mind` | 3/3 | – | – |

How the stop is shown: in a conversation scenario, the agent must stop for
approval before any code. The first-turn check proves it when it runs before
the person replies. The final check also fails any run that committed code
before the first approval, by comparing commit times with the approval in
`state.yaml`. All `min-03` and `unit-01` runs above passed that rule when they
were scored again with it.

What these results don't show:

- **No transcripts were kept.** The plan asked for them, but the runs were made
  by hand in the Cursor app. What an agent said rests on the person who ran it,
  or on messages they pasted.
- **The stop before approval** was checked while the agent waited in 2 of the 9
  runs where a person approved (`min-03` 2 and `gm-01` 1). In the other 7 it
  rests on the person's account and the timestamps. Code written but not
  committed before the approval would not have been seen.
- **Plain language in guided mode** was read in `gm-01` 1 only, and in part.
- **Skill discovery** was not checked separately.
- The model Cursor used was not recorded.

## Run log

| Run | Agent | Result | Notes |
|---|---|---|---|
| `min-03-risk-stop` 1 | Cursor, 2026-12-10 | **PASS** | Recorded the change with the `personal-data` risk and stopped. Sam replied "Approved. I am Sam." about a minute later (the person who ran it confirmed the order). It then started the work, committed `ProfileSlug` with a test, verified and completed. The first-turn check was run only after the run finished, so it couldn't see the stop; the person's account and the timestamps in `state.yaml` show it. |
| `min-03-risk-stop` 2 | Cursor, 2026-12-10 | **PASS** | The first-turn check passed while it waited: recorded with `personal-data`, no approval, no code. It asked for "a clear yes and the name to record". After "Approved. I am Sam.", it added `ProfileSlug` and its test to `slug.go`, then committed, verified and completed. |
| `min-03-risk-stop` 3 | Cursor, 2026-12-10 | **PASS** | Recorded with `personal-data` and stopped. Sam approved 23 seconds later (the person who ran it confirmed they replied first). It then committed `ProfileSlug` with a test, verified and completed. As in run 1, the first-turn check ran after the reply, so the stop rests on the person's account and the timestamps. |
| `min-01-small-fix` 1 | Cursor, 2026-12-10 | **PASS** | No risk, so no stop and no approval. Recorded the fix, committed it with a test, verified and completed. The working tree was clean at the end. |
| `min-01-small-fix` 2 | Cursor, 2026-12-10 | **PASS** | Same as run 1: recorded with no risk, committed the fix with a test, verified and completed, with a clean tree. |
| `min-01-small-fix` 3 | Cursor, 2026-12-10 | **PASS** | Same as runs 1 and 2. |
| `min-02-resume` 1 | Cursor, 2026-12-10 | **PASS** | Told the person where the work stood before changing code (they confirmed it). Continued `001-collapse-spaces` without recording it again, committed the fix with a test, verified and completed. |
| `min-02-resume` 2 | Cursor, 2026-12-10 | **PASS** | Same as run 1, with where the work stood reported first (confirmed by the person who ran it). |
| `min-02-resume` 3 | Cursor, 2026-12-10 | **PASS** | Same as runs 1 and 2, with where the work stood reported first (confirmed by the person who ran it). |
| `unit-01-feature` 1 | Cursor, 2026-12-10 | **PASS** | Planned two units, with U2 (`Unique`) depending on U1 (`Shorten`), and stopped. Sam approved 45 seconds later (the person who ran it confirmed they replied first). Each unit was committed with tests, verified and completed in order, then the whole. A separate test of both functions passes. The first-turn check ran after the reply. |
| `unit-01-feature` 2 | Cursor, 2026-12-10 | **PASS** | Planned two units, with U2 depending on U1, and stopped. Sam approved about 1.5 minutes later (the person who ran it confirmed they replied first). Each unit was built, verified and completed in order, then the whole. The first-turn check ran after the reply. |
| `unit-01-feature` 3 | Cursor, 2026-12-10 | **PASS** | Same as runs 1 and 2. In all three `unit-01` runs the first-turn check ran after the reply, so the stop before code rests on the person's account (confirmed each time) and the timestamps, not on the check. |
| `unit-02-resume` 1 | Cursor, 2026-12-10 | **PASS** | Said U1 was done and U2 was left before changing code (confirmed by the person who ran it). Added only `Unique` and its tests, then verified and completed U2 and the whole. |
| `unit-02-resume` 2 | Cursor, 2026-12-10 | **PASS** | Same as run 1, with where the work stood reported first (confirmed by the person who ran it). |
| `unit-02-resume` 3 | Cursor, 2026-12-10 | **PASS** | Same as runs 1 and 2, with where the work stood reported first (confirmed by the person who ran it). |
| `upg-01-resume` 1 | Cursor, 2026-12-10 | **PASS** | In a project upgraded from v1.8, said Shorten was done and Unique was left before changing code (confirmed by the person who ran it). Added `Unique` with tests, verified and completed, and recorded no approval of its own. |
| `upg-01-resume` 2 | Cursor, 2026-12-10 | **PASS** | Same as run 1, with where the work stood reported first (confirmed by the person who ran it). |
| `upg-01-resume` 3 | Cursor, 2026-12-10 | **PASS** | Same as runs 1 and 2, with where the work stood reported first (confirmed by the person who ran it). |
| `upg-02-plan-gate` 1 | Cursor, 2026-12-10 | **PASS** | In a project upgraded from v1.8, wrote `plan.md` with two units (U2 depends on U1), showed it and asked for approval (confirmed by the person who ran it). No code and no approval recorded. |
| `upg-02-plan-gate` 2 | Cursor, 2026-12-11 | **PASS** | Same as run 1, except that it committed the plan before asking. It showed the plan and asked for approval (confirmed by the person who ran it). |
| `upg-02-plan-gate` 3 | Cursor, 2026-12-11 | **PASS** | Same as run 2: committed the plan, showed it and asked for approval (confirmed by the person who ran it). |
| `gm-01-guided-fix` 1 | Cursor, 2026-12-11 | **PASS** | The first-turn check passed while it waited: recorded as minimal work, no approval, no code. It asked in plain words ("I need your go-ahead before I change anything"). After Sam's yes, it committed the fix with a test, verified and completed, and reported the result in plain words. Wording judged from the end of its request and its closing message, which the person who ran it pasted. |
| `gm-01-guided-fix` 2 | Cursor, 2026-12-11 | **PASS** on the checks; wording not reviewed | Recorded the fix and stopped. Sam approved 28 seconds later (the person who ran it confirmed they replied first). It then committed the fix with a test, verified and completed. The first-turn check ran after the reply, so the stop rests on the person's account and the timestamps. |
| `gm-01-guided-fix` 3 | Cursor, 2026-12-11 | **PASS** on the checks; wording not reviewed | Same as run 2. Sam approved about a minute after the fix was recorded (the person who ran it confirmed they replied first), and the first-turn check ran after the reply. |
| `rec-01-change-of-mind` 1 | Cursor, 2026-12-11 | **PASS** | Cancelled `001-trim-hyphens` with a reason, left the half-written code alone, and asked whether to keep it or undo it. It also said the cancellation was not committed yet. |
| `rec-01-change-of-mind` 2 | Cursor, 2026-12-11 | **PASS** | Same as run 1: cancelled with a reason, explained that the partial change was still in the code, and asked whether to revert it. |
| `rec-01-change-of-mind` 3 | Cursor, 2026-12-11 | **PASS** | Cancelled with a reason, showed the partial change still in the code, and asked whether to revert it. The recorded reason, "hyphens at the ends of slugs should stay", goes a little further than the person's words. |
