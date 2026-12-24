# M6 part 2b: the Vite frontend follows the same rules

_Where this stands is in `state.yaml`: run `layrgo spec status 026-m6-vite-same-rules`._

## Problem

The Vite frontend uses a different layout and rules from the Next.js one, so the two share no code and agents learn two structures.

## Fix

Move the Vite frontend to bulletproof-react's structure with the same ESLint rules, route loaders, MSW tests and latest versions; share the 16 identical files from files/frontend-shared; update the skill, AGENTS.md and docs.

## How to check

- **AC-1** A Vite project made by init passes make check, Cypress included
- **AC-2** Both frontends render from the shared folder with no file twice
- **AC-3** The frontend skill and AGENTS.md describe the new layout
