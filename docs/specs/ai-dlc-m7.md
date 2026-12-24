# Plan: AI-DLC, Milestone 7 (a suggested layout for one app or several)

Status: **draft, waiting for the maintainer's approval** · Builds on M6 ·
Starts after M6's last parts are done

## Why

`layrgo init` makes one shape: the Go API, and at most one frontend in
`frontend/`. Real projects often have more. A shop has the site customers
use and an admin panel; a platform has a customer site, a panel for staff and
a point-of-sale screen, all talking to the same API. Those apps look alike
because they share buttons, forms, colours and the API client, and each copy
drifts from the others unless something holds them together.

Today someone in that position has to pick a layout, a workspace tool and a
way to share components on their own, and Layrgo can't help with any of it.
This milestone has `init` ask how many apps the project has, suggest a
layout that fits, say why, and build it: one repository, the apps in
`apps/`, and the code they share, a design system included, in `packages/`.

## What it suggests

`init` asks for the apps the project has (a name, and Vite or Next.js for
each) and whether the backend is one service or several. It then suggests a
layout, explains it in a few lines, and lets the person accept it or pick
another.

| The project has | Layrgo suggests | Why |
|---|---|---|
| No frontend | The API alone, as today | Nothing to share |
| One frontend | Today's layout: `backend/` and `frontend/` | A workspace adds tools that one app doesn't need |
| Two or more frontends | A monorepo: `apps/<name>` for each, and `packages/` for what they share | Shared code in one place, one version of each package, one command to check every app |
| Several backend services | One Go API with a module per service | Modules keep the boundaries (and a test enforces them) without the running cost of separate services; splitting one out later starts from a clean boundary |

The choice and its reasons are written to
`specs/architecture/decisions/0002-repository-layout.md`, so the people and
agents who come later know why the project looks the way it does.

## The monorepo

```text
shop/
├── api/openapi.yaml          the contract, as today
├── backend/                  the Go API, as today
├── apps/
│   ├── web/                  e.g. the customer site (Next.js)
│   └── admin/                e.g. the staff panel (Vite)
├── packages/
│   ├── ui/                   the design system: tokens, styles, components
│   ├── api-client/           the client and types generated from the contract
│   └── config/               shared TypeScript, ESLint and Prettier settings
├── pnpm-workspace.yaml       the workspace, with a catalog of shared versions
├── turbo.json                runs each task across apps and packages
└── Makefile                  the same targets as today, over every app
```

- **`packages/ui`, the design system.** Design tokens (colours, spacing, type)
  as a Tailwind 4 theme, the global styles, and components built the way
  shadcn/ui's monorepo setup builds them: the code lives in the repository and
  belongs to the project, and `npx shadcn add button`, run in an app, puts
  the component in `packages/ui`. Every app imports from
  `@<project>/ui`. It starts with the components the notes example needs.
- **`packages/api-client`.** The types are generated once from
  `api/openapi.yaml`, with the one `openapi-fetch` client, so every app calls
  the API the same way and `make check-generated` checks one file.
- **`packages/config`.** One TypeScript base, one ESLint config with the
  structure rules from M6, one Prettier config. An app's own config is a few
  lines that extend them.
- **One version of each package.** pnpm's catalog in `pnpm-workspace.yaml`
  holds the version of React, TanStack Query, Tailwind and the rest, and
  every app and package refers to it, so they can't drift apart. M6's weekly
  update job moves the catalog.
- **Rules, enforced.** An app never imports another app; packages never
  import apps; inside an app, M6's rules still hold. ESLint checks the first
  two the way it checks features today.
- **The same commands.** `make dev` starts the backend and every app, each on
  its own port; `make lint`, `make test`, `make e2e` and `make check` cover
  every app and package through Turborepo, which skips what hasn't changed.
  The checks in `layrgo.yaml` don't change.

## Scope

1. **pnpm on its latest version.** Templates, CI and the docs move from
   pnpm 8.8 to pnpm 12, with a `packageManager` field so everyone uses the
   same one. Catalogs need pnpm 9.5 or later, and pnpm 8 no longer gets fixes.
   This helps single-app projects too, so it comes first.
