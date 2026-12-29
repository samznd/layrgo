# Plan: pnpm 12 for new projects

## Design

Tried on copies of both templates with pnpm 12.31.0: lint, typecheck, unit
tests and the production build pass with the packages they have today.

- **The version** is pinned in each frontend's `package.json`, as
  `"packageManager": "pnpm@12.31.0"`. CI reads it from there, so it's written
  once. pnpm 11 switches to the pinned version by itself; 8, 9 and 10 can't
  install the project.
- **`frontend/pnpm-workspace.yaml`** is new, because that's where pnpm 12 keeps
  its settings. It lets Cypress run its install script, which pnpm now blocks
  for every package not listed. In the Vite frontend it also turns down the
  agent skills that TanStack Router offers, so the project's own skills stay
  the only ones and `pnpm install` doesn't ask about them.
- **Lockfiles** are converted, not made again, so versions don't move. One
  does: `uri-js-replace` goes from 1.0.4 back to 1.0.3, because its author
  marked 1.0.4 as broken. It's a development tool's dependency.
- **An older pnpm.** `layrgo init` looks at `pnpm --version`. Below 11, it
  makes the project, skips the frontend install and says to install pnpm 12
  and run `make install`, as it does when pnpm is missing. `engines` in
  `package.json` asks for pnpm 11 or later, so pnpm 8 says that too, where it
  would otherwise call the lockfile broken.
- **Layrgo's own repository:** `ci.yml`, `docs.yml`, `frontend-updates.yml`,
  `scripts/update-frontend.sh` and the lockfile in `website/`.

Not in this work: a command that moves existing projects, the weekly job
moving the pnpm version itself, and the monorepo.

## Units

### U1: pnpm 12 in the templates

- Criteria: AC-1, AC-2, AC-3, AC-5

`package.json`, `pnpm-workspace.yaml` and the lockfile in both frontends, and
the generated `ci.yml`. Tests: both frontends pin the same pnpm, only Cypress
is allowed to run an install script, the CI file names no version of its own,
and a project with no frontend has none of it. Then a real project with each
frontend runs `make install && make check`.

### U2: An older pnpm at init

- Criteria: AC-4
- Depends on: U1

The version check in `internal/fullstack/install.go`. Tests with a stand-in
`pnpm` that reports 8, 10, 11, 12 and something unreadable.

### U3: Layrgo's CI, update job and docs site

- Criteria: AC-6
- Depends on: U1

The three workflows, the update script and `website/`. The docs site must
build and the update script must run from start to finish on pnpm 12.

### U4: Docs

- Criteria: AC-7
- Depends on: U2, U3

The README, `init`'s page, the requirements page, the `layrgo-frontend` skill
where it needs it, and the changelog.

## Risks

- **dependency:** the package manager moves four major versions. The
  lockfiles are compared package by package, and the full check runs on a real
  project with each frontend.
- **People still on pnpm 8, 9 or 10** can't install a new project's frontend
  until they upgrade. `init` and the docs say so. Projects they already have
  aren't changed, but upgrading pnpm on a computer affects every project
  there that doesn't pin a version.
- **pnpm 12 waits a day** before it takes a newly published version, so the
  weekly update can be a day behind. That's a protection worth keeping.
