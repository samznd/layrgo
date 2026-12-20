# README banner: drop the "new" label

_Where this stands is in `state.yaml`: run `layrgo spec status 015-banner-drop-new-label`._

## Problem

The README banner labels layrgo done as new, but it came out in v2.0.0, two releases ago.

## Fix

Remove the label from the banner's HTML and re-render the image.

## How to check

- **AC-1** The banner no longer says "new"
- **AC-2** The banner still renders at 1200x1200 with nothing else moved
