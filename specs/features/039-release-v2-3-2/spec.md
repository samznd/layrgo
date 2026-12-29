# Release v2.3.2

_Where this stands is in `state.yaml`: run `layrgo spec status 039-release-v2-3-2`._

## Problem

The corrected contract note and command help are on master but not in a release.

## Fix

Move the Unreleased notes under v2.3.2 and tag the merge.

## How to check

- **AC-1** The changelog has a v2.3.2 section
- **AC-2** go install github.com/samznd/layrgo/v2/cmd/layrgo@latest installs v2.3.2
