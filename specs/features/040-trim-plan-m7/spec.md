# Trim the M7 plan

_Where this stands is in `state.yaml`: run `layrgo spec status 040-trim-plan-m7`._

## Problem

The M7 plan added folders, tools and several-services support that small projects don't need, and was written before v2.3.0.

## Fix

Keep the monorepo with two shared packages, a current pnpm and a layout check; move the rest to a Later list that says what would bring each back.

## How to check

- **AC-1** Projects with no frontend or one get no new folders or tools in the plan, apart from pnpm 12 and the layout check
- **AC-2** Everything left out is listed with what would bring it back
- **AC-3** The plan is still a draft waiting for approval
