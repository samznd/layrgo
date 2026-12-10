---
name: layrgo-frontend
description: Stack knowledge for the React + TypeScript frontend of a Layrgo full-stack project (frontend/). Feature folders, the generated OpenAPI client, data fetching with TanStack Query, forms, routing, and the test and lint commands for the chosen preset. Load it before planning, implementing or verifying any frontend change.
---

# Layrgo frontend (React + TypeScript)

Check `frontend.framework` and `frontend.preset` in `layrgo.yaml`. This skill
describes the **Vite + recommended** preset. With the **minimal** preset only
TypeScript, the generated client, Vitest and ESLint are given; use what
`package.json` lists and don't add libraries the plan doesn't name.

## Layout

```
frontend/src/
├── api/schema.gen.ts      GENERATED from api/openapi.yaml. Never edit.
├── shared/
│   ├── api/               the one client instance (`api`), types, toError
│   └── test/              test setup and helpers (renderWithQuery, jsonResponse)
├── features/<name>/       one folder per feature
│   ├── index.ts           the feature's public surface
│   ├── queries.ts         TanStack Query hooks: the only place that calls `api`
│   ├── schema.ts          Zod schemas for forms, mirroring the contract
│   ├── *Page.tsx, *.tsx   components
│   └── *.test.tsx         tests next to what they test
├── router.tsx             route table (TanStack Router, code-based)
└── main.tsx
```

`features/notes` is the reference; [feature.md](references/feature.md) walks
through adding one.

## Rules (checked where noted)

1. **Never call `fetch`**, `axios` or `openapi-fetch` directly in features or
   components. Use `api` from `@/shared/api` inside a query hook.
   *Checked:* ESLint.
2. **Never edit `src/api/`.** Change `api/openapi.yaml`, run `make generate`.
   *Checked:* `make check-generated`.
3. A feature imports other features only through their `index.ts`. Code two
   features need moves to `shared/`.
4. Server state lives in TanStack Query, not in `useState` or context. After a
   mutation, invalidate the affected query keys.
5. Forms: React Hook Form + `zodResolver`, with a Zod schema whose limits match
   the contract. Use `mutate` with `onSuccess`, not `mutateAsync` without a
   `catch`, so failures show in the UI instead of becoming unhandled errors.
6. Show the server's `message` from error responses (`toError` keeps it);
   never show raw exceptions.
7. Styling: Tailwind classes in the component. No new CSS files without a
   reason in the plan.
8. TypeScript is strict. No `any`, no non-null `!` (ESLint flags it).

## Commands (from `frontend/`, or `make` targets at the root)

```bash
pnpm typecheck        # tsc --noEmit
pnpm lint             # ESLint + Prettier check
pnpm format           # Prettier write
pnpm test             # Vitest + Testing Library, once
pnpm build            # type check + production build
pnpm e2e              # Cypress; needs the stack running; prefer `make e2e`
```

At the root: `make generate`, `make check-generated`, `make lint`, `make test`,
`make e2e` (starts a throwaway backend and the dev server, runs Cypress).

A frontend change is done when `make lint` and `make test` pass; when it
changes a user flow that crosses the API, `make e2e` too.

## Testing patterns

- Stub the network, not the client: `vi.stubGlobal("fetch", vi.fn(async () =>
  jsonResponse(body, status)))`. The client looks `fetch` up on every call.
- Render with `renderWithQuery(<Component />)` for a fresh, non-retrying query
  client. Components that use `Link` need a router; test them through a page
  rendered with `createRouter` and `createMemoryHistory`, or test the inner
  component without the link.
- Query by role and label (`getByRole("button", { name: "Add note" })`,
  `getByLabelText("Title")`), not by class or test id. Cypress tests may use
  `data-testid` for lists.
