# M7 part 2: check the backend's layout

_Where this stands is in `state.yaml`: run `layrgo spec status 044-m7-layout-check`._

## Problem

New projects' backends follow the Standard Go Project Layout, but nothing stops a change from breaking it.

## Fix

The generated architecture test fails on a pkg/ or src/ folder and on an executable outside cmd/, and the layrgo-backend skill states the rules.

## How to check

- **AC-1** In a new project, the architecture test fails on a pkg/ or src/ folder in backend/
- **AC-2** It fails on a package main outside cmd/, and allows ones in cmd/ and scripts that no build includes
- **AC-3** A new project passes it as made
- **AC-4** The layrgo-backend skill, README, docs site and changelog say so
