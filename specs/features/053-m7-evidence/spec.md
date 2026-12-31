# M7 part 7: evidence from an agent's trial

_Where this stands is in `state.yaml`: run `layrgo spec status 053-m7-evidence`._

## Problem

Nobody had tried M7's monorepo with an agent building a real feature in both apps, and the plan's done-when points weren't written up.

## Fix

Run the trial, write up the results, close M7, and fix the instructions the agent found unclear or contradictory.

## How to check

- **AC-1** docs/sdd/m7-results.md says how the trial went and answers each done-when point of the plan
- **AC-2** The skills, the constitution and the contract decision agree that the plan has the contract change and the file changes after approval
- **AC-3** The plan template has a Breaking changes section, and the walkthroughs cover changing a module and a button on a row
- **AC-4** The skills say to run tests that layrgo.yaml leaves out, and the README lists M7 as done
- **AC-5** The monorepo test runs its type checks and builds one at a time, so they can't read each other's half-written files
