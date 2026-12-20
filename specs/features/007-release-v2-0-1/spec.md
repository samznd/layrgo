# Release v2.0.1

_Where this stands is in `state.yaml`: run `layrgo spec status 007-release-v2-0-1`._

## Problem

The hook fix is on master but not in a release, so go install @latest still gets the hook that can put help text in commit messages.

## Fix

Move the Unreleased notes under v2.0.1 and tag the merge.

## How to check

- **AC-1** The changelog has a v2.0.1 section with the hook fix
- **AC-2** go install github.com/samznd/layrgo/v2/cmd/layrgo@latest installs v2.0.1
