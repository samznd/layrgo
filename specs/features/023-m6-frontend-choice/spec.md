# M6 part 1: the frontend is a named choice

_Where this stands is in `state.yaml`: run `layrgo spec status 023-m6-frontend-choice`._

## Problem

The generator takes the frontend as a yes/no meaning Vite, so a second frontend has nowhere to go.

## Fix

Make it FrontendNone, FrontendVite or FrontendNext through the generator, install, update agents, skills and init's output; keep Next.js refused until part 2; say in the wizard when to pick it.

## How to check

- **AC-1** Every file init renders is unchanged for every database, frontend and SDD combination
- **AC-2** init --frontend nextjs is still refused before anything is created, saying it's being built
- **AC-3** update agents tells a Next.js frontend from a Vite one by its files
