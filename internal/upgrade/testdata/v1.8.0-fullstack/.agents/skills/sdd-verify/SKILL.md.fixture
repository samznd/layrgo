---
name: sdd-verify
description: Verifies an implemented feature against its spec. Runs the project's checks, tests each acceptance criterion and records it as passed, failed or not verified with evidence in verification.md, reviews the change for deviations from spec and plan, then stops for a person to accept it. Use when the sdd skill says the next step is verify.
---

# sdd-verify: prove it, then stop

Output: `specs/features/<id>/verification.md`. Don't fix anything here: if
something fails, record it, and it goes back to `sdd-implement`.

## 1. Check the state

Read `spec.md`, `plan.md` and `tasks.md`. Continue only if `status` is
`implementing` and every task is ticked. If tasks are open, stop: "T3 is not
done, next: `sdd-implement`".

**Check the gate dates.** `approved.spec` must have a date, and on the
standard track `approved.plan` too. If one is missing, record it at the top of
`verification.md` as a blocker and **refuse to move the feature on**: code was
written without an approved gate, and a person has to decide what to do.

## 2. Run the checks

Run the project's full checks (build, lint, all tests, generated-code
freshness, any architecture checks). The context skills and constitution list
them. Record each command and its result. A check you couldn't run is "not
run", with the reason; never report it as passed.

## 3. Check each acceptance criterion

For every `AC-n` in the spec, record one of:

- **passed**, with evidence: the test that covers it (name and result), or the
  exact steps you ran and what you observed;
- **failed**, with evidence: the failing output, copied, not paraphrased;
- **not verified**, with the reason (needs a real payment provider, needs a
  person to look at it, ...).

A criterion is passed only on evidence from this run. "The code looks right"
is not evidence. A test that exists but wasn't run is not evidence.

## 4. Review for deviations

Compare the change (the diff since the feature started) with the spec and
plan:

- behaviour the spec doesn't ask for, or contract changes not in the plan;
- tasks ticked without the tests the plan names;
- constitution rules broken (boundaries, access rules, hand-edited generated
  files).

List each deviation. Small, harmless ones can pass with a note; anything that
changes behaviour or the contract is a failure.

## 5. Write `verification.md`

Use [verification.md](references/verification.md). In guided mode, start it
with the summary from [guided-summary.md](references/guided-summary.md) and
follow [plain-language.md](../sdd/references/plain-language.md).

- If everything passed (or is "not verified" with a reason the person should
  accept), set `status: verified`.
- If anything failed, leave `status: implementing` and say "AC-3 failed, next:
  `sdd-implement`" with the evidence.

## 6. Stop at gate 3

Show the person the result: how many criteria passed, failed or were not
verified, the deviations, and the checks that ran. Then: "Accept the
verification to mark the feature done."

**Stop.** Only when the person accepts, and only if `approved.spec` (and on the
standard track `approved.plan`) have dates, set `status: done` and
`approved.verification: <today>`. Never set `done` yourself without that
acceptance, and never with a gate date missing.
