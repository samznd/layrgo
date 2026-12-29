# Plan: agents and docs know about several apps

## What's wrong today

`layrgo init shop --app web=website --app admin=dashboard`, made from master on
2026-12-30, tells an agent:

- that the client is in `frontend/`, and to read
  `frontend/node_modules/next/dist/docs/`; neither exists;
- that `make dev` serves `frontend :`, with no port;
- in the overview, that the project has one frontend, in Next.js;
- in the constitution, that the generated types are in
  `frontend/src/api/schema.gen.ts`; they're in `packages/api-client`.

## Design

### Files made for each project

`AGENTS.md`, Copilot's file, the constitution, the overview and decision 0001
are templates, so in a monorepo they name the project's own apps:

```text
## Apps

| App | Kind | Made with | `make dev` |
|---|---|---|---|
| `apps/web` | website | Next.js, Tailwind CSS | http://localhost:3001 |
| `apps/admin` | dashboard | React + Vite, shadcn/ui | http://localhost:5173 |

Where a change goes:

- one app's pages and features: that app, in `apps/<name>/src/`
- colours, corners and type, for every app: `packages/ui/src/theme.css`
- a dashboard component: `packages/ui/src/components/`
- the API: `api/openapi.yaml`, then `make generate`, which writes
  `packages/api-client/src/schema.gen.ts`
- code only one app uses stays in that app, even if another may need it later
```

- **The constitution** keeps its numbering. In a monorepo rule 5 names the
  right generated file, and rule 15 adds that an app never imports another app
  and a package never imports an app, which ESLint already checks. Where there's
  a dashboard, a rule says dashboards use the shadcn/ui components and websites
  use Tailwind CSS alone.
- **The overview** draws every app and lists the folders of `apps/<name>/` and
  `packages/`.
- **A project whose one app is a dashboard** gets one more line in `AGENTS.md`
  and the constitution: its components are in `frontend/src/components/ui/`.
- **Websites and API-only projects** get the files they get now.

### The `layrgo-frontend` skill

The skill is the same file in every project, so it says how to tell which one
it's in:

- `layrgo.yaml` has `frontend:`: one app, in `frontend/`.
- It has `apps:`: each app is in `apps/<name>/`. Read `kind` and `framework`
  for the app being changed.

Paths in the rules start at the app's folder (`src/features/<name>/`), so they
hold for both. New parts cover `packages/ui` and `packages/api-client`, the
commands for one app and for all, and dashboards: use the components that are
there, and add another with the shadcn command only when the change needs it. I'll
run that command in a real project of each layout before the skill names it. A
component that brings a new package needs approval, as any dependency does.

It also says that a change for both apps is made in each, with only what's
common moved to a package.

### Existing projects

`layrgo update agents` refreshes `AGENTS.md`, Copilot's file and the skills, and
backs up what it replaces. `specs/` belongs to the project, so it's never
rewritten. No release has made a monorepo or a dashboard yet, so nobody has the
wrong constitution.

## Units

### U1: The project's own files

- Criteria: AC-1, AC-2, AC-4, AC-5

The templates above. The test that checks every named path exists covers
monorepos and dashboards too, `packages/` included. Projects with no frontend
or one website are compared file by file with those made before the change.

### U2: The skill

- Criteria: AC-3
- Depends on: U1

`SKILL.md` and the walkthrough in `references/feature.md`. Paths are checked
against both layouts, and the shadcn command is run in both.

### U3: The docs

- Criteria: AC-6
- Depends on: U2

The project layout page shows both layouts; *Build a feature by hand* says where
its files are in a monorepo; the README's tree and the changelog.

## Risks

- **A longer `AGENTS.md`** is read on every task. The new section is about 20
  lines, only in monorepos, and the details stay in the skill.
- **Whether agents follow it** isn't proven by these tests. That's part 7,
  where an agent builds a feature in both apps.
