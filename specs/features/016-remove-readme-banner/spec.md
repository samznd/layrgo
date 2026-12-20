# Remove the README banner

_Where this stands is in `state.yaml`: run `layrgo spec status 016-remove-readme-banner`._

## Problem

The README opens with a large banner image that repeats the slogan and text right under it.

## Fix

Remove the banner from the README and delete its image and HTML source, which nothing else uses.

## How to check

- **AC-1** The README has no banner image
- **AC-2** Nothing in the repository links to the deleted files
