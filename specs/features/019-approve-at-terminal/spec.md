# Approving happens at a person's terminal, or in a review

_Where this stands is in `state.yaml`: run `layrgo spec status 019-approve-at-terminal`._

## Problem

Anyone could approve risky work by typing a name, a coding agent included, and the CI check accepted it.

## Fix

spec approve works only at a terminal and asks to confirm; layrgo done asks for approval when a person runs it; approval: review in layrgo.yaml allows only pull request reviews, enforced by spec check --base; skills and docs updated.

## How to check

- **AC-1** spec approve refuses without a terminal and asks to confirm at one
- **AC-2** layrgo done at a terminal asks to approve waiting work, then completes it
- **AC-3** With approval: review, only an approving review counts and spec check --base enforces it
