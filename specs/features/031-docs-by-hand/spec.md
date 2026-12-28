# Docs for developers working without an agent

_Where this stands is in `state.yaml`: run `layrgo spec status 031-docs-by-hand`._

## Problem

The docs assume a coding agent: they list one as a requirement, keep the how-to pages under an agent heading, and have no guide to adding to an existing module.

## Fix

Add a page that builds a feature by hand, and fix the overview, sidebar, larger work, small changes, workflow, layout and README pages and init's closing message.

## How to check

- **AC-1** Following the new page's commands and code completes the feature, and the pull request check passes
- **AC-2** No page lists an agent as a requirement
- **AC-3** init's closing message mentions layrgo done
