# Spec template (light track)

For bug fixes and small, contained changes. Copy into
`specs/features/<id>/spec.md`. Keep it under a page.

````markdown
---
id: <NNN-short-name>
status: draft
scope: backend           # backend | frontend | full-stack
track: light
approved:
  spec:
  verification:
---

# <Short title>

## Problem

_What is wrong or missing, and how to see it today (steps, actual vs expected)._

## Fix

_What will change, in one or two sentences. Name the files or area if known._

## How to check

- **AC-1** <the observable result once fixed, e.g. "Running X returns Y">
- **AC-2** _(optional) a regression test that failed before the fix and passes after_
````

If writing the fix shows it needs new data, a contract change or more than a
few files, stop and propose the standard track.
