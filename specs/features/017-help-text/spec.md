# Help describes what Layrgo does now

_Where this stands is in `state.yaml`: run `layrgo spec status 017-help-text`._

## Problem

layrgo --help describes the v1 scaffolder's framework, database and ORM choices, and adopt and spec are marked experimental although they're the main commands.

## Fix

Rewrite the root command's description around layrgo done, adopt and init, and drop the experimental labels from the help and docs.

## How to check

- **AC-1** layrgo --help describes recording and checking changes, not framework choices
- **AC-2** No command is marked experimental
