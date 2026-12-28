# Plan: AI-DLC, Milestone 6 (a Next.js frontend for new projects)

Status: **authorized 2026-12-24**, for this milestone only, with the
recommended answer to each decision. All six parts are built; one done-when
point, the weekly job's first pull request, is open
([results](../sdd/m6-results.md)) · Builds on v2.2.1 ·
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

## What "current" and "best practice" mean here

The frontend has to start on the latest Next.js and stay there, and follow
practices other teams would recognise. Three sources, in this order:

1. **Next.js's own docs** for the version in use. They ship inside the
   package (`node_modules/next/dist/docs`), so the code, the skill and any
   agent read the docs that match the installed version, not older ones from
   memory. Today that's Next.js 16.5.3, which gets a release about every
   week.
2. **[bulletproof-react](https://github.com/alan2207/bulletproof-react)** for
   how the code is organised: feature folders, one API client, API calls
   declared next to the hooks that use them, integration tests first, and
   rules ESLint enforces. Its own Next.js example is still on Next 14 and
   React 18, so this plan takes its structure and rules, not its versions.
3. **[Airbnb's style guide](https://github.com/airbnb/javascript)** for
   naming and code style, where a tool can check it. Its ESLint config only
   supports ESLint 7 and 8 and has had open requests for ESLint's current
   config format since 2023, so the project doesn't depend on it. The parts
   it covers come from `eslint-config-next` (React, hooks, accessibility and
   Next's own rules), typescript-eslint's type-checked rules, and Prettier.

## Scope

1. **`--frontend nextjs`** in `layrgo init`, in the wizard and in
   `layrgo.yaml` (`frontend.framework: nextjs`). Vite stays the default and
   recommended choice for apps; the wizard says when to pick Next.js: pages
   that need to be found in search or render before JavaScript runs.
2. **The Next.js frontend**, in `frontend/`, built around the same notes
   feature and contract as the Vite one, on the latest Next.js, React 19,
   TypeScript in strict mode, Tailwind and pnpm.

   ```text
   frontend/src/
     app/                    routes, layouts and providers; composes features
       layout.tsx            root layout
       providers.tsx         TanStack Query, the one client-side provider
       page.tsx              the notes list (Server Component)
       notes/[noteId]/page.tsx
       error.tsx, not-found.tsx, loading.tsx
     features/notes/
       api/                  get-notes.ts, get-note.ts, create-note.ts:
                             each declares its request, types and hook
       components/           notes-list.tsx, note-form.tsx, ...
     components/ui/          shared components, used by any feature
     lib/                    api-client.ts (the one openapi-fetch client),
                             react-query.ts
     config/                 env.ts (environment, checked with Zod), paths.ts
     testing/                test setup and MSW handlers built from the contract
   ```

   - **Reading data:** pages are Server Components that fetch from the Go API
     on the server, so they arrive with their content. The server reads the
     API's address from `BACKEND_URL`.
   - **Changing data:** the form is a Client Component with React Hook Form,
     Zod and a TanStack Query mutation, posting to `/api`, which
     `next.config.ts` rewrites to the Go server. After saving, it refreshes
     the server-rendered list.
   - **One contract:** the client's types are generated from
     `api/openapi.yaml` with `openapi-typescript`, and every call goes through
     the one `openapi-fetch` client. No Server Actions and no second backend.
   - **Rules ESLint enforces**, as bulletproof-react does: a feature can't
     import from another feature; code flows one way (shared code, then
     features, then `app/`); file names are kebab-case; imports use `@/`; no
     barrel files (`index.ts` re-exports).
   - **Tests:** integration tests first, with Vitest, Testing Library and
     MSW answering from the contract, so tests don't stub `fetch` by hand.
     Async Server Components, which Vitest can't render yet, are covered
     end to end.
3. **Staying on the latest versions.** Layrgo's templates pin exact versions,
   with a lockfile, so every project made by one Layrgo release is the same
   and its checks are known to pass. Two things keep those versions current:
   - In Layrgo's own repository, a weekly job moves the templates to the
     latest Next.js, React and the other packages, makes a project, runs
     `make check` with the end-to-end tests, and opens a pull request when it
     passes. A failure means a release broke something, which is worth
     knowing before users find it.
   - Each project made with `init` gets `.github/dependabot.yml`, so the
     project's own dependencies keep getting update pull requests after it
     leaves Layrgo, each one run through the project's checks.
4. **The rest of the project knows about it.** The Makefile (`install`,
   `dev`, `generate`, `check-generated`, `lint`, `test`, `e2e`, `check`),
   `scripts/dev.sh` and `scripts/e2e.sh` work with either frontend. The Go
   server stays on :3000; the Next.js dev server runs on :3001. The checks in
   `layrgo.yaml` don't change, because they call `make`.
5. **Agents know about it.** `AGENTS.md` and the `layrgo-frontend` context
   skill describe the Next.js frontend when the project has one: the folder
   rules, where Server and Client Components go, that data comes from the Go
   API, and that Next.js's docs are in `node_modules/next/dist/docs`, to be
   read before writing Next.js code.
6. **Tested like the Vite frontend.** Render tests for every combination,
   and an integration test that makes a Next.js project and runs
   `make check`, end-to-end tests included, locally and in Layrgo's CI.
7. **Docs.** The README, `init`'s page, the layrgo.yaml page, the project
   layout page and `what-works-today` describe the choice; the changelog's
   Unreleased section gets the feature.

Excluded: moving an existing project from Vite to Next.js, authentication,
Storybook, a production Docker image for the frontend, deploying, and a
release. Each would be its own decision.

## Order

1. Config and CLI: accept `nextjs`, and fail clearly on anything not built.
2. The Next.js templates with the notes feature, the folder rules and the
   tests, rendering for both databases.
3. Makefile and scripts for either frontend, then the integration test, in CI
   too.
4. The weekly update job, and `dependabot.yml` in new projects.
5. Agent files and the context skill.
6. Docs, then one real feature in a project made with `--frontend nextjs`,
   built with `layrgo done`, written up as evidence.

Each part is its own piece of work, recorded and completed with
`layrgo done`, in its own pull request.

## Done when

- `layrgo init shop --database sqlite --frontend nextjs` makes a project on
  the latest stable Next.js where `make install && make check` passes, the
  end-to-end tests included, on macOS and in CI.
- The notes page's HTML, fetched without JavaScript, already lists the notes.
- `make check-generated` fails when the contract changes and the frontend's
  generated types don't.
- ESLint fails on a cross-feature import, an import against the one-way flow,
  a file name that isn't kebab-case, and a barrel file.
- The weekly job has opened at least one passing update pull request.
- An agent following the skills adds a feature to the Next.js frontend in
  the right places, with tests, through `layrgo done`.
- The docs no longer call Next.js planned.

## Decisions to make

1. **How pages get their data.** (a) Server Components fetch from the Go API
   on the server, and the form uses TanStack Query in the browser. Pages
   arrive with content, which is why someone picks Next.js. (b) Every page is
   a Client Component, as in Vite. Simpler, but then there's little reason
   to choose Next.js. (c) A static export. No server, but no rewrites, and
   pages built once can't show new notes. **Recommended: (a).**
2. **Server Actions.** (a) Not used: the Go API is the only backend, and the
   contract describes every call. (b) The form posts through a Server
   Action. **Recommended: (a)**, so there's one place where the API is
   defined.
3. **End-to-end tests.** (a) Cypress, as the Vite frontend uses, so both
   frontends test the same way. (b) Playwright, which bulletproof-react and
   Next.js's docs both cover, and which runs several browsers. **Recommended:
   (a)** for now; moving both frontends to Playwright would be its own
   change.
4. **The Vite frontend's conventions.** bulletproof-react's rules
   (kebab-case files, no barrel files, the one-way imports) differ from what
   the Vite frontend does today (`NotesPage.tsx`, `features/notes/index.ts`).
   (a) Bring the Vite frontend in line in this milestone, so both frontends
   follow one set of rules and can share the notes code; new Vite projects
   then differ from v2.2.1's. (b) Leave Vite as it is, and share nothing.
   **Recommended: (a).**
5. **Keeping versions current.** (a) Exact versions in the templates,
   updated by the weekly job, plus Dependabot in new projects. (b) `init`
   installs whatever is newest on npm at that moment. Always newest, but a
   release that breaks something breaks `init` for everyone, with nothing
   tested first. **Recommended: (a).**
6. **Ports.** (a) Go on :3000 and Next.js on :3001. (b) Move Go to :8080 and
   give Next.js :3000, its default; that changes every existing project's
   docs and scripts. **Recommended: (a).**
7. **Production output.** (a) `output: "standalone"`, so the build runs with
   plain `node`, and a docs page on running it, with no Dockerfile. (b) Also
   a Dockerfile and a compose service. **Recommended: (a)**; Docker is a
   separate decision about deployment.
8. **The release.** This adds a choice to `init`, and with decision 4 (a)
   changes new Vite projects too, so it would be **v2.3.0**, with its own
   authorization once the milestone is done.
