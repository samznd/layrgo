# `layrgo.yaml`

Every project made with the workflow has a `layrgo.yaml` at its root. It records
how the project was set up, for the skills and `layrgo` commands to read.
`layrgo init` writes it, and you commit it.

```yaml
# How this project was set up. Skills and layrgo commands read this file.
version: 1
name: shop
frontend:
  framework: vite                # none | vite | nextjs
repository: monorepo             # monorepo | separate
backend:
  architecture: modular-monolith # modular-monolith | microservices
  framework: stdlib
  database: postgres
  orm: none
sdd:
  enabled: true
  mode: standard                 # standard | guided
  workflow: tracked              # "layrgo spec" keeps each feature's state
agents: [codex, claude, cursor]  # codex | claude | cursor
# The commands "layrgo done" runs, from this folder.
checks:
  - name: generated
    run: make check-generated
  - name: lint
    run: make lint
  - name: test
    run: make test
```

## Keys

| Key | Values | Notes |
|---|---|---|
| `version` | `1`, `2` | The file format's version: `2` for a project with `apps`, so that an older Layrgo says to upgrade instead of ignoring them |
| `name` | your project's name | The backend's Go module path is `<name>/backend` |
| `frontend.framework` | `none`, `vite`, `nextjs` | `vite`: an app that runs in the browser; `nextjs`: pages rendered on a server |
| `frontend.kind` | `website`, `dashboard` | Written for a dashboard. Without it, the frontend is a website |
| `apps` | a list of `name`, `kind` and `framework` | A project with two or more apps has this instead of `frontend`; [see below](#apps) |
| `repository` | `monorepo`, `separate` | Only `monorepo` today |
| `backend.architecture` | `modular-monolith`, `microservices` | `microservices` is deferred |
| `backend.framework` | `stdlib` | `net/http` |
| `backend.database` | `postgres`, `sqlite` | |
| `backend.orm` | `none` | `database/sql` |
| `sdd.enabled` | `true`, `false` | Whether `AGENTS.md` carries the workflow section |
| `sdd.mode` | `standard`, `guided` | `guided`: plain-language approvals, and every piece of work waits for one |
| `sdd.workflow` | `tracked` | `layrgo spec` keeps each piece of work's state |
| `agents` | any of `codex`, `claude`, `cursor` | The assistants the project was set up for |
| `checks` | a list of `name` and `run` | The commands `layrgo done` (and `layrgo spec verify`) runs, from the project root |
| `untracked` | `checkout` (default), `ignore` | With untracked files around, the checks run in a clean temporary checkout of the commit, so only committed code counts. `ignore` runs them in place, for projects where a fresh checkout is too slow or needs set-up such as `node_modules` |
| `allow` | a list of globs | Optional. Files a branch may change without tracked work; [see below](#allow) |
| `approval` | `review` | Optional. Only an approving pull request review counts as approval; [see below](#approval) |

A project made by v1.9.0 or earlier with another layout, framework, database or
ORM is refused by these commands, which point to v1.9.0.

Values are lowercase. The comments after each choice list the values it
accepts; they're written by `init` and don't need to be kept.

## Who reads it

- **`layrgo done`** and **`layrgo spec`** run the `checks`, and read
  `sdd.mode` to decide whether every piece of work needs an approval.
  `layrgo spec check --base` leaves out the `allow` globs.
- **`layrgo update agents`** checks `sdd.enabled` and `sdd.mode` to decide
  whether `AGENTS.md` gets the workflow section and the guided-mode note.
- **The skills** read `sdd.mode` to decide how to talk to you. Which stack
  skills to load is named in `AGENTS.md`.

## Changing it

It's fine to edit by hand. Setting `sdd.mode: guided` and running
`layrgo update agents` switches a project to guided mode. See
[Recipes](./recipes) for turning the workflow off and changing agents. Edit
`checks` to change what proves a change works.

## `apps`

A project with several apps lists them, in the order that decides their ports.
Each one's folder is `apps/<name>`:

```yaml
version: 2
name: shop
apps:                            # each one's folder is apps/<name>
  - name: web
    kind: website                # website | dashboard
    framework: nextjs            # vite | nextjs
  - name: admin
    kind: dashboard              # website | dashboard
    framework: vite              # vite | nextjs
```

`layrgo init` writes the list when you ask for two or more apps
([which needs the next release](./cli/init#apps)). Editing it doesn't add or
remove an app.

## `allow`

`layrgo spec check --base`, which the `layrgo.yml` workflow runs on pull
requests, fails a branch that changes files no completed work was checked on.
Files under `specs/` never count. `allow` lists other files that don't, such as
documentation:

```yaml
# Files a branch may change without tracked work ("layrgo spec check --base").
allow:
  - "docs/**"
  - "**/*.md"
```

- Globs start at the repository root, as git reads them. `*` doesn't cross a
  `/` and `**` does, so `*.md` is Markdown at the root and `**/*.md` is
  Markdown anywhere.
- Quote each entry: YAML reads a leading `*` as something else.
- An entry can't be empty, start with `/` or `:`, or contain a `..` segment;
  `layrgo` refuses the file and names the entry.
- `--allow` flags on the command add to the list.
- A list that allows everything, such as `**`, turns the check off. Changes to
  `allow` show up in review like any other change to `layrgo.yaml`.

The key needs a Layrgo with it; an older one ignores it, so a CI job pinned to
one would count those files.

## `approval`

By default a person approves risky or larger work at their own terminal, with
`layrgo spec approve` or when `layrgo done` asks, or by approving the pull
request on GitHub. A team that wants proof of who approved can allow only the
review:

```yaml
# Approvals count only from pull request reviews (review).
approval: review
```

Then approving at a terminal is refused, and `layrgo done` records the
approval from an approving review by someone with write access to the
repository. `layrgo spec check --base` fails a pull request with risky or
larger work completed on it that wasn't approved by a review. GitHub doesn't
let anyone approve their own pull request, so the approval comes from someone
else.

The key needs a Layrgo with it; an older one ignores it.

## In an adopted repository

A repository set up with [`layrgo adopt`](./small-changes) has
a shorter file: `adopted: true` and a list of `checks`, and no `frontend`,
`repository` or `backend`, because Layrgo didn't generate its code.

## Projects without it

Projects made with `--sdd=false` use `.layrgo.json` instead, which records the
same stack.
