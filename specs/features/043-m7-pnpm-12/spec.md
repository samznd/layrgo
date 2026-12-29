# M7 part 1: pnpm 12 for new projects

_Where this stands is in `state.yaml`: run `layrgo spec status 043-m7-pnpm-12`._

## Problem

Projects made by layrgo init use pnpm 8.8, which no longer gets fixes and has no catalogs, which the monorepo in M7 needs.

## What will change

New projects, Layrgo's CI and its docs site use pnpm 12, pinned in package.json. Existing projects keep the pnpm they have.

## How to check

- **AC-1** A new project with either frontend installs with pnpm 12 and passes make check, Cypress included
- **AC-2** The pinned pnpm version is in package.json, and CI installs that version
- **AC-3** Only Cypress may run an install script, and no package adds agent skills to the project
- **AC-4** With a pnpm older than 11, layrgo init still makes the project and says which pnpm to install
- **AC-5** Package versions stay as they are, apart from ones their authors marked as broken
- **AC-6** Layrgo's CI, the weekly update job and the docs site work with pnpm 12
- **AC-7** The README, docs site, layrgo-frontend skill and changelog say pnpm 12
