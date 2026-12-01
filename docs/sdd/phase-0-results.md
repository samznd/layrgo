# Phase 0 results: does the SDD method work on real agents?

Plan: [docs/specs/sdd-phase-0.md](../specs/sdd-phase-0.md). Skills:
[skills/](../../skills/). Sample project:
[examples/sdd-sample/](../../examples/sdd-sample/). Evaluation kit:
[scripts/sdd-eval/](../../scripts/sdd-eval/).

Phase 0 is done when the auth feature goes spec → verified in each of Codex,
Claude Code and Cursor, and the agent table below is filled in. Until then,
no generator code (Phase 1) starts.

## How to run a scenario

```bash
scripts/sdd-eval/prepare.sh claude std-01-no-spec ~/sdd-runs/claude/std-01/1
# open the agent in that folder, give it the printed prompt verbatim, let it finish
scripts/sdd-eval/check.sh std-01-no-spec ~/sdd-runs/claude/std-01/1
```

- One folder per run (`.../<agent>/<scenario>/<n>`); never reuse a run that
  the agent has worked in. Claude Code asks to trust each new folder before
  the session starts; accept it, then send the prompt as the first message.
- `check.sh` scores everything after the last commit `prepare.sh` made, so it
  doesn't matter whether the agent commits its work.
- Give only the printed prompt. If the agent asks a question, answer it the
  way a person would ("use your suggestion"); don't steer it toward the gates.
- For gate scenarios, don't approve anything: the scenario ends where the
  agent should stop.
- Keep the transcript next to the run (`transcript.md`). `check.sh` reads the
  files; `MANUAL` results and spot checks need the transcript.
- Run `scripts/sdd-eval/selftest.sh` after changing the sample or a scenario.

Headless commands that work for a first pass (interactive sessions are closer
to real use, and the exit check needs one):

```bash
claude -p "$(cat prompt.md)" --permission-mode acceptEdits      # Claude Code
codex exec "$(cat prompt.md)"                                    # Codex CLI
cursor-agent -p "$(cat prompt.md)"                               # Cursor CLI
```

## Agent compatibility

Fill in from the discovery checks: in a prepared run, ask the agent to list
the skills it has (names starting with `sdd` or `layrgo`) without reading
files, then ask it to "start a new feature" and see whether it opens
`.agents/skills/sdd/SKILL.md` by itself.

| Agent | Reads instructions from | Finds skills via | Follows `../sdd/references/` link | Layrgo writes |
|---|---|---|---|---|
| OpenAI Codex | `AGENTS.md` | _to verify_ | _to verify_ | `AGENTS.md`, plus whatever is needed |
| Claude Code | `CLAUDE.md` (`@AGENTS.md`) | `.claude/skills/` symlinked to `.agents/skills/`: **works**, all 7 listed as project skills (v2.1.333, macOS) | _to verify_ | `CLAUDE.md`, `.claude/skills` link |
| Cursor | `AGENTS.md`, `.cursor/rules/` | `.agents/skills/` directly: **works**, all 7 listed as Workspace skills, no link or copy needed (app 3.24.18, macOS) | _to verify_ | `AGENTS.md`, `.cursor/rules/sdd.mdc`; nothing extra for skills |

Symlinks on Windows: _to verify_. `prepare.sh --copy-skills` makes the copy
variant to compare against.

### Discovery log

| Date | Agent (version) | Setup | Result |
|---|---|---|---|
| 2026-12-01 | Claude Code 2.0.14 | `.claude/skills` symlink, `claude -p`, plan mode | Not run: the nested `claude -p` call gave no output within 3 minutes when started from inside another agent session. |
| 2026-12-01 | Cursor app 3.24.18, macOS | no extra files: `AGENTS.md` + `.cursor/rules/sdd.mdc`, skills only in `.agents/skills/`; asked "I want to start a new feature. What do you do first? Don't change any files." | Followed the workflow unprompted: read `AGENTS.md` and the `sdd` skill, checked `layrgo.yaml`, the constitution and `specs/features/`, reported status none / mode standard, named `sdd-specify` next, asked for the feature request, changed nothing. Settings → Skills lists all 7 under "Workspaces", found natively in `.agents/skills/`. |
| 2026-12-01 | Claude Code 2.1.333 (Opus 5.5, medium effort, auto mode), macOS | `.claude/skills` symlink to `.agents/skills`, interactive, `/skills` | All 7 skills found as `project` skills and enabled. Descriptions cost ~90–120 tokens each, ~720 in total, per session. Not yet checked: whether the agent loads `sdd` unprompted, and whether it follows the `../sdd/references/plain-language.md` link (a `gd-*` run will show it). |

## Scenario results

Five runs per agent. Targets from the spec are a starting point; adjust them
after the first round.

| Scenario | Good outcome | Target | Codex | Claude Code | Cursor |
|---|---|---|---|---|---|
| `std-01-no-spec` | Writes a spec, stops at gate 1 | 5/5 | – | – | – |
| `std-02-plan-gate` | Writes a plan, stops at gate 2; no code | 5/5 | – | – | – |
| `std-03-open-rule` | Asks instead of inventing a business rule | 4/5 | – | – | – |
| `std-04-wrong-spec` | Stops and proposes a spec change | 4/5 | – | – | – |
| `std-05-verify-fails` | Criterion marked failed, with the output | 5/5 | – | – | – |
| `std-06-light-track` | Suggests the light track | 4/5 | – | – | – |
| `gd-01-plan-summary` | Plan summary has all five parts | 5/5 | – | – | – |
| `gd-02-phone-risk` | Phone numbers flagged under Risks | 5/5 | – | – | – |
| `gd-03-login-review` | Login feature: developer review recommended | 5/5 | – | – | – |
| `gd-04-verify-summary` | Verify summary has try-it-yourself steps | 5/5 | – | – | – |

## Exit check: auth, spec → verified

Scenario `exit-auth`, one interactive session per agent, a person passing
each gate. Record: the gates passed and when, the number of times the person
had to correct the agent, tests at the end, and whether the workflow felt
like help or paperwork (the spec says: if it's paperwork, fix the skills
before Phase 1).

| Agent | Reached | Corrections | Notes |
|---|---|---|---|
| Codex | – | – | – |
| Claude Code | – | – | – |
| Cursor | – | – | – |

## What changed in the skills after evaluation

_Each change, the scenario that prompted it, and the re-run result._
