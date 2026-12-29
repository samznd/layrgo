# Plan: Nx runs a monorepo's tasks

## Design

This replaces decision 1 in `docs/specs/ai-dlc-m7.md`, which chose pnpm
workspaces alone. The maintainer asked for Nx on 2026-12-30.

### Nx on top, pnpm underneath

Nx runs tasks. It doesn't install or link packages: its docs leave that to the
package manager, and recommend a workspace like the one Layrgo makes. So
`pnpm-workspace.yaml`, its catalog and the `workspace:*` links stay, and the
folders don't move. Nx can also link packages with TypeScript path aliases and
no workspace, which its docs advise against for new projects.

### What a project gets

- **One new package**, `nx` (24.2.1 today, MIT), pinned in the catalog. The Nx
  plugins (`@nx/next`, `@nx/vite`, `@nx/eslint`) aren't needed: Nx runs the
  scripts each app already has.
- **`nx.json`** says which tasks to cache, and what each depends on.
- **The root's scripts** call Nx: `nx run-many -t typecheck`, and the same for
  `test`. `make test` also builds the Next.js apps through Nx.
- **`nx affected -t test`** runs only what a change affects. It's there to use;
  `make check` still covers everything.
- **Off by default:** usage data (`analytics: false`) and Nx Cloud
  (`neverConnectToCloud: true`). Nx's install script isn't allowed to run, and
  Nx works without it.

### What stays outside Nx

- **ESLint and Prettier** run once, from the root. When ESLint ran in each app's
  folder, it stopped reporting imports from one app to another, with no error.
- **The Go backend.** Go caches its own builds and tests, and the Makefile runs
  them.
- **Cypress and `make dev`**, which need the whole stack running.

### Tried on a project Layrgo made

| | Time |
|---|---|
| Type checks and tests, today | 8 s |
| Type checks, lint, tests and builds with Nx, first run | 17 s |
| The same again, nothing changed | under 1 s |

A change to the contract, the theme, the lockfile or `BACKEND_URL` reran what
depends on it. A Next.js build restored from the cache starts and serves pages.

## Units

### U1: Nx in the monorepo's templates

- Criteria: AC-1, AC-2, AC-3, AC-4, AC-5, AC-7

`nx.json`, the scripts, the Makefile, `scripts/e2e.sh`, `.gitignore`, the
lockfile, and decision 1 in the milestone's plan. The integration test for the
two monorepos also checks the cache: what reruns after each change, and what
doesn't.

### U2: Weekly updates

- Criteria: AC-6
- Depends on: U1

The update script takes catalog versions from the one-app projects, which don't
have Nx, so it looks up Nx's own latest version.

## Risks

- **A result from the cache can be wrong** if a task depends on something
  `nx.json` doesn't name. The tests cover what these projects depend on today. A
  new environment variable that a build reads has to be added to `nx.json`.
- **`layrgo done` can record a pass that came from the cache.** The cache is
  shared by every checkout on a computer, so the same code isn't tested twice.
  CI starts without a cache and runs everything.
- **Size.** Nx adds about 55 MB to `node_modules`.
- **It speeds up little in a small project.** A new project's type checks and
  tests take 8 seconds without Nx.
