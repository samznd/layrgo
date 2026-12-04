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
| `--architecture` | `layered` | `layered` |
| `--frontend` | `none` | `none` |
| `--repo` | `monorepo` | `monorepo` |

Values aren't case-sensitive: `--framework gin` and `--framework Gin` are the
same. `--orm` and `--no-orm` can't be combined, and neither can `--sdd=false`
and `--sdd-mode` or `--agents`.

`stdlib` routes with `http.ServeMux` method patterns, so it needs Go 1.22 or
newer; on an older toolchain `init` refuses it.

### Options that aren't available yet

`--architecture`, `--frontend` and `--repo` also accept values from the
roadmap. Each one fails before anything is written, naming the phase that
ships it:

| Value | Ships in |
|---|---|
| `--architecture modular-monolith` | Phase 2 |
| `--frontend vite` | Phase 2 |
| `--frontend nextjs` | Phase 3 |
| `--repo separate` | Phase 3 |
| `--architecture microservices` | Phase 5 |

```text
$ layrgo init shop --framework gin --database Postgres --no-orm --architecture microservices
architecture "microservices" is not available yet: it is planned for Phase 5 of the full-stack roadmap. Use "layered" for now.
```

## The wizard

Without arguments, `layrgo init` asks, in order:

1. Project name
2. Web framework
3. Database
4. Whether to use an ORM, and which
5. Backend architecture: *Layered (recommended)*, *Modular monolith (coming in
   Phase 2)*, *Microservices (coming in Phase 5)*. Picking one that isn't
   available explains when it ships and asks again.
6. Set up spec-driven development? (default yes)
7. Are you a software developer? (No turns on guided mode)
8. Which coding agents will work on this project? (all three selected)

Questions 7 and 8 are skipped when you answer No to question 6.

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
   your stack.

If a step after the folder was created fails, `init` deletes the folder it
created. A folder that existed before is never deleted.
