# Keep the pull-request allow-list in layrgo.yaml

_Where this stands is in `state.yaml`: run `layrgo spec status 001-allow-list-in-config`._

## Problem

Files a branch may change without tracked work can only be given as --allow flags, so each repository edits its CI file to list them, and nothing else that reads layrgo.yaml knows the list.

## What will change

layrgo.yaml gets an allow key, a list of globs that layrgo spec check --base leaves out, on top of any --allow flags.

## How to check

- **AC-1** With globs under allow in layrgo.yaml, layrgo spec check --base doesn't count changed files that match them, as with --allow
- **AC-2** --allow flags add to the list in layrgo.yaml
- **AC-3** An allow entry that is empty, absolute, contains .. or starts with : makes layrgo.yaml invalid, with a message naming the entry
- **AC-4** Rewriting layrgo.yaml, as layrgo update workflow does, keeps the allow list
- **AC-5** The layrgo.yaml reference, the small-changes page, the changelog and the comment in the generated layrgo.yml describe the key
