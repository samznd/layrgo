---
name: layrgo-frontend
description: Stack knowledge for the React + TypeScript apps of a Layrgo full-stack project, with React + Vite or Next.js, whether it has one (frontend/) or several (apps/ and packages/). Which app or package a change belongs in, feature folders, shadcn/ui components for dashboards, the generated OpenAPI client, data fetching with TanStack Query, forms, routing, the rules ESLint enforces, and the test and lint commands. Load it before planning, implementing or verifying any frontend change.
---

# Layrgo frontend (React + TypeScript)

## Which project this is

Look in `layrgo.yaml`:

- **`frontend:`** means one app, in `frontend/`.
- **`apps:`** means several. Each is in `apps/<name>/`, and what they share is in
  `packages/`. Read [Several apps](#several-apps) too.

Then check two things about the app you're changing:

- **`framework`**: `vite` (React + Vite, an app that runs in the browser) or
  `nextjs` (Next.js, pages rendered on a server). They share the layout, the
  rules and most of the notes feature, and differ in how pages and routes are
  written.
- **`kind`**: `dashboard` is built from shadcn/ui components; read
  [Dashboards](#dashboards). `website`, or no `kind`, is styled with Tailwind CSS
  alone.

Paths below start at the app's folder, `frontend/` or `apps/<name>/`.

## Layout

```
src/
├── api/schema.gen.ts         GENERATED from api/openapi.yaml. Never edit. (One app only)
├── app/                      pages and routes; composes features
├── features/<name>/          one folder per feature
│   ├── api/                  one file per call: get-notes.ts, create-note.ts
│   └── components/           note-form.tsx, notes-list.tsx, and their tests
├── lib/                      shared: api-client.ts (the one client), react-query.ts
├── config/                   shared: env.ts (Next.js only)
└── testing/                  shared: setup.ts, render.tsx, mocks/ (MSW)
```

`features/notes` is the reference; [feature.md](references/feature.md) walks
through adding one.

## Rules (checked where noted)

1. **Code flows one way:** shared code (`lib`, `config`, `testing`,
   `components`, `hooks`, `utils`, `types`), then features, then `app/`. A
   feature imports shared code and its own files; it never imports another
   feature or `app/`. Shared code never imports a feature. Something two
   features need moves to shared code, or `app/` composes them. *Checked:*
   ESLint (`boundaries/dependencies`).
2. **File and folder names are kebab-case** (`note-form.tsx`), and there are
   no `index.ts` files that only re-export: import the file itself.
   *Checked:* ESLint (`check-file`).
3. **Never call `fetch`**, `axios` or `openapi-fetch` directly. Every call goes
   through `api` from `@/lib/api-client`, inside a feature's `api/` file.
   *Checked:* ESLint.
4. **Never edit `schema.gen.ts`.** Change `api/openapi.yaml`, run `make generate`.
   *Checked:* `make check-generated`.
5. Each call's file declares everything about it: the fetcher, its query
   options (`notesQuery()`), the hook (`useNotes`), and for a mutation, the
   Zod input schema. Pages and components import from there.
6. Server state lives in TanStack Query, not in `useState` or context. Read it
   with `useSuspenseQuery` inside a `<Suspense>` boundary. After a mutation,
   invalidate the affected query keys.
7. Forms: React Hook Form + `zodResolver`, with a Zod schema whose limits match
   the contract. Use `mutate` with `onSuccess`, not `mutateAsync` without a
   `catch`, so failures show in the UI instead of becoming unhandled errors.
8. Show the server's `message` from error responses (`toError` keeps it);
   never show raw exceptions.
9. Styling: Tailwind classes in the component; a dashboard uses its shadcn/ui
   components first. TypeScript is strict: no
   `any`, no non-null `!`.

## Several apps

| What changes | Where |
|---|---|
| One app's pages and features | `apps/<name>/src/` |
| Colours, corners and type, for every app | `packages/ui/src/theme.css` |
| A shadcn/ui component, for the dashboards | `packages/ui/src/components/` |
| The API's types | `api/openapi.yaml`, then `make generate`, which writes `packages/api-client/src/schema.gen.ts` |
| A name for one of those types | `packages/api-client/src/client.ts`, passed on by each app's `src/lib/api-client.ts` |

- **A change for one app stays in that app.** When a request names no app and the
  answer isn't clear, ask which one it's for.
- **A change for several apps is made in each**, in its own feature folder, with
  its own styling. Move something to a package only when the apps already need
  the same code.
- **An app never imports another app, and a package never imports an app.**
  *Checked:* ESLint (`boundaries/dependencies`).
- A change in `packages/` reaches every app that uses it, so check them all with
  `make lint` and `make test`.
- Versions are in `pnpm-workspace.yaml`, under `catalog`; a `package.json` says
  `"catalog:"`.

## Dashboards

The components are the project's own code: in `src/components/ui/` with one app,
imported from `@/components/ui/<name>`; in `packages/ui/src/components/` with
several, imported from `@repo/ui/components/<name>`.

- Build screens from the components that are there. Use Tailwind classes for
  layout around them, and the theme's colours (`bg-muted`,
  `text-muted-foreground`), not fixed ones.
- When a screen needs a component that isn't there, add only that one. From
  `frontend/` or `packages/ui/`, look at what it brings, then add it:

  ```bash
  pnpm dlx shadcn@latest add badge --dry-run
  pnpm dlx shadcn@latest add badge --yes
  ```

  A package under "Dependencies" that `package.json` doesn't have is a new
  dependency, which a person approves first. Pin its exact version. Don't use
  `--overwrite`: the project may have changed its components.
- Forms put each input in a `Field` with its `FieldLabel` and `FieldError`, as
  `note-form.tsx` does.
- A website never imports these components.

## React + Vite

- Routes are in `src/app/router.tsx` (TanStack Router, code-based), and each
  page in `src/app/routes/`. A route's `loader` starts its queries with
  `context.queryClient.ensureQueryData(...)`, so data loads before the page
  renders; a missing record throws `notFound()`.
- Page components read params with `getRouteApi("/path/$id").useParams()`.

## Next.js

- Read the docs that ship with the installed version before writing Next.js
  code: `node_modules/next/dist/docs/`. They differ from older versions you
  may know (for example, an error page gets `retry`, and `params` is a
  Promise).
- Pages in `src/app/` are Server Components. A page loads its data on the
  server, inside `<Suspense>`, with a query client from `makeQueryClient()`:
  `await queryClient.fetchQuery(notesQuery())`, then passes
  `dehydrate(queryClient)` to a `<HydrationBoundary>` around the client
  component that reads the same query. Cache Components is on, so data that
  isn't cached has to load inside `<Suspense>`; `next build` fails otherwise.
- Components that use hooks or state start with `"use client"`.
- The browser calls `/api`, which `next.config.ts` forwards to the Go server;
  the server calls the Go server directly, at `BACKEND_URL`.
- No Server Actions: the Go API is the only backend.

## Commands

At the root, for every app: `make generate`, `make check-generated`, `make lint`,
`make test`, `make e2e` (starts a throwaway backend and each app, runs Cypress).

With one app, from `frontend/`:

```bash
pnpm typecheck        # TypeScript, the app and the Cypress tests
pnpm lint             # ESLint + Prettier check
pnpm format           # Prettier write
pnpm test             # Vitest + Testing Library, once
pnpm build            # production build
pnpm e2e              # Cypress; needs the stack running; prefer `make e2e`
```

With several, from the root:

```bash
pnpm exec nx run @repo/<name>:test        # or typecheck, or build; one app
pnpm lint                                 # ESLint + Prettier check, everything
pnpm format                               # Prettier write, everything
```

Nx skips what hasn't changed and shows the earlier result.

pnpm 12 is pinned in `package.json`. If a new package needs its install script,
`pnpm install` fails and names it: ask the person before adding it to
`allowBuilds` in `pnpm-workspace.yaml`.

A frontend change is done when `make lint` and `make test` pass; when it
changes a user flow that crosses the API, `make e2e` too. `layrgo done` runs only
the checks in `layrgo.yaml`, which don't include `make e2e`, so run it yourself.

## Testing patterns

- Tests talk to MSW, not to a stubbed `fetch`. `src/testing/mocks/handlers.ts`
  answers as the contract does, from an in-memory list that each test starts
  empty; `resetNotes(...)` seeds it. A test that needs another answer adds a
  handler with `server.use(http.post(...))`. An unexpected request fails the
  test.
- Render with `renderWithQuery(<Component />)` for a fresh, non-retrying query
  client inside a `<Suspense>` boundary. With Vite, test pages through the real
  router: `createAppRouter(queryClient, createMemoryHistory(...))`, as
  `src/app/routes/notes.test.tsx` does. With Next.js, test client components
  directly; async Server Components are covered by Cypress.
- Query by role and label (`getByRole("button", { name: "Add note" })`,
  `getByLabelText("Title")`), not by class or test id. Cypress tests may use
  `data-testid` for lists.
- Every Cypress test in a `make e2e` run uses the same database, one app after
  another. Give each test's data its own names, and undo anything that changes
  what other tests see, such as the order of a list.
