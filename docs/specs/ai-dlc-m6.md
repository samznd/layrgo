# Plan: AI-DLC, Milestone 6 (a Next.js frontend for new projects)

Status: **draft, waiting for the maintainer's approval** · Builds on v2.2.1 ·
Listed under "Later, not yet planned" in the README's roadmap

## Why

`layrgo init` can start a project with a Go API and, optionally, a React +
Vite frontend. `--frontend nextjs` has been listed as planned since the first
SDD phase, and the docs say "planned, with no date".

Two things make it worth doing now:

- Most of the maintainer's own frontends are Next.js: the portfolio site and
  several client projects. A Layrgo that starts only Vite projects doesn't
  match the projects it would actually be used for.
- Vite makes a single-page app. A site that has to do well in search, or
  show content before JavaScript runs, needs pages rendered on a server.
  `what-works-today` lists that as not possible yet.

`layrgo adopt` already works in existing Next.js repositories (the portfolio
uses it), so this milestone is only about new projects made with
`layrgo init`.

## Scope

1. **`--frontend nextjs`** in `layrgo init`, in the wizard and in
   `layrgo.yaml` (`frontend.framework: nextjs`). Vite stays the default and
   recommended choice for apps; the wizard says when to pick Next.js (pages
   that need to be found in search or render before JavaScript runs).
2. **The Next.js frontend**, in `frontend/`, built around the same notes
   feature and the same contract as the Vite one:
   - Next.js 16 with the App Router, React 19, TypeScript, Tailwind, pnpm,
     and every version pinned, with a lockfile, as the Vite frontend is.
   - The notes list is a Server Component that fetches from the Go API on the
     server, so the page arrives with its content. The note page is one too.
   - The form to add a note is a Client Component with React Hook Form, Zod
     and TanStack Query, as in Vite, posting through `/api`.
   - The typed client comes from `api/openapi.yaml` through
     `openapi-typescript` and `openapi-fetch`, as in Vite. The server side
     reads the API's address from `BACKEND_URL`; the browser side calls
     `/api`, which `next.config.ts` rewrites to the Go server.
   - Vitest and Testing Library for components, Cypress for the same
     end-to-end notes flow, ESLint (Next's flat config) and Prettier.
3. **The rest of the project knows about it.** The Makefile (`install`,
   `dev`, `generate`, `check-generated`, `lint`, `test`, `e2e`, `check`),
   `scripts/dev.sh` and `scripts/e2e.sh` work with either frontend. The Go
   server stays on :3000; the Next.js dev server runs on :3001. The checks in
   `layrgo.yaml` don't change, because they call `make`.
4. **Agents know about it.** `AGENTS.md` and the `layrgo-frontend` context
   skill describe the Next.js frontend when the project has one: where pages,
   Server Components and Client Components go, and that data comes from the
   Go API, not from Server Actions or a second backend.
5. **Tested like the Vite frontend.** Render tests for every combination,
   and an integration test that makes a Next.js project and runs `make
   check`, Cypress included, locally and in Layrgo's CI.
6. **Docs.** The README, `init`'s page, the layrgo.yaml page, the project
   layout page and `what-works-today` describe the choice; the changelog's
   Unreleased section gets the feature.

Excluded: moving an existing project from Vite to Next.js, Server Actions,
authentication, a production Docker image for the frontend, deploying, and
a release. Each would be its own decision.

## Order

1. Config and CLI: accept `nextjs`, and fail clearly on anything not built.
2. The Next.js templates, with the notes feature, rendering for both
   databases.
3. Makefile and scripts for either frontend, then the integration test, in CI
   too.
4. Agent files and the context skill.
5. Docs, then one real feature in a project made with `--frontend nextjs`,
   built with `layrgo done`, written up as evidence.

Each part is its own piece of work, recorded and completed with
`layrgo done`, in its own pull request.

## Done when

- `layrgo init shop --database sqlite --frontend nextjs` makes a project
  where `make install && make check` passes, Cypress included, on macOS and
  in CI.
- The notes page's HTML, fetched without JavaScript, already lists the notes.
- `make check-generated` fails when the contract changes and the frontend's
  generated types don't.
- A Vite project made by this version is byte-for-byte what v2.2.1 makes,
  apart from anything the decisions below change on purpose.
- An agent following the skills adds a feature to the Next.js frontend in
  the right places, with tests, through `layrgo done`.
- The docs no longer call Next.js planned.

## Decisions to make

1. **How pages get their data.** (a) Server Components fetch from the Go API
   on the server, and the form uses TanStack Query in the browser. Pages
   arrive with content, which is why someone picks Next.js. (b) Every page is
   a Client Component, as in Vite. Simpler, but then there's little reason to
   choose Next.js. (c) A static export (`output: "export"`). No server, but
   no rewrites, and pages built once can't show new notes. **Recommended:
   (a).**
2. **Server Actions.** (a) Not used: the Go API is the only backend, and the
   contract describes every call. (b) The form posts through a Server
   Action. **Recommended: (a)**, so there's one place where the API is
   defined.
3. **Ports.** (a) Go on :3000 and Next.js on :3001. (b) Move Go to :8080
   and give Next.js :3000, its default. That changes every existing project's
   docs and scripts. **Recommended: (a).**
4. **Production output.** (a) `output: "standalone"` in `next.config.ts`, so
   the build can run with plain `node`, and a docs page on running it, with
   no Dockerfile. (b) Also add a Dockerfile and a compose service. **Recommended:
   (a)**; a Docker setup is a separate decision about deployment.
5. **What's shared with Vite.** (a) Two separate template trees under
   `files/frontend-vite` and `files/frontend-next`, sharing nothing, so each
   reads plainly. (b) Share the files that are the same (the API client, the
   Zod schema, the form, its test) and keep only the differences apart.
   **Recommended: (b)**, so a fix to the shared notes code reaches both.
6. **The release.** This adds a choice to `init` and changes nothing that
   exists, so it would be **v2.3.0**, with its own authorization once the
   milestone is done.
