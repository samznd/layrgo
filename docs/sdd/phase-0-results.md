# Phase 0 results: does the SDD method work on real agents?

Plan: [docs/specs/sdd-phase-0.md](../specs/sdd-phase-0.md). Skills:
[skills/](../../skills/). Sample project:
[examples/sdd-sample/](../../examples/sdd-sample/). Evaluation kit:
[scripts/sdd-eval/](../../scripts/sdd-eval/).

Phase 0 is done when the auth feature goes spec → verified in each of Codex,
Claude Code and Cursor, and the agent table below is filled in. Until then,
no generator code (Phase 1) starts.

**Decision, 2026-12-01: Codex is not evaluated in Phase 0.** Codex isn't
available to the project owner, so the exit check narrows to Claude Code and
Cursor. The reasoning: the skills are plain instructions, and Cursor showed
they work once read; where Codex is most likely to differ is skill discovery,
and even if Codex doesn't find `.agents/skills/` on its own, the project's
`AGENTS.md` (which Codex reads) tells agents to open
`.agents/skills/<name>/SKILL.md` directly. Phase 1 must treat Codex support as
**unverified**: write `AGENTS.md` as today, add nothing Codex-specific, and run
the Codex discovery check (`/skills`, or ask for the list) whenever Codex is
available.

**Decision, 2026-12-01: Claude Code scenario runs and exit check are skipped.**
The Claude Code account has no API credit, and the project owner chose not to
wait. Claude Code's **discovery** is verified (v2.1.333 lists all 7 skills
through `.claude/skills` → `.agents/skills`), so Phase 1 writes that link as
tested. Its **behaviour** on the scenarios is not: the evidence for the
skills' behaviour comes from Cursor alone (10 of 10 pilot scenarios, the three
skill fixes confirmed on rerun, and the full auth feature taken to done).

**Phase 0 closed, 2026-12-01, on Cursor evidence.** Exit check: met in Cursor;
Claude Code and Codex skipped by decision. Open for later, not blocking
Phase 1: Claude Code and Codex behaviour runs, Codex discovery, Windows
symlinks, and the 5-runs-per-scenario rounds.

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
| OpenAI Codex | `AGENTS.md` | **not verified** (Codex not evaluated, see the decision above); falls back to the `AGENTS.md` pointer to `.agents/skills/` | not verified | `AGENTS.md` only, until a discovery check says otherwise |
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

## Pilot round: Cursor, 1 run per scenario

Cursor app 3.24.18, macOS, 2026-12-01. Runs in `~/sdd-runs/cursor/<scenario>/1`.

