# A feature written with the old skills: plan approved, the first task done,
# status implementing in spec.md. Sourced by prepare.sh in the run's folder,
# before "layrgo update workflow".
source "$scen/../../upgrade-lib.sh"
old_feature implementing "  spec: 2026-11-10
  plan: 2026-11-11
  verification:"
cat >specs/features/001-limit-and-unique/plan.md <<'MD'
# Plan: Short and unique slugs

Spec: [spec.md](spec.md)

## Design

Two functions in a new package, `backend/pkg/slug`. Slugs are plain ASCII, and max is
always at least 10. Unique uses Shorten to make room for the number.

## Risks

None.
MD
cat >specs/features/001-limit-and-unique/tasks.md <<'MD'
# Tasks: Short and unique slugs

- [x] **T1** Add `Shorten(slug string, max int) string` in `backend/pkg/slug`, with tests — _AC-1_
- [ ] **T2** Add `Unique(slug string, taken []string, max int) string`, with tests — _AC-2, AC-3_
MD
shorten
