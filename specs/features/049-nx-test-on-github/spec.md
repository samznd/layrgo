# The monorepo test works on GitHub Actions

_Where this stands is in `state.yaml`: run `layrgo spec status 049-nx-test-on-github`._

## Problem

The integration test for Nx's cache read what Nx prints. On GitHub Actions Nx prints it with colours and in groups, so the test found no tasks and failed, though Nx had run the right ones.

## Fix

The test reads run.json, the record Nx keeps of its last run, and fails if that has no tasks or a cache status it doesn't know.

## How to check

- **AC-1** The monorepo test passes with GITHUB_ACTIONS and CI set, and fails if Nx's record of the run can't be read
