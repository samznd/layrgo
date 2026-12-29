# `layrgo init`

Creates a new project in a folder named after it.

```bash
layrgo init                     # interactive wizard
layrgo init <name> [flags]      # no questions; for scripts and CI
```

## Flags

Run with a project name and `--database` to skip the wizard. Passing
`--database`, `--app`, `--frontend` or any of the workflow flags without a name
is an error, so a script can't end up waiting on a question.

| Flag | Values | Default |
|---|---|---|
| `--database` | `postgres`, `sqlite` | required |
| `--app` | `name=kind` or `name=kind:framework`, once for each app | no apps |
| `--frontend` | `none`, `vite`, `nextjs` | `none` |
| `--sdd` | set up the workflow | `true` |
| `--sdd-mode` | `standard`, `guided` | `standard` |
| `--agents` | any of `codex`, `claude`, `cursor`, comma-separated | all three |
| `--force` | write into a folder that isn't empty, overwriting files | off |

Values aren't case-sensitive, and `postgresql` means `postgres`. `--sdd=false`
can't be combined with `--sdd-mode` or `--agents`.

### Apps

::: info `--app` needs the next release
So do the wizard's questions about apps, and the order below. With v2.3.2, use `--frontend`.
:::

An app has a kind, which decides how it's styled, and a framework:

| Kind | For | Styled with | Framework, unless you name one |
|---|---|---|---|
| `website` | landing pages, or an app the public uses | Tailwind CSS | `nextjs`: pages arrive with their content, so search finds them |
| `dashboard` | an admin panel or an internal tool | shadcn/ui components, on Tailwind CSS | `vite`: it's behind a login, so pages don't need a server |

```bash
layrgo init shop --database sqlite --app admin=dashboard
layrgo init shop --database sqlite --app web=website --app admin=dashboard
layrgo init shop --database sqlite --app web=website:vite --app admin=dashboard:nextjs
```

**One app** goes in `frontend/`, and its name isn't used. **Two or more** make a
monorepo:

```text
shop/
├── backend/               the API
├── apps/web               a website
├── apps/admin             a dashboard
├── packages/ui            the theme, and the dashboards' components
└── packages/api-client    the API client, generated from api/openapi.yaml
```

The apps share one theme, one API client and one version of each package. ESLint
fails when an app imports another app. pnpm links the packages, and
[Nx](https://nx.dev) runs the type checks, tests and builds, skipping the ones a
change doesn't touch. Nx's usage data and its cloud service are turned off.
With the workflow, `specs/architecture/decisions/0002-repository-layout.md`
records the layout and the reasons for it.

`make dev` starts everything: the API on `:3000`, Next.js apps from `:3001` and
Vite apps from `:5173`.

A name is the app's folder and part of its package's name, so it has lowercase
letters, digits and single hyphens. `ui` and `api-client` are taken by the
packages.

### `--frontend`

A shorter way to ask for one website. It can't be combined with `--app`.

`--frontend vite` adds a React + Vite frontend to the
[project](../project-layout): an app that runs in the browser.
`--frontend nextjs` adds a Next.js frontend instead, whose pages are rendered
on a server, so they arrive with their content: pick it when pages need to be
found in search or show before JavaScript runs. Without either you get the
API, its contract and the same backend. The backend routes with
`http.ServeMux` method patterns, so it needs Go 1.22 or newer; on an older
toolchain `init` refuses.

Both frontends are built from the same contract and follow the same
structure, which ESLint enforces. With Next.js, the frontend's dev server is
on `:3001` and forwards `/api` to the Go server on `:3000`, and `make test`
also runs the production build, which is where Next.js checks its own rules.

```bash
layrgo init shop --database postgres --frontend vite
layrgo init site --database sqlite --frontend nextjs
layrgo init shop --database sqlite --sdd-mode guided --agents cursor
```

### Options from earlier versions

v1.9.0 was the last release with the layered layout, other frameworks, MySQL
and the ORMs. `--database mysql` fails, naming v1.9.0. `--framework`, `--orm`,
`--no-orm`, `--architecture` and `--repo` are hidden: they accept only what
`init` makes (`stdlib`, `none`, `modular-monolith`, `monorepo`), so older
scripts keep working, and anything else fails the same way.

```text
$ layrgo init shop --database postgres --framework gin
--framework gin: projects use net/http now; Layrgo v1.9.0 was the last release with it: go install github.com/samznd/layrgo/cmd/layrgo@v1.9.0
```

## The wizard

Without arguments, `layrgo init` asks, in order:

1. Project name
2. Are you a software developer? *No* leads to
   [a shorter set of questions](#if-you-answer-no)
3. Which apps the project has, besides the API: a website, a dashboard, both,
   a list of your own, or none. For each app it asks for the framework, with
   the suggested one first. With two or more apps it shows the suggested layout
   and why; answering No goes back to this question.
4. Database: *PostgreSQL* or *SQLite*
5. Set up spec-driven development? (default yes)
6. Which coding agents will work on this project? (all three selected)

*A website and a dashboard* names the apps `web` and `admin`. To pick other
names, choose *Other*. Question 6 is skipped when you answer No to question 5.

### If you answer No

Someone who isn't a developer is asked what people will use (a website, a
dashboard or both) and which coding agents will work on the project. The wizard
shows what they'll get in plain words, and asks before it makes anything. The
rest is chosen for them:

| | |
|---|---|
| Framework | The suggested one: Next.js for a website, React + Vite for a dashboard |
| Layout | `frontend/` for one app, a monorepo for both |
| Database | SQLite, which needs nothing installed |
| Workflow | On, in [guided mode](../../guide/guided-mode) |

This is the same as `--app web=website --app admin=dashboard --database sqlite
--sdd-mode guided`, with one `--app` for one app.

## After `init`

Layrgo works on committed code, so make the first commit before you start.
`layrgo spec hook` adds the Git hook that ties commits to the work in progress:

```bash
cd shop
git init && layrgo spec hook && git add -A && git commit -m "Project made by layrgo init"
```

From there, [small changes](../small-changes) and [larger work](../larger-work)
describe how to make a change. `.github/workflows/layrgo.yml` runs
`layrgo spec check` on every pull request once you push to GitHub.

## Project names

A name becomes the Go module path and the folder name, so it may contain
letters, digits, `.`, `-` and `_`, and no slashes, spaces or shell
characters.

## What `init` does, in order

1. Checks the name and the options. Anything invalid, or not available yet,
   stops here with nothing written.
2. Refuses a folder that already has files in it, unless you pass `--force`.
3. Writes the project files ([full list](../project-layout)).
4. Runs `go mod init` in `backend/`, installs pinned versions of the
   dependencies, and generates the Go server from `api/openapi.yaml`. With the
   frontend, it then runs `pnpm install`; if pnpm is missing or older than 11,
   it says so and every file is still written, so you can install pnpm 12 and
   run `make install` later.

If a step after the folder was created fails, `init` deletes the folder it
created. A folder that existed before is never deleted.
