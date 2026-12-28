# M6 part 4: keep the frontends on their latest versions

_Where this stands is in `state.yaml`: run `layrgo spec status 030-m6-stay-current`._

## Problem

The frontend templates' versions only move when someone updates them by hand, and projects made by init have nothing that keeps their dependencies current.

## Fix

Add scripts/update-frontend.sh and a weekly workflow that tests both frontends end to end and opens a recorded, approval-waiting pull request; add Dependabot to new projects, with layrgo.yml skipping its pull requests; document it.

## How to check

- **AC-1** The update script moves both frontends to their latest versions and reports what changed
- **AC-2** New projects get a Dependabot config that parses, with npm updates only when they have a frontend
- **AC-3** The Layrgo check skips Dependabot's pull requests and still runs on every other pull request and push
