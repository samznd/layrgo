# M7: an agent adds a feature to a project with two apps

Part 7 of the [M7 plan](../specs/ai-dlc-m7.md), run on 2026-12-31: a fresh agent
adds one feature that needs the database, the API and both apps, through
`layrgo done`. The plan's other done-when points are checked below.

## The setup

- The project: `layrgo init shop --database sqlite --app web=website --app
  admin=dashboard`, made with the released v2.4.0, on macOS. The website is
  Next.js, and the dashboard React + Vite. `make check` passed before the trial.
- The agent: a Claude Code subagent. It was told to read `AGENTS.md`, follow the
  project's instructions, and stop if they asked for a person's approval. It got
  no hint about where code goes, shadcn/ui or Tailwind CSS.
- The request: "Let me pin notes in the admin, and show the pinned ones first on
  the website."

## What it did

**It planned first, and stopped.** It chose `sdd-standard`, recorded five
criteria and two risks (`api-contract`, and `logins`, since the project has no
sign-in and anyone who can reach the API could pin), wrote a plan with two units,
and wrote no code until the maintainer approved it with `layrgo spec approve`.

**Then it built the two units.** Each was completed by one `layrgo done`, and all
the checks passed the first time.

| Where | What changed |
|---|---|
| `api/openapi.yaml` | A `pinned` field, and `PUT` and `DELETE /notes/{id}/pin`, as in the plan |
| `backend/internal/modules/notes/` | A migration that adds the column, and pinning in the repository, service and handler |
| `apps/admin/` | A button on each row, from the shadcn/ui `Button` in `packages/ui`, with one file per call in `features/notes/api/` |
| `apps/web/` | Only comments and tests. The API decides the order, so the website already shows it |
| Tests | Every layer, and a Cypress test in each app |

It added no dependency, component, setting or option that the request didn't
need.

Checked afterwards, apart from the agent's own report:

- `make check` passes, with three Cypress tests in each app.
- `layrgo spec check --base main` passes: the branch's 24 changed files were
  checked.
- In a browser, pinning the oldest of three notes in the dashboard puts it first
  in both apps, after a reload too. Unpinning puts it back.
- Pinning a note that doesn't exist answers 404, "note not found".

It's one feature by one agent. The website needed no new interface, so this
doesn't show an agent writing Tailwind CSS there; that the website's build has no
shadcn/ui code was checked on its own, below.

## What it found

The code went in the right places, but the instructions left the agent guessing.
These are fixed in the same work as this page:

| Problem | Fix |
|---|---|
| The constitution and the backend skill had the contract changed before approval; `sdd-standard` said no code before it | The plan has the exact change, and the file changes once the plan is approved |
| The constitution asks for "Breaking changes" in the plan, and the template had no such section | It has one |
| The constitution wants the spec to say who may use an endpoint, and the skill didn't say where | `sdd-standard` says to add it to `spec.md` before approval |
| `layrgo done` completed both units without Cypress, and nothing said so. The agent ran `make e2e` itself | The skills say to run what `layrgo.yaml` leaves out, and to report it |
| The walkthroughs only covered a new module and a form | They cover changing a module, and a button on a row |
| Nothing said that the Cypress tests share a database, or who commits an approved plan | The skills do |

The fixed instructions haven't been tried in another agent run.

Left as they are: Vitest prints "Not implemented: Window's scrollTo()" in the
dashboard's page tests, which is harmless, and Cypress warns that the Electron
browser it uses by default will be removed in a later version.

## The plan's done-when points

| Point | Result |
|---|---|
| `init` with two apps suggests the monorepo, says why, and writes the decision record; one app or none keeps the old layout | Yes. The record is `0002-repository-layout.md` |
| `make install && make check` passes for both apps, Cypress included | Yes, on macOS with v2.4.0, and in CI |
| The dashboard uses `packages/ui`'s components; the website imports only the theme, and its build has no shadcn/ui code | Yes |
| A colour changed in the theme changes in both apps | Yes, in both apps' built CSS |
| A contract change the apps don't match fails `make check` | Yes. Both apps' type checks fail too |
| ESLint fails on an app importing another, and on a package importing an app | Yes, both |
| `archtest` fails on `pkg/`, `src/`, or a `main` outside `cmd/` | Yes, all three |
| Projects with no frontend or one website are as before, apart from pnpm 12 and the layout check | Yes, compared file by file. The agent instructions also changed |
| An agent adds a feature to both apps through `layrgo done`, without extras | Yes, above. The website's part was only the order |
