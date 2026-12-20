# M4 comparison kit

_Where this stands is in `state.yaml`: run `layrgo spec status 008-m4-comparison-kit`._

## Problem

M4 part 5 needs the same change made three ways, three runs each, from identical starting repositories, scored the same way.

## Fix

scripts/m4-compare: a small Go notes app with tests, setup.sh for the three setups, score.sh for the facts, and how to make the runs in Cursor.

## How to check

- **AC-1** setup.sh makes each setup's repository, committed and tagged start
- **AC-2** score.sh reports tests, regressions against the original tests, commits and Layrgo's record
