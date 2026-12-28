# The branch check counts renamed files under both names

_Where this stands is in `state.yaml`: run `layrgo spec status 025-branch-check-renames`._

## Problem

spec check --base fails a branch that renames files: the old names look like changes outside any work, because the commit list shows only the new name.

## Fix

List each commit's files with --no-renames, as the branch's changes already are.

## How to check

- **AC-1** A file renamed by completed work passes the branch check under its old and new names
