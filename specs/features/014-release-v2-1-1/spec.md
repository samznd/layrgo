# Release v2.1.1

_Where this stands is in `state.yaml`: run `layrgo spec status 014-release-v2-1-1`._

## Problem

Two fixes are on master but not in a release, and the README doesn't say adopt tries its checks.

## Fix

Add a sentence on adopt trying its checks to the README, move the Unreleased notes under v2.1.1, and tag the merge.

## How to check

- **AC-1** The README says adopt runs each check once
- **AC-2** The changelog has a v2.1.1 section with the two fixes
- **AC-3** go install github.com/samznd/layrgo/v2/cmd/layrgo@latest installs v2.1.1
