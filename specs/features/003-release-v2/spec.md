# Release v2.0.0

_Where this stands is in `state.yaml`: run `layrgo spec status 003-release-v2`._

## Problem

Master has breaking changes since v1.9.0 (one stack, the new workflow), and Go only installs a v2 tag when the module path ends in /v2.

## Fix

Change the module path to github.com/samznd/layrgo/v2 in go.mod, every import, the build flags, the CI workflow Layrgo writes, and the install commands in the README, site and skills; move the changelog's Unreleased notes under v2.0.0. Commands that point to v1.9.0 for retired stacks keep the old path.

## How to check

- **AC-1** go install github.com/samznd/layrgo/v2/cmd/layrgo works from the branch, and the binary reports its version
- **AC-2** The CI workflow layrgo init and adopt write runs Layrgo by its /v2 path
- **AC-3** No install command in the README, site or skills uses the old path for v2
- **AC-4** The changelog has a v2.0.0 section with the notes that were Unreleased
