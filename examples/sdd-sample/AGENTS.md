# AGENTS.md

**sample** is a full-stack app: a Go API (`backend/`) and a React + TypeScript
client (`frontend/`), joined by an OpenAPI contract (`api/openapi.yaml`). How
it was set up is in `layrgo.yaml`. The project's rules are in
`specs/constitution.md`; read it before changing anything.

## How work happens here

Start every feature, fix or change with the **`sdd`** skill. It finds where the
work stands and names the next skill (`sdd-specify`, `sdd-plan`,
`sdd-implement`, `sdd-verify`). For stack details, load **`layrgo-backend`**
and **`layrgo-frontend`**. Skills live in `.agents/skills/`.

**Gate rule.** Write no application code until a person has approved the
feature's spec and plan (status `plan-approved` in its `spec.md`; light track:
`spec-approved`). Stop at every gate and wait for the person to say it's
passed; never approve on their behalf.

## Commands

```bash
make install           # frontend packages
make dev               # backend :8080 + frontend :5173
make generate          # after changing api/openapi.yaml
make lint && make test # must pass before any task is ticked
make check             # everything CI runs, including e2e
```

If a skill isn't available in your tool, open its `SKILL.md` in
`.agents/skills/<name>/` and follow it.
