# The commit-msg hook adds only a work id

_Where this stands is in `state.yaml`: run `layrgo spec status 006-hook-work-id`._

## Problem

The hook trusts whatever layrgo spec current prints, so an older layrgo on PATH writes its help text into the commit message.

## Fix

Take the output only when it is one line matching the work id pattern; say in the docs that layrgo spec hook updates an older hook.

## How to check

- **AC-1** With an older layrgo on PATH, a commit message is left as written
- **AC-2** With a work in progress, the hook still adds its Layrgo-Work line
- **AC-3** layrgo spec hook replaces an older Layrgo hook