2. **The questions and the suggestion** in the wizard, with flags for scripts
   (for example `--app web=nextjs --app admin=vite`), the rules in the table
   above, and the decision record.
3. **The monorepo templates:** `apps/`, `packages/ui`, `packages/api-client`,
   `packages/config`, the workspace and Turborepo, built by hand first and
   checked as M6's frontends were, then turned into templates. The notes
   example appears in each app, using the shared packages.
4. **The rest of the project:** Makefile, scripts, CI, `.gitignore`,
   Dependabot and `layrgo.yaml` (an `apps` list next to today's
   `frontend.framework`).
5. **Agents:** `AGENTS.md` and the `layrgo-frontend` skill say which app or
   package a change belongs in, and how to add a component to the design
   system.
6. **Tests and evidence:** an integration test that makes a monorepo with one
   Vite and one Next.js app and runs `make check`, Cypress included; then a
   real feature built in such a project with `layrgo done`, written up.
7. **Docs:** the README, `init`'s page, the project layout page and the
   changelog.

Excluded: moving an existing project to the monorepo when it gains a second
app (a command for that would be its own milestone), separate repositories
per app, microservices, Storybook, publishing the design system as an npm
package, mobile apps, and a release.

## Order

1. pnpm 12, for the projects `init` already makes.
2. The suggestion: questions, flags, rules and the decision record, with the
   monorepo still refused until it's built.
3. The monorepo templates, built by hand and checked, then templated.
4. The project around them, and turning the monorepo on in `init`.
5. Agents, then docs, then the real feature and its write-up.

Each part is its own piece of work, recorded and completed with
`layrgo done`, in its own pull request.

## Done when

- `layrgo init` with two apps suggests the monorepo and says why; with one
  app it suggests today's layout; with several backend services it suggests
  one API with a module each, and writes the reasons to the decision record.
- `layrgo init shop --app web=nextjs --app admin=vite --database sqlite`
  makes a project where `make install && make check` passes, Cypress included,
  for both apps.
- A button changed in `packages/ui` changes in both apps; a contract change
  that one app's code doesn't match fails `make check`.
- ESLint fails on one app importing another, and on a package importing an
  app.
- Projects with no frontend or one frontend come out as they do now, apart
  from pnpm 12.
- An agent following the skills adds a component to the design system and
  uses it in both apps, through `layrgo done`.

## Decisions to make

1. **The workspace tool.** (a) pnpm workspaces with Turborepo, which
   shadcn/ui's monorepo setup also uses: small, and it skips tasks whose
   inputs haven't changed. (b) Nx: more features (generators, a project
   graph), and more to learn. (c) pnpm workspaces alone, running each script
   in every package. Simplest, but every check runs every time.
   **Recommended: (a).**
2. **The design system.** (a) shadcn/ui's way: components copied into
   `packages/ui` and owned by the project, on Radix and Tailwind 4, added with
   its CLI. (b) Only tokens and global styles, with each app writing its own
   components. (c) None. **Recommended: (a)**; it's the most common starting
   point for React design systems now, and nothing is locked behind a
   dependency.
3. **When to suggest the monorepo.** (a) From two frontend apps, keeping
   today's layout for one. (b) Always the `apps/` layout, even for one app,
   so there's one layout to learn and a second app needs no move. More tools
   for single-app projects. **Recommended: (a)**, with a flag to ask for the
   monorepo with one app.
4. **Several backend services.** (a) Always one Go API, with a module per
   service, explained in the decision record; microservices stay deferred.
   (b) Build microservices now. **Recommended: (a).**
5. **Storybook for the design system.** (a) Not now; components are tested
   with Vitest and seen in the apps. (b) Storybook in `packages/ui` from the
   start. **Recommended: (a)**; it's a large dependency to keep current, and
   can be its own decision once the design system has grown.
6. **pnpm 12 for existing projects.** (a) New projects only; projects made
   before keep their pnpm until someone moves them. (b) Also a command that
   moves an existing project. **Recommended: (a).**
7. **The release.** M6 is released first, as v2.3.0. This milestone adds new
   choices and changes no existing project's layout, so it would be v2.4.0,
   with its own authorization.
