# Bring project instructions in line with the frontend, and record M6's results

_Where this stands is in `state.yaml`: run `layrgo spec status 033-m6-evidence`._

## Problem

A new project's constitution, architecture overview and Copilot instructions describe the frontend's old folders, and AGENTS.md disagrees with the skills about small changes. The weekly update job fails when run twice in a day.

## Fix

Describe the structure the project has, say which work waits for approval, give each run of the job its own branch, and write up the M6 trial.

## How to check

- **AC-1** Every frontend path a new project's instructions name exists in it
- **AC-2** A project with the old frontend structure keeps its own paths in AGENTS.md
- **AC-3** Two runs of the weekly job on one day push different branches, and a refused pull request leaves none
- **AC-4** The M6 results are written up, with what is still open
