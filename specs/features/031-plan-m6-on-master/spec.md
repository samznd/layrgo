# M6 plan, checked on current master

_Where this stands is in `state.yaml`: run `layrgo spec status 031-plan-m6-on-master`._

## Problem

The plan's branch is older than the Next.js work, so its checks ran on code that no longer matches what merging it gives.

## Fix

Merge master into the branch and run the checks on the result.

## How to check

- **AC-1** The pull request check passes on the branch merged into master
