# Small fixes found in the M4 runs

_Where this stands is in `state.yaml`: run `layrgo spec status 011-small-fixes`._

## Problem

The M4 runs found five rough edges: spec approve recorded the same approval twice, spec check said the code changed when the checked commit was missing, it didn't mention uncommitted files, a stopped done committed its results as 'recorded', and adopt didn't try its checks and described the old workflow.

## Fix

Skip a repeated approval with a note; name a missing checked commit and list uncommitted files in spec check; call done's stop commit 'checked, not completed'; have adopt try each check once, with --no-try, and describe layrgo done; document it.

## How to check

- **AC-1** Approving the same thing twice records one approval and says so
- **AC-2** spec check names a checked commit the branch lacks, and lists uncommitted files
- **AC-3** A stopped layrgo done commits as 'checked, not completed'
- **AC-4** adopt runs each check once and reports it, unless --no-try
