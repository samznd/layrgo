---
id: 001-collapse-spaces
status: implementing
scope: backend
track: light
approved:
  spec: 2026-12-01
  verification:
---

# Collapse repeated spaces in note titles

## Problem

Titles pasted from other apps often contain runs of spaces ("Buy   milk"),
which look broken in the list. Today the title is stored exactly as typed,
apart from trimming the ends.

## Fix

When a note is created, the service replaces every run of spaces inside the
title with a single space, after trimming.

## How to check

- **AC-1** Creating a note titled "Buy   milk  and    eggs" stores the title "Buy milk and eggs".
- **AC-2** A regression test in `service_test.go` covers AC-1, and `make test` passes.
