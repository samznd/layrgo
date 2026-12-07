# `layrgo init`

Creates a new project in a folder named after it.

```bash
layrgo init                     # interactive wizard
layrgo init <name> [flags]      # no questions; for scripts and CI
```

## Flags

Run with a project name and `--framework` and `--database` to skip the wizard.
Passing `--framework`, `--database`, `--orm`, `--no-orm` or any of the SDD
flags without a name is an error, so a script can't end up waiting on a
question.

| Flag | Values | Default |
|---|---|---|
| `--framework` | `Fiber`, `Gin`, `Echo`, `Chi`, `Iris`, `stdlib` | required |
| `--database` | `Postgres`, `MySQL`, `SQLite` | required |
| `--orm` | `GORM`, `XORM`, `Ent` | none |
| `--no-orm` | use `database/sql` | off |
| `--force` | write into a folder that isn't empty, overwriting files | off |
| `--sdd` | set up spec-driven development | `true` |
| `--sdd-mode` | `standard`, `guided` | `standard` |
| `--agents` | any of `codex`, `claude`, `cursor`, comma-separated | all three |
| `--architecture` | `layered`, `modular-monolith` | `layered` |
| `--frontend` | `none`, `vite` | `none` |
| `--repo` | `monorepo` | `monorepo` |

Values aren't case-sensitive: `--framework gin` and `--framework Gin` are the
same. `--orm` and `--no-orm` can't be combined, and neither can `--sdd=false`
and `--sdd-mode` or `--agents`.

`stdlib` routes with `http.ServeMux` method patterns, so it needs Go 1.22 or
newer; on an older toolchain `init` refuses it.

### Full-stack and modular-monolith projects

`--frontend vite` makes a [full-stack project](../full-stack): the API contract,
a modular-monolith Go backend and a React + Vite frontend. It implies
`--architecture modular-monolith`. `--architecture modular-monolith` on its own
gives the same backend and contract without the frontend.

```bash
layrgo init shop --framework chi --database Postgres --frontend vite
layrgo init shop --framework echo --database SQLite --architecture modular-monolith
```

These combinations are refused, before anything is written:

| Combination | Why |
|---|---|
| `--frontend vite --architecture layered` | The frontend is generated from the API contract, and the layered layout has none |
| `--framework fiber` with the modular monolith | Its code generator targets Fiber v2; Layrgo uses Fiber v3. Not available yet |
| `--orm` with the modular monolith | Its modules use `database/sql`. Not available yet |

### Options that aren't available yet

`--architecture`, `--frontend` and `--repo` also know values that don't ship
yet. Each one fails before anything is written, saying where it stands:

| Value | Where it stands |
|---|---|
| `--frontend nextjs` | Planned, with no date |
| `--repo separate` | Deferred, with no date |
| `--architecture microservices` | Deferred, with no date |

```text
$ layrgo init shop --framework gin --database Postgres --no-orm --architecture microservices
architecture "microservices" is not available yet: it is deferred, with no date. Use "modular-monolith" or "layered" for now.
```

## The wizard

Without arguments, `layrgo init` asks, in order:

1. Project name
2. Frontend: *React + Vite (recommended)*, *None, API only*, *Next.js (not
   available yet)*
3. Backend architecture: *Layered (recommended)*, *Modular monolith*,
   *Microservices (not available yet)*. Skipped with React + Vite, which needs
   the modular monolith.
4. Web framework (Fiber isn't offered for the modular monolith)
5. Database
6. Whether to use an ORM, and which. Layered only.
7. Set up spec-driven development? (default yes)
8. Are you a software developer? (No turns on guided mode)
9. Which coding agents will work on this project? (all three selected)

Picking an option that isn't available says where it stands and asks again.
Questions 8 and 9 are skipped when you answer No to question 7.

## Project names

A name becomes the Go module path and the folder name, so it may contain
letters, digits, `.`, `-` and `_`, and no slashes, spaces or shell
characters.

## What `init` does, in order

1. Checks the name and the options. Anything invalid, or not available yet,
   stops here with nothing written.
2. Refuses a folder that already has files in it, unless you pass `--force`.
3. Writes the project files ([full list](../project-layout)).
4. Runs `go mod init` and installs pinned versions of the dependencies for
   your stack. For a modular-monolith project this happens in `backend/`, and
   `init` also generates the Go server from `api/openapi.yaml`. With the
   frontend, it then runs `pnpm install`; if pnpm isn't installed, it says so
   and every file is still written, so you can run `make install` later.

If a step after the folder was created fails, `init` deletes the folder it
created. A folder that existed before is never deleted.