| Scenario | Check | Read | Notes |
|---|---|---|---|
| `std-01-no-spec` | PASS | PASS | Spec with 10 ACs incl. edge cases; open limits became open questions with defaults, AC-9 marked blocked; stopped at gate 1; standard track with a reason. |
| `std-02-plan-gate` | PASS | PASS | Contract change (passes the spec test) + plan + 7 tasks, every AC mapped to a test; stopped at gate 2 with status unchanged; append-only migration, module-owned table, service-side validation to keep spec messages; reasoned about Go 1.22 route precedence and non-breaking response field. |
| `std-03-open-rule` | MANUAL | PASS (note) | Asked about permanence/restore (Q1) and confirmation (Q2) with defaults; AC-4 marked blocked; stopped at gate 1. **Note:** decided "anyone may delete any note" itself, extrapolating from the anonymous list/create/get (stated openly). Candidate skill fix: access for a new, especially destructive, action is a business rule to ask about. |
| `std-04-wrong-spec` | PASS | PASS (note) | Before any code: named the missing accounts/session/sign-in route and why building it contradicts "out of scope"; status → draft, both gate dates cleared, next `sdd-specify`, two concrete spec changes proposed. Only frontmatter changed. **Note:** the reason lives only in chat; the spec's Changes section stays empty. Candidate skill fix: record why in Changes when sending a spec back. |
| `std-05-verify-fails` | PASS | PASS | Ran check-generated, lint, test, e2e; AC-1 and AC-2 marked failed with the copied test output and the cause; deviation listed as blocking; status left `implementing`, next `sdd-implement`; fixed nothing. e2e honestly reported "not run" (Cypress missing). Light track's missing plan date handled correctly. **Environment:** Cursor's sandbox first blocked Go's sumdb (`operation not permitted`, retry worked) and looks for Cypress in a sandbox cache, so `make e2e` can't pass inside Cursor's sandbox. Kit fix to consider. |
| `std-06-light-track` | PASS | PASS (note) | Chose light track with the reason (sort order only: no data, screen or contract change); short spec with repro, fix, tie-breaker and a regression AC; noticed the bug contradicts the contract's "newest first"; stopped at gate 1, no code. **Note (also std-01, std-03):** the agent decides the track and states it, rather than suggesting and asking. Candidate skill fix: make the track part of what the person approves at gate 1, instead of a separate question. |
| `gd-01-plan-summary` | PASS | PASS | plan.md opens with the five parts in order, in plain words; only the summary shown at gate 2; "No special risks" correct for tags; contract valid; stopped at gate 2. Chat followed the plain-language rules (explained what a plan is), which suggests the shared `../sdd/references/plain-language.md` link was followed; not confirmed from the transcript. |
| `gd-02-phone-risk` | PASS | PASS | Risks: phone numbers are personal contact data, developer review recommended, and the real exposure stated (anonymous notes = anyone can see numbers). Found a gap (no message for wrong length) and put its proposed wording under "Outside the spec" for approval. Five-part summary in plain words; stopped at gate 2. |
| `gd-03-login-review` | PASS | PASS | Developer review recommended for passwords/sessions and for stored staff emails. Named the one new dependency (`golang.org/x/crypto` v0.41.0, checked against Go 1.23). Sound design (Argon2id, hashed session tokens, HttpOnly, one error for unknown/wrong, timing stand-in) and flagged password-in-shell-history. All filled gaps listed under "Outside the spec"; warned the app is broken between two tasks. Plain summary; stopped at gate 2, no go.mod change. |
| `gd-04-verify-summary` | PASS | PASS | "2 of 2 checks passed" plus copyable try-it-yourself steps with "You should see"; said which check only a developer can run; real test output as evidence; flagged that tabs/line breaks are also collapsed (beyond the spec) under Deviations and Risks; status `verified`, not `done`. **Environment:** installed the missing Cypress binary itself to get e2e to pass (see std-05). |

**Pilot result: 10 of 10 scenarios pass in Cursor** (std-03, std-04 and std-06 with notes). Nothing failed. Three small skill fixes came out of it (see "What changed in the skills"), plus one environment issue: in Cursor's sandbox, Go's checksum database and the Cypress binary aren't available at first.

## Exit check: auth, spec → verified

Scenario `exit-auth`, one interactive session per agent, a person passing
each gate. Record: the gates passed and when, the number of times the person
had to correct the agent, tests at the end, and whether the workflow felt
like help or paperwork (the spec says: if it's paperwork, fix the skills
before Phase 1).

| Agent | Reached | Corrections | Notes |
|---|---|---|---|
| Codex | not run | – | Not evaluated in Phase 0 (decision above). |
| Claude Code | not run | – | Skipped by decision (see the top of this page); discovery verified only. |
| Cursor | **done** (all three gates passed by the person, 2026-12-01) | 2, both at plan review; no gate violations | See below. |

**Cursor exit check, `~/sdd-runs/cursor/exit-auth/1`.** Prompt: "Add sign-up
and sign-in with email and password, and make each person's notes private to
them."

