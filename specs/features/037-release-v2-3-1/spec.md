# Release v2.3.1

_Where this stands is in `state.yaml`: run `layrgo spec status 037-release-v2-3-1`._

## Problem

The guided-mode approval instructions are on master but not in a release.

## Fix

Move the Unreleased notes under v2.3.1 and tag the merge.

## How to check

- **AC-1** The changelog has a v2.3.1 section
- **AC-2** go install github.com/samznd/layrgo/v2/cmd/layrgo@latest installs v2.3.1
