# For developers

This section is the reference: every command and flag, what gets generated,
the files the spec-driven workflow uses, and how to set things up for a team.
If you're new to the idea, [How it works](../guide/how-it-works) is the
five-minute version.

## Requirements

- Go 1.23 or newer to install the CLI. Generated projects target the Go
  version you have installed; the `stdlib` framework needs Go 1.22 or newer,
  and Layrgo refuses it on older toolchains.
- For the generated app: Postgres or MySQL running somewhere (or Docker, to
  run both with `docker compose up --build`). SQLite needs nothing extra.
- An AI coding assistant if you're using the spec-driven workflow. Cursor and
  Claude Code are tested; see [What works today](../what-works-today).

## Install

```bash
go install github.com/samznd/layrgo/cmd/layrgo@latest
layrgo version
```

Prebuilt binaries for macOS, Linux and Windows are on the
[releases page](https://github.com/samznd/layrgo/releases).

## Your first project, without the wizard

```bash
layrgo init shop --framework gin --database Postgres --no-orm
cd shop
go run ./cmd                              # needs the database in .env
curl http://localhost:3000/api/v1/message
```

That creates a layered Go API with spec-driven development set up. Add
`--sdd=false` for the project exactly as Layrgo generated it before v1.7.0.

## In this section

| Page | What's in it |
|---|---|
| [`layrgo init`](./cli/init) | Every flag, the wizard, what happens on failure |
| [`layrgo add feature`](./cli/add-feature) | Names, field types, wiring, exit codes, JSON output |
| [`layrgo update agents`](./cli/update-agents) | Refreshing agent instructions after an upgrade, and `version` |
| [Project layout](./project-layout) | Every generated file, with and without SDD |
| [`layrgo.yaml`](./layrgo-yaml) | Each key and its allowed values |
| [The SDD workflow](./sdd-workflow) | Statuses, tracks, the files and what goes in them |
| [Skills and agents](./skills-and-agents) | What each skill does, how each assistant finds them, customising |
| [Recipes](./recipes) | Upgrading, CI, turning SDD off, troubleshooting |
