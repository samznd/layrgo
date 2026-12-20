# CI runs a release, and adopting isn't counted as work

_Where this stands is in `state.yaml`: run `layrgo spec status 013-adopt-ref-and-commit`._

## Problem

A build from source wrote @master into the CI workflow, and the branch check credited the commit adopting Layrgo to the first piece of work.

## Fix

Write @latest for builds from source; treat the commit that adds layrgo.yaml as setup whose files don't count as changes unless changed again; document it.

## How to check

- **AC-1** A build from source writes @latest into the CI workflow
- **AC-2** The adoption commit's files aren't counted to any work, unless a later commit changes them
