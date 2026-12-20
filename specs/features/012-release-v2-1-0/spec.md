# Release v2.1.0

_Where this stands is in `state.yaml`: run `layrgo spec status 012-release-v2-1-0`._

## Problem

The small fixes from the M4 runs are on master but not in a release.

## Fix

Move the Unreleased notes under v2.1.0 and tag the merge.

## How to check

- **AC-1** The changelog has a v2.1.0 section with the five changes
- **AC-2** go install github.com/samznd/layrgo/v2/cmd/layrgo@latest installs v2.1.0
