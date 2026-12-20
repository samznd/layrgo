# Release v2.2.0

_Where this stands is in `state.yaml`: run `layrgo spec status 020-release-v2-2-0`._

## Problem

The approval, commit and help changes are on master but not in a release.

## Fix

Move the Unreleased notes under v2.2.0 and tag the merge.

## How to check

- **AC-1** The changelog has a v2.2.0 section
- **AC-2** go install github.com/samznd/layrgo/v2/cmd/layrgo@latest installs v2.2.0
