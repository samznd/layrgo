# Skills

Agent Skills for spec-driven development (SDD). The canonical source:
projects get them in `.agents/skills/`, and agents that look elsewhere get a
link or a pointer to that folder, never a second copy.

| Skill | Kind | Does |
|---|---|---|
| [`sdd`](sdd/SKILL.md) | workflow | Entry point: finds where a feature stands and names the next skill |
| [`sdd-specify`](sdd-specify/SKILL.md) | workflow | Request → `spec.md`; stops at gate 1 |
| [`sdd-plan`](sdd-plan/SKILL.md) | workflow | `plan.md`, contract changes, `tasks.md`; stops at gate 2 |
| [`sdd-implement`](sdd-implement/SKILL.md) | workflow | Approved tasks one at a time, with tests |
| [`sdd-verify`](sdd-verify/SKILL.md) | workflow | `verification.md` with evidence; stops at gate 3 |
| [`sdd-minimal`](sdd-minimal/SKILL.md) | workflow | Experimental: one small change, start to finish, with `layrgo spec` keeping the state. Only `layrgo adopt` installs it |
| [`sdd-standard`](sdd-standard/SKILL.md) | workflow | Experimental: larger work in dependent units, with an approved plan and `layrgo spec` keeping the state. Only `layrgo adopt` installs it |
| [`layrgo-backend`](layrgo-backend/SKILL.md) | context | Go modular monolith: boundaries, errors, migrations, oapi-codegen |
| [`layrgo-frontend`](layrgo-frontend/SKILL.md) | context | React + TS: feature folders, generated client, queries, tests |
| [`layrgo-api`](layrgo-api/SKILL.md) | context | Go API-only, layered: package-by-feature rules, `layrgo add feature`, commands |

The workflow and statuses are in [sdd/references/workflow.md](sdd/references/workflow.md).

## Rules for editing skills

- **Workflow skills (`sdd*`) stay generic.** They know about specs and gates,
  not about a language, framework or Layrgo, so they can move to their own
  repository later as a folder move. Stack knowledge goes in the context
  skills. `skills_test.go` enforces it. `sdd-minimal` and `sdd-standard`
  are the exceptions: they depend on the `layrgo` command.
- Each skill is a folder with a `SKILL.md` (frontmatter `name` matching the
  folder, and `description`) and optional `references/`. Templates go in
  `references/`, so `SKILL.md` stays short.
- Skills point to each other ("next: `sdd-plan`"); they don't call each other.
- `sdd/references/plain-language.md` is shared by four skills through a
  relative link (`../sdd/references/plain-language.md`), so it exists once.
  That's why projects link the whole folder, not single skills.

`go test ./skills/` checks frontmatter, size, links and genericity, and that
every skill folder is embedded. `layrgo init` installs the embedded copies
(`embed.go`): the workflow skills plus the context skill for the project's
shape (`layrgo-api` for API-only projects).

## Status

Phase 0 of the full-stack SDD plan (`docs/specs/sdd-phase-0.md`): written by
hand and tested on agents with `scripts/sdd-eval/` and the sample project in
`examples/sdd-sample/`. Results go in `docs/sdd/phase-0-results.md`.
