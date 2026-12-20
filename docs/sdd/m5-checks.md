# M5: the last two checks

The [M5 plan](../specs/ai-dlc-m5.md) is done when, among other things:

- **5.** On GitHub, an approving review lets risky work in that pull request
  complete, and a review from someone without write access doesn't.
- **6.** The maintainer builds one small change by hand, without an agent, and
  one with an agent, and records the steps each took.

This page has the agent's run, and the steps for the run only a person can
do. The results go in the table at the end.

**Check 5 is skipped**, by the maintainer's decision on 2026-12-18: it needs a
second GitHub account with write access, and a third without. Approval from a
review is covered by tests with a stand-in for `gh`, and the format of `gh`'s
output was checked against a real pull request's reviews and GitHub's
permission endpoint. It hasn't been tried with a real review, so that part of
the plan stays unproven. The steps below are kept for whoever runs it later.

## The agent's run (done, 2026-12-18)

The agent was Claude Code, using Layrgo built from `master` at `da4df72`.
It worked on a small Go repository with an in-memory notes store, set up
with `layrgo adopt --check "vet=go vet ./..." --check "test=go test ./..."`.
It followed `sdd-minimal` and `sdd-standard` as written. The approval in the
feature was recorded under a stand-in name, because no person was approving.

### A small fix

`List` said "newest first" but returned the oldest note first.

| # | Command | Result |
|---|---|---|
| 1 | `layrgo spec status` | Nothing in progress |
| | Change the code and add a test, then `git commit -am "List notes newest first"` | |
| 2 | `layrgo done --new fix-note-order --problem … --fix … --ac …` | Recorded, both checks passed, completed, and two commits of its own |
| | `layrgo spec check --base main`, as CI runs it | Passed |

**One `layrgo done` and one commit by hand**, plus a status read. Before M5:
four `layrgo spec` commands and two extra commits.

### A feature in three units

Tags on notes: U1 stores them, then U2 filters by tag and U3 counts per tag.
U2 and U3 both depend on U1.

| # | Command | Result |
|---|---|---|
| 1 | `layrgo spec new note-tags --depth standard …` | Recorded; the agent writes `plan.md` and commits both |
| 2 | `layrgo spec approve 2 --by "…"` | Approved; the agent commits the approval |
| | Code U1, commit | |
| 3 | `layrgo done` | U1 completed |
| | Code U2, commit | |
| ✗ | `layrgo done` | Refused: "say which unit of 002-note-tags this is; U2, U3 can be done now" |
| 4 | `layrgo done 2 U2` | U2 completed |
| | Code U3, commit | |
| 5 | `layrgo done` | U3 completed, then the whole work, with no checks run again |
| | `layrgo spec check --base main` | Passed |

**Five commands, as planned**, and one refused. There were five commits by
hand: three of code, and two of records. Before M5: 13 commands and five
commits of state.

### What it found

1. **A wasted command when two units can be next.** After U1, the report
   named `layrgo done 002-note-tags U2`, but a bare `layrgo done` refuses
   because U3 could be next too. An agent that follows the report avoids it.
   `layrgo done` could take the unit the report names, but then a commit for
   U3 would be completed as U2. The refusal is the safer choice.
2. **`spec new` and `spec approve` don't commit their records.** Only `done`
   commits its own. So larger work, and risky small work, still needs two
   commits of records by hand. That's a candidate for a later change.

## Check 6: your own run, by hand

Make a small, real change in a repository you work on, with no agent. Write
down each command you type, Git included, and roughly how long it took.

1. Install Layrgo from `master`: `cd ~/my-projects/layrgo && make install`.
2. In the repository, if it isn't set up yet:
   `layrgo adopt --check "test=<your test command>"`, review, commit.
3. Make the change and a test for it. Commit.
4. Run `layrgo done`. At a terminal it asks what the change was.
5. Push, open the pull request, and see the `layrgo` check pass.

Then, if you can, one change with an agent in the same repository. Ask it for
the change in your own words, and note what it ran and where it stopped for
you.

## Check 5: approval from a pull request review (skipped for now)

This needs a public GitHub repository you can push to, a second GitHub
account with write access to it, and a third account without write access.
A private repository works too, minus the third account's part.

1. In the test repository, adopted with Layrgo, on a new branch:
   ```bash
   layrgo spec new add-login --problem "No sign-in" --fix "Add a sign-in form" --ac "A user can sign in" --risk logins
   git add -A && git commit -m "Record add-login"
   git push -u origin HEAD && gh pr create --fill
   ```
2. Write a small change for it and commit, but don't approve it.
   `layrgo done` should refuse: "the pull request has no approving review".
3. **Without write access:** the third account approves the pull request.
   `layrgo done` should still refuse: "<login> approved, but can't write to
   the repository".
4. **With write access:** the second account approves it. `git fetch`, then
   `layrgo done` should say "Approved by <login>'s review of <url>" and
   complete the work. `state.yaml` should have `review: <url>` on the
   approval.
5. **Optional:** change `spec.md` after the approval, commit, and run
   `layrgo done` on new work the same way. It should say the spec changed
   after the review.

## Results

| Check | Who | Steps | Outcome | Notes |
|---|---|---|---|---|
| 1. Small fix, agent | Claude Code | 1 `done`, 1 commit | Completed; CI check passed | Above |
| 1. Three units, agent | Claude Code | 5 commands, 1 refused | Completed; CI check passed | Above |
| 6. Small change, by hand | | | | |
| 6. Small change, with an agent | | | | |
| 5. Review without write access | | | Skipped | Tests with a stand-in only |
| 5. Review with write access | | | Skipped | Tests with a stand-in only |
