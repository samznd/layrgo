# Release v2.4.0

_Where this stands is in `state.yaml`: run `layrgo spec status 052-release-v2-4-0`._

## Problem

Websites, dashboards, projects with several apps and the shorter wizard are on master but not in a release, and the docs say they need the next one.

## Fix

Move the Unreleased notes under v2.4.0, drop the notes about the next release, and tag the merge.

## How to check

- **AC-1** The changelog has a v2.4.0 section, and no page says a feature needs the next release
- **AC-2** go install github.com/samznd/layrgo/v2/cmd/layrgo@latest installs v2.4.0
