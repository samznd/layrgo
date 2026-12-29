# Plan: AI-DLC, Milestone 7 (a suggested layout for one app or several)

Status: **draft, waiting for the maintainer's approval** · Builds on M6, which
is done · Trimmed 2026-12-29: what a small project doesn't need moved to
[Later](#later-when-someone-needs-it)

## Why

`layrgo init` makes one shape: the Go API, and at most one frontend in
`frontend/`. Real projects often have more. A shop has the site customers
use and an admin panel, both talking to the same API. Those apps look alike
because they share buttons, forms, colours and the API client, and each copy
drifts from the others unless something holds them together.

Today someone in that position has to pick a layout, a workspace tool and a
way to share components on their own. This milestone has `init` ask which apps
the project has, suggest a layout that fits, say why, and build it.

It adds only what a second app needs. Projects with no frontend or one
frontend get no new folders, tools or settings, apart from a current pnpm.

## What it suggests

`init` asks for the apps the project has: a name, and Vite or Next.js for
each. It then suggests a layout, explains it in a few lines, and lets the
person accept it or go back and change the apps.

| The project has | Layrgo suggests | Why |
|---|---|---|
| No frontend | The API alone, as today | Nothing to share |
| One frontend | Today's layout: `backend/` and `frontend/` | A workspace adds tools that one app doesn't need |
| Two or more frontends | A monorepo: `apps/<name>` for each, and `packages/` for what they share | Shared code in one place, one version of each package, one command to check every app |

The backend is one service in all three, with a module for each part of the
business. For the monorepo, the choice and its reasons are written to
`specs/architecture/decisions/0002-repository-layout.md`, when the project
uses the workflow, so the people and agents who come later know why it looks
the way it does.

## The backend: the Standard Go Project Layout

The backend already follows the
[Standard Go Project Layout](https://github.com/golang-standards/project-layout)
and the Go team's own
[guide to organising a module](https://go.dev/doc/modules/layout). The layout
says it isn't an official standard and that it's too much for a small project,
so Layrgo uses one of its directories only when there's something to put in it.

| Directory | What goes there |
|---|---|
| `backend/cmd/server/` | A small `main` that only wires up code from `internal/` |
| `backend/internal/` | All the application's code, which other Go modules can't import |
| `api/` | The OpenAPI contract |
| `scripts/` | Scripts that keep the Makefile small |

No file moves. What this milestone adds is the check: `archtest` fails on a
`pkg/` or `src/` folder in the backend, or a `main` outside `cmd/`, and the
`layrgo-backend` skill says so. `docker-compose.yml` stays at the root, where
`docker compose` finds it.

## The monorepo

```text
shop/
├── api/openapi.yaml          the contract, as today
├── backend/                  the Go module, as today
├── apps/
│   ├── web/                  e.g. the customer site (Next.js)
│   └── admin/                e.g. the staff panel (Vite)
├── packages/
│   ├── ui/                   the design system: tokens, styles, components
│   └── api-client/           the client and types generated from the contract
├── pnpm-workspace.yaml       the workspace, with a catalog of shared versions
├── tsconfig.base.json        the settings every app and package extends
├── eslint.config.js          the rules, for every app and package
└── Makefile                  the same targets as today, over every app
```

- **`packages/ui`, the design system.** Design tokens (colours, spacing, type)
  as a Tailwind 4 theme, the global styles, and components built the way
  shadcn/ui builds them: the code lives in the repository and belongs to the
  project. It starts with only the components the notes example uses; the
  project adds the rest as it needs them.
- **`packages/api-client`.** The types are generated once from
  `api/openapi.yaml`, with the one `openapi-fetch` client, so every app calls
  the API the same way and `make check-generated` checks one file.
- **Shared settings are files at the root**, not a package. An app's own
  config is a few lines that extend them.
- **One version of each package.** pnpm's catalog in `pnpm-workspace.yaml`
  holds the versions, and every app and package refers to it, so they can't
  drift apart.
- **Rules, enforced.** An app never imports another app, and a package never
  imports an app; inside an app, M6's rules still hold. ESLint checks them.
- **The same commands.** `make dev` starts the backend and every app, each on
  its own port; `make lint`, `make test`, `make e2e` and `make check` cover
  every app and package. The checks in `layrgo.yaml` don't change.

## Scope and order

Each part is its own piece of work, recorded and completed with
`layrgo done`, in its own pull request.

1. **A current pnpm.** Templates, CI and the docs move from pnpm 8 to pnpm 12,
   with a `packageManager` field so everyone uses the same one. Catalogs need
   pnpm 9.5 or later. This helps single-app projects too, so it comes first.
2. **The layout check** in `archtest`, and the rule in the `layrgo-backend`
   skill.
3. **The monorepo, built by hand** with one Next.js and one Vite app, and
   checked as M6's frontends were, then turned into templates: `apps/`,
   `packages/ui`, `packages/api-client`, and the Makefile, scripts, CI,
   `.gitignore`, Dependabot and `layrgo.yaml` around them. The weekly update
   job covers the catalog.
4. **The questions and the suggestion** in the wizard, with flags for scripts
   (for example `--app web=nextjs --app admin=vite`), and the decision record.
5. **Agents and docs:** `AGENTS.md` and the `layrgo-frontend` skill say which
   app or package a change belongs in; the README, `init`'s page, the project
   layout page and the changelog.
6. **Evidence:** an integration test that makes a monorepo and runs
   `make check`, Cypress included, then a real feature built in one with
   `layrgo done`, written up.

Excluded: everything under Later, and a release.

## Done when

- `layrgo init` with two apps suggests the monorepo, says why, and writes the
  reasons to the decision record. With one app or none, it makes today's
  layout.
- `layrgo init shop --app web=nextjs --app admin=vite --database sqlite`
  makes a project where `make install && make check` passes, Cypress included,
  for both apps.
- A button changed in `packages/ui` changes in both apps; a contract change
  that one app's code doesn't match fails `make check`.
- ESLint fails on one app importing another, and on a package importing an
  app.
- `archtest` fails on a `pkg/` or `src/` folder, or a `main` outside `cmd/`.
- Projects with no frontend or one frontend come out as they do now, apart
  from pnpm 12 and the layout check.
- An agent following the skills adds a component to the design system and
  uses it in both apps, through `layrgo done`, without adding anything the
  request didn't need.

## Later, when someone needs it

Left out so that this milestone stays small. Each would be its own decision.

| Left out | What would bring it back |
|---|---|
| Several backend services, with an executable each under `cmd/` | A real project that has to deploy parts of its backend on their own. Modules already keep their boundaries, so nothing here gets in the way |
| `configs/` and `deployments/` | More than one file to put in them |
| `packages/config` | Settings that root files can't share |
| Turborepo | `make check` in a monorepo getting slow enough that skipping unchanged apps matters |
| A monorepo for one app | People asking for it |
| Moving an existing project to the monorepo | Projects made by Layrgo that gain a second app |
| Storybook | A design system too big to see in the apps |

Also not planned: separate repositories per app or service, publishing the
design system to npm, and mobile apps.

## Decisions to make

1. **Running tasks across the apps.** (a) pnpm workspaces alone: `pnpm -r`
   runs each script in every app and package. No extra tool, and every check
   runs every time. (b) Turborepo on top, which skips what hasn't changed: one
   more tool and settings file. **Recommended: (a)**; with two apps there's
   little to skip, and Turborepo can be added later without moving files.
2. **The design system.** (a) shadcn/ui's way: components copied into
   `packages/ui` and owned by the project, on Radix and Tailwind 4. (b) Only
   tokens and global styles, with each app writing its own components.
   **Recommended: (a)**, starting with what the notes example uses.
3. **pnpm 12 for existing projects.** (a) New projects only; projects made
   before keep their pnpm until someone moves them. (b) Also a command that
   moves an existing project. **Recommended: (a).**
4. **The release.** This milestone adds new choices and changes nothing in
   projects that already exist, so it would be v2.4.0, with its own
   authorization.
