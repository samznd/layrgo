# Plan: Full-Stack SDD, Phase 1 (SDD in today's Layrgo)

Status: **approved 2026-12-04, built** · Source: *Layrgo Full-Stack SDD — Implementation
Specification*, Phase 1 · Builds on: [Phase 0](sdd-phase-0.md),
[results](../sdd/phase-0-results.md)

## What Phase 1 delivers

From the spec: `layrgo.yaml`, `specs/`, skills and agent files added to the
existing API-only output; `--sdd=false` works. **Done when** API-only output
with SDD off is identical to today's, and generation tests pass.

Frontend, repository and architecture options are accepted by the config and
flags from now on, but only the API-only shape ships. Choosing anything else
fails before writing a file, with a clear message.

## What `layrgo init` writes

**SDD off (`--sdd=false`): exactly today's files, byte for byte.** Nothing
below is written, and `.layrgo.json` stays the stack file.

**SDD on (the new default):** today's files, plus:

```
myapi/
├── layrgo.yaml                 replaces .layrgo.json (see decision 1)
├── AGENTS.md                   today's content + a short "How work happens here" section
├── specs/
│   ├── constitution.md         the project's rules, for today's API-only layout
│   ├── architecture/overview.md
│   └── features/               empty; one folder per feature spec
├── .agents/skills/             canonical skills: sdd, sdd-specify, sdd-plan,
│                               sdd-implement, sdd-verify, layrgo-api
└── .claude/skills              symlink to ../.agents/skills (when Claude Code is a target)
```

Per agent, from the Phase 0 discovery results:

| Agent | Extra files | Evidence |
|---|---|---|
| Claude Code | `.claude/skills` → `.agents/skills` (a copy on Windows, marked generated) | verified, v2.1.333 |
| Cursor | none | verified, finds `.agents/skills` natively (3.24.18) |
| Codex | none; `AGENTS.md` points to `.agents/skills/` | **unverified** (not evaluated) |

`CLAUDE.md`, `GEMINI.md` and `.github/copilot-instructions.md` are written as
today, whatever the agent targets, so existing behaviour doesn't change.

### `layrgo.yaml` for an API-only project

```yaml
version: 1
name: myapi
frontend:
  framework: none        # vite | nextjs | none
repository: monorepo     # monorepo | separate
backend:
  architecture: layered  # see decision 3
  framework: gin
  database: postgres
  orm: none
sdd:
  enabled: true
  mode: standard         # standard | guided
agents: [codex, claude, cursor]
```

`api:` and `frontend.preset` are left out until a shape that uses them ships
(Phase 2), so the file never names something that doesn't exist.

## CLI changes

New `init` flags (each prompt has one, as the spec requires):

| Flag | Values | Default in Phase 1 |
|---|---|---|
| `--sdd` | `true`, `false` | `true` |
| `--sdd-mode` | `standard`, `guided` | `standard` |
| `--agents` | any of `codex`, `claude`, `cursor` | all three |
| `--frontend` | `none`; `vite`, `nextjs` → "not available yet" | `none` |
| `--repo` | `monorepo`; `separate` → "not available yet" | `monorepo` |
| `--architecture` | `layered`; `modular-monolith` (Phase 2), `microservices` (Phase 5) → "not available yet" | `layered` |

The spec's defaults (Vite, modular monolith) can't be defaults while those
shapes don't ship, so Phase 1 defaults to what exists. Phase 2 switches them.

New interactive questions, asked after today's:

1. **"Choose the backend architecture"**, with three options:
   - **Layered (recommended)**: today's package-by-feature layout;
   - **Modular monolith (coming in Phase 2)**;
   - **Microservices (coming in Phase 5)**.

   Picking one of the last two prints what it is and when it ships, then asks
   again, so the wizard never aborts or half-builds a project. The
   `--architecture` flag fails with the same message, since scripts can't be
   asked again.
2. **"Set up spec-driven development? (Y/n)"**
3. **"Are you a software developer? (Y/n)"**, with the hint *"No: approvals
   come as plain-language summaries (guided mode)."* No sets guided mode.
   The spec words this as "Do you write code?"; the wording was changed on
   2026-12-04 to be clearer and more formal, with the same meaning.
4. **"Which coding agents?"**: multi-select, all checked.

Frontend and repository questions arrive in Phase 2, when they have more than
one real answer.

Other commands:

- `add feature`: reads the stack from `layrgo.yaml`, then `.layrgo.json`, then
  `go.mod`, in that order. Unchanged otherwise.
- `update agents`: in an SDD project, renders `AGENTS.md` with the SDD section.
  It does not touch skills; refreshing those is `layrgo skills sync` (Phase 4).

## Code changes

