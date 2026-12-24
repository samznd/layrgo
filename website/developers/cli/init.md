# `layrgo init`

Creates a new project in a folder named after it.

```bash
layrgo init                     # interactive wizard
layrgo init <name> [flags]      # no questions; for scripts and CI
```

## Flags

Run with a project name and `--database` to skip the wizard. Passing
`--database` or any of the workflow flags without a name is an error, so a
script can't end up waiting on a question.

| Flag | Values | Default |
|---|---|---|
| `--database` | `postgres`, `sqlite` | required |
| `--frontend` | `none`, `vite` | `none` |
| `--sdd` | set up the workflow | `true` |
| `--sdd-mode` | `standard`, `guided` | `standard` |
| `--agents` | any of `codex`, `claude`, `cursor`, comma-separated | all three |
| `--force` | write into a folder that isn't empty, overwriting files | off |

Values aren't case-sensitive, and `postgresql` means `postgres`. `--sdd=false`
can't be combined with `--sdd-mode` or `--agents`.

`--frontend vite` adds the React + Vite frontend to the
[project](../project-layout); without it you get the API, its contract and
the same backend. The backend routes with `http.ServeMux` method patterns, so
it needs Go 1.22 or newer; on an older toolchain `init` refuses.

```bash
layrgo init shop --database postgres --frontend vite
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

### Options that aren't available yet

`--frontend nextjs` is planned, with no date. It fails before anything is
written, saying so.

## The wizard

Without arguments, `layrgo init` asks, in order:

1. Project name
2. Frontend: *React + Vite (recommended)*, *None, API only*, *Next.js, for
   pages found in search (not available yet)*
3. Database: *PostgreSQL* or *SQLite*
4. Set up spec-driven development? (default yes)
5. Are you a software developer? (No turns on guided mode)
6. Which coding agents will work on this project? (all three selected)

Picking an option that isn't available says where it stands and asks again.
Questions 5 and 6 are skipped when you answer No to question 4.

## After `init`

`layrgo spec` works on committed code, so make the first commit before your
agent starts:

```bash
cd shop
git init && git add -A && git commit -m "Project made by layrgo init"
```

From there, [small changes](../small-changes) and [larger work](../larger-work)
describe what the agent does. `.github/workflows/layrgo.yml` runs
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
   frontend, it then runs `pnpm install`; if pnpm isn't installed, it says so
   and every file is still written, so you can run `make install` later.

If a step after the folder was created fails, `init` deletes the folder it
created. A folder that existed before is never deleted.
