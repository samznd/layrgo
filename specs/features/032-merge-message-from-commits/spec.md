# Blame GitHub's merge only when the pull request itself was checked

_Where this stands is in `state.yaml`: run `layrgo spec status 032-merge-message-from-commits`._

## Problem

In a pull request's CI, spec check --base explains any stale result as GitHub's merge, even when the code really changed.

## Fix

Compare the results with the merge's second parent before giving that explanation.

## How to check

- **AC-1** Code changed after its checks is reported as changed, on GitHub's merge too
- **AC-2** The suite passes with the variables a pull request's CI sets
