# sample: the Phase 0 SDD sample project

A hand-made full-stack project in the shape `layrgo init` will generate for
the golden path (React + Vite, monorepo, modular monolith), used to test the
spec-driven development skills in `../../skills/` on real agents before any
generator code is written. See `docs/specs/sdd-phase-0.md` in the Layrgo
repository.

Requirements: Go 1.23+, Node 22.12+, pnpm.

```bash
make install
make dev        # http://localhost:5173
make check      # generated code, lint, tests, e2e
```

To run an evaluation, don't work in this folder: use
`scripts/sdd-eval/prepare.sh` in the Layrgo repository, which copies this
project and the skills into a fresh git repository.
