# `layrgo update agents`

Rewrites the instructions for AI coding agents in an existing project, for the
version of Layrgo you have now. Run it after upgrading, so agents learn about
newer commands.

```bash
layrgo update agents --dry-run   # show what would change, with diffs
layrgo update agents
layrgo update agents --json
```

It rewrites `AGENTS.md`, `CLAUDE.md`, `GEMINI.md` and
`.github/copilot-instructions.md` for the project's stack. In a project with
spec-driven development (one with `layrgo.yaml`), `AGENTS.md` keeps its SDD
section, including the guided-mode note when the project uses it.

## Your own edits

Before replacing a file that changed, it saves the old one next to it:
`AGENTS.md.bak`, then `AGENTS.md.bak.2` and so on, so an earlier backup is
never overwritten. Copy anything you added by hand from the backup, then
delete it. Files that are already current are left alone.

## What it doesn't do

It doesn't update the skills in `.agents/skills/`. To move a v1.7 or v1.8
project to the workflow `layrgo spec` keeps, skills included, see
[Upgrading a project](../upgrading) (experimental). For other skill updates, see
[Recipes](../recipes#update-the-skills-in-an-existing-project).

For projects made before v1.5.0, which have neither `layrgo.yaml` nor
`.layrgo.json`, it works out the stack from `go.mod` and writes `.layrgo.json`.

## `layrgo version`

```text
$ layrgo version
layrgo v1.9.0
```

Builds from source without a release tag show `dev` with the commit and build
time.