| Package | Change |
|---|---|
| `skills/` (top level) | Gains `embed.go`: exports the skill folders as an `embed.FS` (today the package has only a test). New skill `layrgo-api`: stack context for today's package-by-feature layout, pointing to `AGENTS.md`'s walkthrough for framework, database and ORM specifics. The workflow skills are embedded unchanged. |
| `internal/project` | New `Config` type for `layrgo.yaml` (marshal, parse, validate, including "not available yet" checks). `LoadStack` reads `layrgo.yaml` first. |
| `internal/sdd` (new) | Writes the SDD layer: config, `specs/`, skills, agent links. One entry point, called by `scaffold` only when SDD is on. |
| `internal/templates` | `AGENTS.md.tmpl` gains an `{{if .SDD}}` section (gate rule, pointers to `layrgo.yaml`, the constitution and the `sdd` skill). New templates: `constitution.md`, `overview.md`. |
| `internal/scaffold` | `Config` gains the new fields; `WriteFiles` calls `internal/sdd` when SDD is on, and writes `.layrgo.json` only when it's off. |
| `internal/cli` | New flags, prompts and validation. |
| `internal/agents` | Passes the SDD setting to the `AGENTS.md` template. |

**How the layers compose:** the SDD layer only *adds* files and one template
section; it never edits what the API layer writes. That's what keeps SDD-off
output identical, and it's the pattern the frontend layer (Phase 2) follows.

## New dependency

**`go.yaml.in/yaml/v3` v3.0.6** (declares Go 1.16). It's the YAML
organization's maintained continuation of `gopkg.in/yaml.v3`, which is
archived. It's the only new dependency, and only the CLI uses it; generated
projects don't.

## Tests

1. **Golden test for SDD off (the done condition).** Before any change, a
   one-off `-update` run records a SHA-256 of every file `WriteFiles` produces
   for all 72 framework × database × ORM stacks, into
   `internal/scaffold/testdata/sdd-off.golden`. The test regenerates with
   `--sdd=false` and compares. The first commit of the phase adds only this
   test, so it's recorded against today's code.
2. **No SDD traces when off:** the generated tree contains no `specs/`,
   `.agents`, `layrgo.yaml`, and no mention of them in any file.
3. **SDD on, every stack:** the files above exist; `layrgo.yaml` parses and
   matches the flags; each embedded `SKILL.md` has valid frontmatter (the
   existing skills check, reused); `.claude/skills` resolves to the skills;
   generated Go is gofmt-clean.
4. **Agent targets:** `--agents=cursor,codex` writes no `.claude/skills`;
   `--agents=claude` does.
5. **Unshipped shapes:** `--frontend=vite`, `--repo=separate`,
   `--architecture=modular-monolith` and `--architecture=microservices` each
   fail with a clear message naming the phase, and write nothing. In the
   wizard, picking an unshipped architecture asks again (tested with a fake
   prompter).
6. **Guided mode:** `--sdd-mode=guided` and answering No to "Are you a
   software developer?" both write `mode: guided`.
7. **`add feature` and `update agents`** work in an SDD project (stack from
   `layrgo.yaml`; `AGENTS.md` keeps the SDD section).
8. **Integration** (`make test-integration`): an SDD-on project installs,
   builds and passes its own tests, as today's does.

## Docs

README (`init` flags table, the "Coming next" section updated to "in
`layrgo init` now"), CHANGELOG entry for the next minor release, and the
Phase 1 line in the roadmap.

## Decisions to confirm

1. **`layrgo.yaml` replaces `.layrgo.json` when SDD is on.** One source of
   truth. Older projects keep working: `.layrgo.json` and `go.mod` stay as
   fallbacks. *Alternative:* write both, at the cost of two files that can
   disagree.
2. **SDD on by default**, as the spec says. Anyone running plain
   `layrgo init` after upgrading gets the extra files; `--sdd=false` restores
   today's output exactly.
3. **`architecture: layered`** for today's package-by-feature layout, and the
   default. *Decided 2026-12-04:* layered stays the pattern; modular monolith
   and microservices are offered next to it in the prompt and the flag, marked
   with the phase that ships them, and refused with that message until then.
4. **`AGENTS.md` keeps today's content and gains a short SDD section**,
   instead of becoming the spec's short pointer file. Today's stack
   walkthrough is what produced the measured 0/5 → 5/5 layering result;
   moving it into a skill is a separate, measurable change for later.
5. **A new `layrgo-api` context skill** for API-only projects. The Phase 0
   `layrgo-backend` skill describes the modular monolith (Phase 2's shape) and
   would mislead agents in today's layout.
6. **Codex gets nothing extra**, since its discovery is unverified. The
   `AGENTS.md` pointer covers it either way.

## Commits

Small and in order: (1) the golden test against today's code; (2) the
`layrgo.yaml` config type and YAML dependency; (3) the embedded skills and
`layrgo-api`; (4) the SDD layer in `scaffold`; (5) flags and prompts;
(6) `add feature` and `update agents`; (7) docs and CHANGELOG. No attribution
trailers. One PR at the end.
