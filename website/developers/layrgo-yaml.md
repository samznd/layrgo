# `layrgo.yaml`

Every project made with spec-driven development has a `layrgo.yaml` at its
root. It records how the project was set up, so the skills and `layrgo`
commands don't have to guess. `layrgo init` writes it, and you commit it.

```yaml
# How this project was set up. Skills and layrgo commands read this file.
version: 1
name: shop
frontend:
  framework: none                # none | vite | nextjs
repository: monorepo             # monorepo | separate
backend:
  architecture: layered          # layered | modular-monolith | microservices
  framework: gin
  database: postgres
  orm: none
sdd:
  enabled: true
  mode: standard                 # standard | guided
agents: [codex, claude, cursor]  # codex | claude | cursor
```

## Keys

| Key | Values | Notes |
|---|---|---|
| `version` | `1` | The file format's version |
| `name` | your project's name | Also its Go module path (`<name>/backend` in a modular monolith) |
| `frontend.framework` | `none`, `vite`, `nextjs` | `vite` needs the modular monolith; `nextjs` is planned |
| `repository` | `monorepo`, `separate` | Only `monorepo` today |
| `backend.architecture` | `layered`, `modular-monolith`, `microservices` | `microservices` is deferred |
| `backend.framework` | `fiber`, `gin`, `echo`, `chi`, `iris`, `stdlib` | |
| `backend.database` | `postgres`, `mysql`, `sqlite` | |
| `backend.orm` | `none`, `gorm`, `xorm`, `ent` | `none` means `database/sql` |
| `sdd.enabled` | `true`, `false` | Whether `AGENTS.md` carries the SDD section |
| `sdd.mode` | `standard`, `guided` | `guided`: plain-language approvals |
| `agents` | any of `codex`, `claude`, `cursor` | The assistants the project was set up for |

Values are lowercase. The comments after each choice list the values it
accepts; they're written by `init` and don't need to be kept.

## Who reads it

- **`layrgo add feature`** takes the framework, database and ORM from it, ahead
  of `.layrgo.json` and `go.mod`.
- **`layrgo update agents`** checks `sdd.enabled` and `sdd.mode` to decide
  whether `AGENTS.md` gets the SDD section and the guided-mode note.
- **The skills** read `sdd.mode` to decide how to talk to you. Which stack
  skill to load (`layrgo-api` today) is named in `AGENTS.md`.

## Changing it

It's fine to edit by hand. Setting `sdd.mode: guided` and running
`layrgo update agents` switches a project to guided mode. See
[Recipes](./recipes) for turning SDD off and changing agents. Changing
`backend.framework` doesn't convert your code: the file has to describe the
code that's actually there.

## In an adopted repository

A repository set up with the experimental [`layrgo adopt`](./small-changes) has
a shorter file: `adopted: true` and a list of `checks`, and no `frontend`,
`repository` or `backend`, because Layrgo didn't generate its code.

## Projects without it

Projects made with `--sdd=false`, or with Layrgo before v1.7.0, use
`.layrgo.json` instead, and projects from before v1.5.0 have neither. The
commands fall back to those in that order and work out the stack from
`go.mod` when there's nothing else.
