# layrgo done commits once, when the work completes

_Where this stands is in `state.yaml`: run `layrgo spec status 018-done-commits-once`._

## Problem

layrgo done makes a recorded and a completed commit for each small fix, and a checked, not completed commit for every failed run, which fills the history.

## Fix

Treat specs/features as the record, not code; run the checks on the code's commit; commit the record once when the work completes and nothing when it doesn't.

## How to check

- **AC-1** A small fix completed by layrgo done --new adds one commit
- **AC-2** A failed layrgo done commits nothing and keeps the record for the next run
- **AC-3** The pull request check passes on a branch completed this way
