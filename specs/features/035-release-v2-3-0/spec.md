# Release v2.3.0

_Where this stands is in `state.yaml`: run `layrgo spec status 035-release-v2-3-0`._

## Problem

The Next.js frontend, the guide to working by hand and the pull request check's fix are on master but not in a release.

## Fix

Move the Unreleased notes under v2.3.0, drop the docs' note that Next.js needs the next release, and tag the merge.

## How to check

- **AC-1** The changelog has a v2.3.0 section
- **AC-2** go install github.com/samznd/layrgo/v2/cmd/layrgo@latest installs v2.3.0
