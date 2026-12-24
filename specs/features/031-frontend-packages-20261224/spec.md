# Frontend packages to their latest versions (2026-12-24)

_Where this stands is in `state.yaml`: run `layrgo spec status 031-frontend-packages-20261224`._

## Problem

Newer versions of the frontend templates' packages are out.

## Fix

Move both frontend templates to the latest versions scripts/update-frontend.sh finds, keeping held packages in their range.

## How to check

- **AC-1** A project made with each frontend passes make check, Cypress included
