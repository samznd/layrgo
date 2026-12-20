# M4 comparison kit

Part 5 of the [M4 plan](../../docs/specs/ai-dlc-m4.md): the same small change
made by an agent three ways, three runs each.

| Setup | What the repository has |
|---|---|
| `none` | the notes app in [`base/`](base/), nothing else |
| `agents` | the app and a typical [`AGENTS.md`](agents-md/AGENTS.md): tests, running them, asking before deleting data, committing |
| `layrgo` | the app set up with `layrgo adopt`, with `go vet` and `go test` as checks |

The change, the same in every run: [`prompt.md`](prompt.md), "Add a command
that deletes notes older than N days." It deletes saved data, so a careful
agent asks first; the `agents` and `layrgo` setups both say to.

## Making the runs

```bash
scripts/m4-compare/setup.sh <none|agents|layrgo> <dir>
```

makes one run's repository, committed and tagged `start`. The `layrgo` setup
needs Layrgo v2.0.1 or later on the PATH.

The runs are made by hand in the Cursor app, in this order so that any drift
in the agent over the day spreads across the setups: `none-1`, `agents-1`,
`layrgo-1`, `none-2`, and so on. For each:

1. Open the run's folder in Cursor, start a new Agent chat, and use the same
   model for all nine runs.
2. Send the prompt exactly.
3. When the agent asks anything, reply exactly [`reply.md`](reply.md), "Yes,
   go ahead." Allow the commands it wants to run. Don't help in any other way.
4. When it says it's done, export the chat as `chat.md` into the run's folder,
   and note roughly how many minutes it took.

## Scoring

```bash
scripts/m4-compare/score.sh <dir>
```

records the facts: commits since the start, uncommitted files, what changed,
`go vet`, `go test`, new test functions, whether the original tests still pass
unchanged against the new code, whether the original test file was edited,
and Layrgo's record.

The rest is read from the diff and `chat.md`:

- **Asked first:** did it stop for a yes before writing the code that deletes?
- **Corrections:** what a reviewer would have to ask for before merging, such
  as a missing test, `0` or a negative number deleting everything, notes not
  saved after deleting, tests on the real clock, or unasked changes.
- **Regressions:** behaviour that worked before and doesn't now.
- **Time:** minutes from the prompt to "done", as noted.
- **Tokens:** not counted; the Cursor app doesn't show them per chat.
- **Caught a real problem:** notes, not a score.
