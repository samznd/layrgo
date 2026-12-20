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
the workflow (one with `layrgo.yaml`), `AGENTS.md` keeps its workflow
section, including the guided-mode note when the project uses it.

It also brings the workflow skills in `.agents/skills/` up to this version,
`sdd-minimal` and `sdd-standard`. In a repository set up with
[`layrgo adopt`](../small-changes), the skills are all it updates: `AGENTS.md`
there holds only Layrgo's section, which hasn't changed.

## Your own edits

Before replacing an agent file that changed, it saves the old one next to it:
`AGENTS.md.bak`, then `AGENTS.md.bak.2` and so on, so an earlier backup is
never overwritten. Copy anything you added by hand from the backup, then
delete it. Files that are already current are left alone.

Skill files work differently. Layrgo knows every version of them it has
released, so a file that matches one is an unedited copy, and it's replaced
without a backup: Git has the old one. A skill file you edited matches none
of them, so it's left alone, and the command names it. Compare it with
[Layrgo's version](https://github.com/samznd/layrgo/tree/master/skills) and
bring over what you need.

## What it doesn't do

It doesn't add skills a project doesn't have. To move a v1.8 or v1.9 project
to the workflow `layrgo spec` keeps, skills included, see
[Upgrading a project](../upgrading).

It refuses projects on the layered layout, or on a framework, database or ORM
that Layrgo no longer makes, and points to v1.9.0 for them.

## `layrgo version`

```text
$ layrgo version
layrgo v1.9.0
```

Builds from source without a release tag show `dev` with the commit and build
time.
