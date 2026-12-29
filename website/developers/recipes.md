# Recipes

## Scripts and CI

Create a project without questions:

```bash
layrgo init shop --database postgres --frontend vite --sdd-mode standard --agents cursor,claude
```

Every `layrgo spec` command takes `--json` and never prompts, so agents and
scripts can branch on its [exit code](./small-changes#in-scripts-and-ci).

Check a branch in CI the way the generated `layrgo.yml` does:

```bash
layrgo spec check --base origin/main
```

## Upgrade Layrgo in an existing project

```bash
go install github.com/samznd/layrgo/v2/cmd/layrgo@latest
cd your-project
layrgo update agents --dry-run   # see what changes
layrgo update agents
```

Copy anything you'd added by hand from the `.bak` files, then delete them.
This updates the agent instructions and the workflow skills, except skill files
you edited. A project made by v1.8 or v1.9 moves to the tracked workflow with
[`layrgo update workflow`](./upgrading). Then change the version in
`.github/workflows/layrgo.yml` to the Layrgo you installed.

## Turn the workflow off

For a new project, pass `--sdd=false`: no `layrgo.yaml`, `specs/`, skills or
`layrgo.yml`.

For an existing project, set `enabled: false` under `sdd:` in `layrgo.yaml` and
run `layrgo update agents`. That removes the workflow section from
`AGENTS.md`. Delete `specs/`, `.agents/`, `.claude/skills` and
`.github/workflows/layrgo.yml` too if you no longer want them.

## Add the workflow to a project made without it

Run `layrgo adopt` in it, naming its checks:

```bash
layrgo adopt --check "generated=make check-generated" --check "lint=make lint" --check "test=make test"
```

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

**The agent starts coding without recording the work.** Tell it to stop and
follow `AGENTS.md`. Check that it loaded the skills (in Claude Code,
`/skills`; in Cursor, Settings → Skills). `layrgo spec check --base` in CI
fails the pull request either way.

**`layrgo spec check --base` fails on a pull request.** The message names the
files. Code no completed work was checked on: commit it and run
`layrgo done` (with `--new` and a description, if it's a change of its own).
Work completed before the last code change: record that change with
`layrgo done --new`. A file that's part of the wrong work, or none: end a
commit's message with a line `Layrgo-Work: <id>`. If the files don't need
tracked work (documentation, say), list them under
[`allow` in `layrgo.yaml`](./layrgo-yaml#allow). "Can't find where the branch
left" means the checkout has no history: use `fetch-depth: 0`.

**`... this is GitHub's merge of the pull request ..., not the commit its checks
ran on`.** The workflow checks out the pull request merged with its base, which
changes whenever someone else merges. In `.github/workflows/layrgo.yml`, add
this under the checkout step's `with:`:

```yaml
ref: ${{ github.event.pull_request.head.sha }}
```

Projects made or adopted with the current version have it already. Keep your
other workflows as they are, so your tests still run on the merged code.

**`... is not available yet`.** You chose something that hasn't shipped, such
as separate frontend and backend repositories or microservices. Use the
default for now; [What works today](../what-works-today) tracks it.

**`... use Layrgo v1.9.0 for it`.** The project, or a flag, uses something
from before Layrgo made one stack. Install v1.9.0 for that project:
`go install github.com/samznd/layrgo/cmd/layrgo@v1.9.0`.

**`directory ... is not empty`.** `init` won't write into a folder with files
in it. Pick a new name, or pass `--force` to write into it anyway, overwriting
files with the same names.

**The app can't connect to the database.** Check `DATABASE_URL` against a
running database, or start one with `make db`.

**`Go 1.22 or newer`.** The backend routes with `http.ServeMux` method
patterns; upgrade Go.
