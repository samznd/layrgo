# M6 part 2a: the Next.js frontend's templates

_Where this stands is in `state.yaml`: run `layrgo spec status 024-m6-nextjs-templates`._

## Problem

Layrgo has no templates for a Next.js frontend.

## Fix

Add files/frontend-next: a Next.js 16.5 app with the notes feature, Server Components with TanStack Query, bulletproof-react's ESLint-enforced structure, Vitest with MSW and Cypress; move the Vite templates to files/frontend-vite unchanged.

## How to check

- **AC-1** A rendered Next.js frontend installs from its lockfile and passes lint, typecheck, tests and build
- **AC-2** Vite and API projects render byte-for-byte as before
- **AC-3** init still refuses nextjs until the Makefile and scripts support it