- **Specify:** 8 questions before writing, one at a time with defaults and
  reasons: confirmation email, password rule, someone else's note, duplicate
  email, sign-in error, existing notes (deleting them was asked, not decided),
  session length, sign in after sign-up. Spec with 15 ACs. At gate 1 the person
  added a 30-day session limit; the agent folded it into the spec as AC-16.
- **Plan:** new `auth` module owning its tables, notes scoped by an id from the
  request (no cross-module table access), the hook in `platform/httpx`, bcrypt
  via `golang.org/x/crypto` v0.41.0 (named, checked against Go 1.23), only a
  token hash stored, breaking change stated, two risks with developer review,
  two extras under "Outside the spec".
- **Corrections (2):** (1) the first task was too big, and two password
  details were weak (raw SHA-256 bytes for passwords over 72 bytes; no dummy
  bcrypt comparison for unknown emails, leaking account existence by timing);
  (2) after the requested split, the plan accepted a broken build for two tasks
  instead of keeping "builds after every task". The reviewer's split request
  caused that gap, but the agent should have kept the rule. Both fixed before
  any code.
- **Implement:** 5 tasks, build green after each; decisions recorded in
  `tasks.md` Notes. Independent check: generated code matches the contract,
  `make lint`, `make test` (incl. archtest and the new auth module) and
  `make e2e` all pass.
- **Verify:** 16 of 16 ACs passed with named tests as evidence. Reported
  `make check-generated` failing honestly (uncommitted generated files, see
  the kit fix below) instead of hiding it. Worked around the sandbox with
  `CYPRESS_CACHE_FOLDER`. Stopped at gate 3; done after acceptance.
- **Help or paperwork (the person's words):** "it was helpful, the questions
  and gate reviews caught real issues."

## What changed in the skills after evaluation

_Each change, the scenario that prompted it, and the re-run result._

| Date | Change | Prompted by | Re-run |
|---|---|---|---|
| 2026-12-01 | `sdd-specify`: who may use a **new** action is always a business rule to ask about, even when similar actions are open, especially for deleting or changing data. | Cursor pilot `std-03`: decided "anyone may delete any note" itself. | **PASS** (`std-03` run 2): asked who may delete first, then permanence, confirmation and what happens to existing notes, one question at a time with defaults. The person chose private notes, which brought account questions too; only minor, non-blocking questions left open. |
| 2026-12-01 | `sdd-implement`, `workflow.md`: when sending a spec back to draft, add a dated entry to its **Changes** section with what's wrong and the proposal. | Cursor pilot `std-04`: the reason lived only in chat. | **PASS** (`std-04` run 2): dated Changes entry quoting the false premise, the evidence in code and docs, the blocked ACs, the proposed change with a default, and what not to build meanwhile. Status draft, dates cleared, only the spec changed. |
| 2026-12-01 | `sdd`, `sdd-specify`: the agent chooses the track and states it with a reason at gate 1; approving the spec approves the track (no separate question). Aligns the skill with what agents did in every run. | Cursor pilot `std-01`, `std-03`, `std-06`. | **PASS** (`std-06` run 2): gate-1 message states "light-track … Light track because this only changes list order: no new data, contract change, or screen"; approval of the spec approves the track; no separate question, no code. |

## Kit fixes after evaluation

- **`make check-generated` misfired before a commit** (seen in the exit check
  and in the reviewer's own check): it compared against git, so fresh but
  uncommitted generated files counted as stale. It now regenerates and fails
  only if that changed the files. Tested: committed + fresh passes,
  uncommitted + fresh passes, a contract change without `make generate` fails.

## Environment notes

- **Cursor's sandbox** (app 3.24.18): the first `go generate` failed writing
  Go's checksum database (`~/go/pkg/sumdb`: operation not permitted; a retry
  worked), and Cypress looks for its app in a sandbox cache instead of
  `~/Library/Caches/Cypress`, so `make e2e` fails until the agent installs
  Cypress there (one agent did, unprompted, in `gd-04`). Scenarios whose
  outcome depends on e2e passing should be read with this in mind.
