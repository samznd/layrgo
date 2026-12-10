# Recipes

## Scripts and CI

Create a project without questions:

```bash
layrgo init shop --framework gin --database Postgres --no-orm --sdd-mode standard --agents cursor,claude
```

Add a feature from a script or an agent, with machine-readable output and no
chance of a prompt:

```bash
layrgo add feature order --fields "customer:string,total:int" --yes --json
```

Branch on the [exit code](./cli/add-feature#checks-and-exit-codes): 0 is
success, 2 means the feature already exists, 4 means it was written but a
check failed.

## Upgrade Layrgo in an existing project

```bash
go install github.com/samznd/layrgo/cmd/layrgo@latest
cd your-project
layrgo update agents --dry-run   # see what changes
layrgo update agents
```

Copy anything you'd added by hand from the `.bak` files, then delete them.
This updates the agent instructions, not the skills (see below).

## Update the skills in an existing project

To move a v1.7 or v1.8 project to the workflow `layrgo spec` keeps, with its
new skills, use [`layrgo update workflow`](./upgrading) (experimental). To
refresh the skills of the workflow it has, generate a throwaway project with
the new Layrgo and copy its skills over:

```bash
cd /tmp && layrgo init skillsrc --framework gin --database SQLite --no-orm
rm -rf ~/code/your-project/.agents/skills
cp -R /tmp/skillsrc/.agents/skills ~/code/your-project/.agents/
```

If you'd edited your skills, compare before copying (`diff -r`) and bring your
changes across.

## Turn SDD off

For a new project, pass `--sdd=false`. You get exactly what Layrgo generated
before v1.7.0.

For an existing project, set `enabled: false` under `sdd:` in `layrgo.yaml` and
run `layrgo update agents`. That removes the SDD section from `AGENTS.md`.
Delete `specs/`, `.agents/` and `.claude/skills` too if you no longer want
them. `layrgo add feature` keeps working, reading the stack from
`layrgo.yaml`.

## Add SDD to a project made without it

There's no command for this yet. Generate a project with **the same name and
stack** in a temporary folder, and copy its SDD files across:

```bash
cd /tmp && layrgo init shop --framework gin --database Postgres --no-orm
cd ~/code/shop
cp /tmp/shop/layrgo.yaml .
cp -R /tmp/shop/specs /tmp/shop/.agents .
mkdir -p .claude && ln -s ../.agents/skills .claude/skills
rm .layrgo.json
layrgo update agents
```

`update agents` sees `layrgo.yaml` and adds the SDD section to `AGENTS.md`,
backing up the old one. Then read `specs/constitution.md` and adjust it to
your project.

## Switch to guided mode, or back

Set `mode: guided` (or `standard`) under `sdd:` in `layrgo.yaml`, then run
`layrgo update agents`.

## Set up for another assistant

Add it to `agents:` in `layrgo.yaml` so the file stays accurate. For Claude
Code, also create the link:

```bash
mkdir -p .claude && ln -s ../.agents/skills .claude/skills
```

Cursor and Codex need nothing else.

## Troubleshooting

**The agent starts coding without a spec.** Tell it to stop and follow
`AGENTS.md`: start with the `sdd` skill and wait for approval. Check that it
loaded the skills (in Claude Code, `/skills`; in Cursor, Settings → Skills).

**`... is not available yet`.** You chose a
frontend, repository layout or architecture that hasn't shipped. Use the
default for now; [What works today](../what-works-today) tracks each one.

**`directory ... is not empty`.** `init` won't write into a folder with files
in it. Pick a new name, or pass `--force` to write into it anyway, overwriting
files with the same names.

**The app can't connect to the database.** Check the values in `.env` against
a running database, or start both with `docker compose up --build`.

**`the stdlib framework needs Go 1.22 or newer`.** Upgrade Go, or choose
another framework.

**`add feature` exits with 3.** It couldn't find where to wire the feature in
`cmd/main.go`, usually because the `// layrgo:wire` and `// layrgo:routes`
markers were removed. Paste the lines it printed, and put the markers back for
next time.
