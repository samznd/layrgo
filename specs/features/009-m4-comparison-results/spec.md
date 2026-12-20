# M4 comparison results

_Where this stands is in `state.yaml`: run `layrgo spec status 009-m4-comparison-results`._

## Problem

The nine comparison runs are made and scored, but the results are only in a scratch folder outside the repo.

## Fix

Write docs/sdd/m4-comparison.md with the results, cost and limits, keep each run's score and diff in docs/sdd/m4-comparison/, and make score.sh tell added tests from changed ones.

## How to check

- **AC-1** The write-up gives the three setups' results from three runs each
- **AC-2** Each run's score and diff is in the repo
