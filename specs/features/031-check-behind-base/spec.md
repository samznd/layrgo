# Pull requests can fall behind their base

_Where this stands is in `state.yaml`: run `layrgo spec status 031-check-behind-base`._

## Problem

spec check --base fails a pull request as soon as other work is merged into its base, because it runs on GitHub's merge commit.

## Fix

Check out the pull request's own commit in layrgo.yml, and say which line to add when an older workflow runs on the merge.

## How to check

- **AC-1** A completed branch passes at its own commit after the base moves on
- **AC-2** On GitHub's merge commit, the message gives the checkout line to add
