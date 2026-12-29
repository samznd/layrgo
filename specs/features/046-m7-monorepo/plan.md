# Plan: a monorepo for several apps

## Design

Built by hand first, with a Next.js website (`web`) and a Vite dashboard
(`admin`). `make check` passes, Cypress included in both. The theme, contract
and import rules in the criteria were each tried on it, and both apps ran side
by side from one `make dev`.

- **The layout** is the one in `docs/specs/ai-dlc-m7.md`: `apps/`,
  `packages/ui`, `packages/api-client`, and the workspace files at the root.
- **`packages/api-client`** has the generated types and a function that makes
  the client. Each app keeps a short `src/lib/api-client.ts` that calls it with
  the app's own address, since a Next.js server reaches the API differently
  from a browser. The features' code is the same as in a one-app project.
- **`packages/ui`** has `theme.css` for every app, and `components.css` with
  `components/` for dashboards. A website imports only the theme. With no
  dashboard, the package has only the theme. shadcn's tool runs in
  `packages/ui` and adds components there.
- **The website uses the theme's colours** in the monorepo (`bg-primary`, where
  a one-app website has `bg-slate-900`), so both apps follow the theme.
- **Packages aren't built.** The apps compile their TypeScript directly.
- **One version of each package.** `pnpm-workspace.yaml` has a catalog, and
  every `package.json` says `catalog:`. `pnpm add` uses the catalog's version
  when there is one. No package is new to Layrgo's templates.
- **One lockfile template.** The lockfile depends on which apps a project has.
  Layrgo ships one made for all four kinds of app, and keeps the parts a
  project's apps need. For four different combinations the result was byte for
  byte what pnpm writes.
- **Ports.** Next.js apps start at 3001 and Vite apps at 5173, each taking the
  next free one, in the order they're listed.
- **Checks.** `make test` also builds each Next.js app, as today. `make e2e`
  starts the backend and every app, then runs each app's Cypress tests in turn.
  Both apps use one test database.
- **`layrgo.yaml`** gets an `apps:` list, with each app's name, kind and
  framework, in place of `frontend:`. Projects with one frontend or none keep
  `frontend:`. An older Layrgo refuses a file with `apps:`, which is safer than
  misreading it.
- **The templates.** An app is made from the same `frontend-*` and
  `dashboard-*` templates as a one-app project. A `monorepo/` folder has the
  root files and packages, and the few app files that differ.

`layrgo init` doesn't offer it yet, and `AGENTS.md`, the skills, the
constitution and the docs still describe one frontend: those are parts 5 and 6.
The decision record is part 5.

## Units

### U1: The apps, in the options and layrgo.yaml

- Criteria: AC-6

A list of apps with a name, kind and framework, in `fullstack.Options`, the
scaffold's config and `layrgo.yaml`. Names are checked: lowercase, usable as a
folder and package name, and no two the same. Tests cover reading and writing
the file, and that existing projects' output is unchanged.

### U2: The monorepo's templates

- Criteria: AC-1, AC-2, AC-3, AC-4, AC-5
- Depends on: U1

The `monorepo/` templates, the lockfile, and the Makefile, scripts, CI,
`.gitignore`, `.gitattributes` and Dependabot for several apps. The integration
test makes two projects, which cover all four kinds of app, and runs
`make check` in each. It also breaks each import rule and checks that ESLint
fails.

### U3: Weekly updates

- Criteria: AC-7
- Depends on: U2

`scripts/update-frontend.sh` updates the catalog and the lockfile too. A test
checks that the monorepo and the one-app projects use the same versions.

## Risks

- **The lockfile's format could change** in a later pnpm. Projects pin pnpm, and
  the integration test installs with `--frozen-lockfile`, so a change would fail
  there first.
- **The integration test gets slower**, by about a minute for each monorepo. It
  makes two, not one for every combination.
- **The two apps repeat the notes example**, each with its own test stand-in for
  the API. They're examples to replace, so sharing them would only add a package.
