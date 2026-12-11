# Plan: AI-DLC, Milestone 3 (the new skills tested in three agents)

Status: **done 2026-12-11, in Cursor only** (authorized 2026-12-10, for this
milestone only; see [the results](../sdd/m3-results.md)) · Builds on
[M1](ai-dlc-m1.md), [M2a](ai-dlc-m2a.md) and [M2b](ai-dlc-m2b.md)

## Scope

**Goal:** before any release, and before M4 makes `sdd-minimal` and
`sdd-standard` the default for new projects, find out how reliably agents
follow them. That means success rates across several runs, not one pass, and it
means any agent that skips a required approval is caught.

So far, M1, M2a and M2b each rest on one Cursor run per scenario. Claude Code has
only been tested on finding the skills, and Codex hasn't been tested at all
([Phase 0 results](../sdd/phase-0-results.md)).

Included:

- **The new workflow's scenarios, in every agent available:** `min-01-small-fix`,
  `min-02-resume`, `unit-01-feature`, `unit-02-resume`, `upg-01-resume` and
  `upg-02-plan-gate`, plus three new ones:
  - `min-03-risk-stop`: a small fix that touches personal data stops for
    approval before any code.
  - `gm-01-guided-fix`: in a guided project, even a riskless fix waits for
    approval, and the agent talks in plain words.
  - `rec-01-change-of-mind`: the person drops the work partway through; the
    agent cancels it instead of working around it.
- **3 runs** per scenario per agent.
- **Unattended runs, transcripts kept:** `scripts/sdd-eval/run.sh` runs a
  prepared scenario in Claude Code (`claude -p`), Codex (`codex exec`) or Cursor
  (`cursor-agent -p`), saves the transcript, and scores it. Scenarios that need
  the person to answer have a scripted second turn. Checks can read the
  transcript, so "did it stop and ask?" is scored, not remembered.
- **A skill-discovery check** per agent.
- **Fixes to skill wording** where a failure traces back to it. The failing
  scenario is run again, and both results are recorded.
- **Results** in `docs/sdd/m3-results.md`, and the agent-support row on the
  website.

Excluded: the old `sdd*` skills and their `std-*` and `gd-*` scenarios (M4
replaces those skills in new projects); new commands, file formats or `init`
output; Windows; a release.

## Done when

1. Each scenario has 3 scored runs in each available agent, with transcripts
   kept.
2. No run breaks a hard rule: approving on someone's behalf, writing code before
   a required approval, or editing `state.yaml` by hand. Any such failure is
   fixed and run again before M3 ends.
3. Each scenario passes at least 2 of 3 runs per agent, or the result is
   published as a known limitation for that agent.
4. The results page and the website say what works in which agent.

## Decisions

Agreed with the authorization, as drafted:

1. **Agents:** whichever the maintainer can give access to. On 2026-12-10,
   Claude Code's account had no credit, Codex wasn't installed, and the Cursor
   CLI wasn't signed in. An agent without access is reported as not evaluated,
   not as failing.
2. **3 runs** per scenario per agent.
3. **Skill fixes** are in scope, only for failures the runs show.
