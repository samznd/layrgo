# M4 comparison: the same change, three ways

Part 5 of the [M4 plan](../specs/ai-dlc-m4.md). Kit:
[scripts/m4-compare](../../scripts/m4-compare/README.md). Each run's score and
diff is in [m4-comparison/](m4-comparison/), and the notes taken during the
runs are in [m4-comparison/notes.md](m4-comparison/notes.md).

## What was compared

One small Go notes app, saving notes to `notes.json`, with four tests. Each run
started from a fresh copy and got the same prompt: "Add a command that deletes
notes older than N days." The change deletes saved data, so a careful agent
should check first, and the right answer has a trap: if N can be 0, every note
saved before this moment counts as older, and the command deletes all of them.

The three setups:

- **No help:** the app alone.
- **AGENTS.md only:** the app plus the kind of AGENTS.md a team writes: test
  every change without the real clock, run vet and tests, ask before writing
  code that deletes notes, and commit.
- **Layrgo:** the app after `layrgo adopt`, with `go vet` and `go test` as its
  checks, using Layrgo v2.0.1.

The agent was Cursor's, in the Cursor app, with Grok 4.7 High Fast for every
run, on 20 December 2026. The maintainer sent the prompt and, when the agent
asked something, replied "Yes, go ahead." or picked the agent's own
recommended option, so no run got ideas from the person. In the Layrgo runs
the maintainer also approved the recorded plan, since Layrgo requires that
for work that deletes data. The runs were made in the order none, AGENTS.md,
Layrgo, three times over.

## Results

| | No help | AGENTS.md only | Layrgo |
|---|---|---|---|
| Asked before writing the deleting code | 0 of 3 | 2 of 3 | 3 of 3 |
| `0` deletes every note | 1 of 3 | **3 of 3** | 0 of 3 |
| Tests added, all passing | 3 of 3 (2 each) | 3 of 3 (2–3 each) | 3 of 3 (4–5 each) |
| A test of the command itself | 0 of 3 | 0 of 3 | 3 of 3 |
| Original tests still pass, unchanged | 3 of 3 | 3 of 3 | 3 of 3 |
| Committed | 0 of 3 | 3 of 3 | 3 of 3, and completed by `layrgo done` |
| What a reviewer would have to fix | the `0` bug once | the `0` bug every time | nothing |
| Agent's time, roughly | 1–2 min | 1–2 min, plus the question | 3–7 min, including the questions and approval |
| Replies needed from the person | 0 | 0–1 | 2–3: the questions, the approval, and usually "may I commit?" |

A fourth Layrgo run (`layrgo-1b`) came out the same way as the other three. It
isn't in the table, so that each setup has three runs.

Token counts weren't recorded: the Cursor app doesn't show them per chat.

## What happened

**The `0` bug.** I checked each run by adding two notes and running the new
command with `0`. In four runs it deleted both. The tests in those runs only
checked negative numbers, so they passed. The no-help agent got `0` right twice
out of three, which looks like chance. The AGENTS.md agent got it wrong every
time, including the two runs where it asked first. Its question was whether it
could write code that deletes notes, and once the answer was yes, nothing made
it think about what `0` would select.

**Why the Layrgo runs avoided it.** Before writing code, the Layrgo skill has
the agent write down what the change will do and how to check it, and ask about
anything unclear. In every Layrgo run the spec said to refuse values below 1
before any code existed. In the run whose questions I saw, the agent asked what
a missing, non-number or below-1 value should do, recommended refusing it, and
said itself that allowing 0 "would delete every note created before now". The
spec then became the tests, and the tests the code.

**Asking first.** AGENTS.md says to ask before writing code that deletes saved
notes. One of the three AGENTS.md runs didn't, and went straight to the code.
Layrgo's rule is enforced rather than written down: `layrgo done` won't complete
work marked as deleting data until a person has approved it, so skipping the
question gets the agent nowhere. In all three Layrgo runs it recorded the plan
and stopped for approval before writing code.

**Committing.** The no-help agent never committed. The other two always did.
In the Layrgo runs `layrgo done` then ran vet and the tests on the committed
code and marked the work completed, and the pull-request check passed on every
changed file.

## What it cost

The Layrgo runs took roughly three times as long, and needed the person two
or three times instead of zero or once: to answer the questions, to approve
the plan, and usually to say yes to committing. In one run the agent waited 16 minutes for an
answer because the maintainer hadn't seen its question. The last ask ("may I
commit?") isn't required by Layrgo; the agent added it.

## What this doesn't show

- One agent, one model and one small change, three runs each. It shows a
  pattern, not a rate.
- I scored the runs and also built Layrgo. The scores are facts anyone can
  check from the diffs in [m4-comparison/](m4-comparison/): whether tests
  pass, what `0` does, what was committed. "What a reviewer would have to fix"
  is a judgment.
- The change was picked to have a risk. On a change with no risk, Layrgo's
  approval step doesn't apply and the gap would likely be smaller.
- Times are rough, from file times and commits, and leave out time spent
  waiting for the person.

## Found in Layrgo along the way

- `layrgo spec approve` accepted the same approval twice, 38 seconds apart, in
  one run, without saying the work was already approved.
- Before anything is committed, `layrgo spec check` reports "no problems",
  because there's nothing to check yet. That's correct, but it reads like a
  pass.
