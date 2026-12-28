# M6: an agent adds a feature to a Next.js project

Parts 5 and 6 of the [M6 plan](../specs/ai-dlc-m6.md), run together on
2026-12-28: a fresh agent adds a feature to a new Next.js project, recorded
with `layrgo done`. The plan's other done-when points are checked below.

## The setup

- The project: `layrgo init journal --database sqlite --frontend nextjs`, with
  Layrgo built from `master` at `de2bf52`, on Next.js 16.5.3 and macOS.
- The agent: a Claude Code subagent that knew nothing of how the frontend was
  built. It was told to read `AGENTS.md` and follow the project's
  instructions, and that nobody could answer questions.
- The request: "Add a search box to the notes page that filters the list by
  title as I type. If nothing matches, say so."

## What it did

It chose `sdd-minimal`, read the frontend skill, and changed two files:
`features/notes/components/notes-list.tsx` and its test, with two new tests.
One `layrgo done --new` recorded the work with three acceptance criteria. The
`generated`, `lint` and `test` checks passed the first time, and
`layrgo spec check --base main` passes on the branch.

Checked afterwards, apart from the agent's own report:

- `make check` passes, the end-to-end tests included.
- In a browser, typing "MIL" leaves only "Milk", and "MILx" shows "No notes
  match your search."

It's one small feature by one agent. It didn't touch the contract or the
backend, or need a plan.

## What it found

The code went in the right places, but the project's instructions disagreed
with each other. All of these are fixed in the same work as this page:

| Problem | Fix |
|---|---|
| The constitution, architecture overview and Copilot instructions still described the frontend's old folders (`src/shared/`, `queries.ts`, an `index.ts` per feature), against the skill and ESLint | They describe the current structure. A test checks that every frontend path a new project's instructions name exists |
| The overview described a Next.js frontend as a Vite one | It has its own text for each |
| `AGENTS.md` sent every feature to `sdd-standard`, but the skills send a small one to `sdd-minimal` | `AGENTS.md` matches the skills |
| `AGENTS.md` and the constitution said to write no code before the work is recorded, but `layrgo done --new` records a small change afterwards | Both say which work waits for approval |

`layrgo update agents` keeps the old folder names in a project whose frontend
has the old structure.

## The plan's done-when points

| Point | Result |
|---|---|
| `make install && make check` passes on the latest Next.js, on macOS and in CI | Yes. CI on `master` at `de2bf52`; on macOS, `make check` in the trial project |
| The notes page lists the notes without JavaScript | Yes. The HTML from `curl`, with scripts removed, has both notes |
| `make check-generated` fails when the types are stale | Yes |
| ESLint fails on a cross-feature import, one against the one-way flow, a name that isn't kebab-case, and a barrel file | Yes, all four |
| The weekly job has opened a passing update pull request | Yes, on 2026-12-28: [samznd/layrgo#54](https://github.com/samznd/layrgo/pull/54), with three packages. The job ran `make check` in a project of each frontend before opening it. It needed the repository setting that lets Actions open pull requests |
| An agent adds a feature in the right places, with tests, through `layrgo done` | Yes, above |
| The docs no longer call Next.js planned | Yes |
