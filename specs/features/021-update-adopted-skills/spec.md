# update agents updates the skills, adopted repos included

_Where this stands is in `state.yaml`: run `layrgo spec status 021-update-adopted-skills`._

## Problem

Repositories set up with layrgo adopt had no command to get newer skills, and every project's update counted an unedited older skill as edited.

## Fix

Keep the SHA-256 of every released skill file version, and have update agents replace matching files, keep edited ones and name them, in init and adopted projects.

## How to check

- **AC-1** layrgo update agents in an adopted repository replaces skills an earlier Layrgo wrote
- **AC-2** A skill file edited by hand is kept and named
- **AC-3** A test fails when a skill changes without its SHA-256 in the list
