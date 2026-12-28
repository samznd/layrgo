# For developers

This section is the reference: every command and flag, what gets generated,
the files the spec-driven workflow uses, and how to set things up for a team.
If you're new to the idea, [How it works](../guide/how-it-works) is the
five-minute version.

## Requirements

- Go 1.23 or newer to install the CLI, and Git: `layrgo spec` works on
  committed code.
- For the generated app: PostgreSQL running somewhere (or Docker, for
  `make db`). SQLite needs nothing extra.
- With the frontend: Node 22 and pnpm 8. Every project uses `make`.

An AI coding assistant is optional: you and an assistant use the same commands.
[Build a feature by hand](./build-a-feature) shows the whole workflow without
one.

## Install

```bash
go install github.com/samznd/layrgo/v2/cmd/layrgo@latest
layrgo version
```

Prebuilt binaries for macOS, Linux and Windows are on the
[releases page](https://github.com/samznd/layrgo/releases).

::: info Next.js needs the next release
v2.2.1 doesn't have `--frontend nextjs`, and its React frontend uses an older
folder layout than these pages describe. To try them now, install from the
source: `go install github.com/samznd/layrgo/v2/cmd/layrgo@master`.
:::

## Your first project, without the wizard

```bash
layrgo init shop --database sqlite --frontend vite
cd shop
git init && layrgo spec hook && git add -A && git commit -m "Project made by layrgo init"
make dev      # API on :3000, app on http://localhost:5173
```

Use `--frontend nextjs` for pages rendered on a server (the app is then on
:3001), or leave `--frontend` out for the API alone. See
[the generated project](./project-layout).

Then make a change: commit it and run `layrgo done`, or follow
[Build a feature by hand](./build-a-feature).

## In a repository you already have

```bash
layrgo adopt --check "test=go test ./..."
```

See [Small changes](./small-changes).

## In this section

| Page | What's in it |
|---|---|
| [`layrgo init`](./cli/init) | Every flag, the wizard, what happens on failure |
| [`layrgo update agents`](./cli/update-agents) | Refreshing agent instructions after an upgrade, and `version` |
| [The generated project](./project-layout) | Layout, Makefile, the contract workflow, databases, adding a module |
| [`layrgo.yaml`](./layrgo-yaml) | Each key and its allowed values |
| [The workflow](./sdd-workflow) | What `layrgo spec` enforces, the files, and the CI check |
| [Skills and agents](./skills-and-agents) | What each skill does, how each assistant finds them, customising |
| [Recipes](./recipes) | CI, scripts, turning the workflow off, troubleshooting |
| [Build a feature by hand](./build-a-feature) | One feature from start to finish: contract, database, backend and frontend, with no assistant |
| [Small changes](./small-changes) | `layrgo adopt` and `layrgo spec` for a fix or a small change |
| [Larger work](./larger-work) | Work in several dependent steps, with a plan you approve |
| [Upgrading a project](./upgrading) | Moving a project made by v1.8 or v1.9 to the tracked workflow |
