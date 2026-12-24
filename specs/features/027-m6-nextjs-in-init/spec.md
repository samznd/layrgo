# M6 part 3: layrgo init --frontend nextjs

_Where this stands is in `state.yaml`: run `layrgo spec status 027-m6-nextjs-in-init`._

## Problem

init refuses nextjs: the Makefile, scripts and AGENTS.md assume Vite.

## Fix

Make AGENTS.md, the Makefile, .gitignore and the scripts follow the frontend; run Next.js's production build in make test and Cypress against it in make e2e; offer nextjs in init; test both frontends end to end in CI; document it.

## How to check

- **AC-1** A project from init --frontend nextjs passes make check, Cypress included
- **AC-2** make dev and make test leave a Next.js project's tree clean
- **AC-3** Vite and API projects render as before
