# Remove outdated approval and experimental wording

_Where this stands is in `state.yaml`: run `layrgo spec status 038-outdated-wording`._

## Problem

Projects made with --sdd=false were told to get contract changes approved, and the help of adopt, spec and update workflow still said experimental

## Fix

The contract's note mentions approval only when the workflow is on, and the help no longer says experimental

## How to check

- **AC-1** A project made with --sdd=false doesn't mention approval outside its tests' data
- **AC-2** The help of adopt, spec and update workflow doesn't say experimental
- **AC-3** A project made with the workflow on keeps the same contract note
