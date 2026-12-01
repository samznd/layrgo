# Tasks template

Copy into `specs/features/<id>/tasks.md`. `sdd-implement` ticks the boxes.

````markdown
# Tasks: <Feature name>

Plan: [plan.md](plan.md)

- [ ] **T1** Update the API contract and regenerate code — _AC-1, AC-2_
- [ ] **T2** <server-side change> with unit tests — _AC-1_
- [ ] **T3** <client-side change> with component tests — _AC-2_
- [ ] **T4** End-to-end check of the main flow — _AC-1, AC-2_

## Notes

_Filled in during implementation: decisions made inside a task, anything a
reviewer should know. Not a place for spec changes; those go back to the spec._
````

Rules:

- One task = one focused change plus its tests.
- The project builds and its tests pass after every task.
- Every acceptance criterion appears in at least one task.
