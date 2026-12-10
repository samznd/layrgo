# Constitution

The rules every change follows, whoever writes it. Where a rule is checked
automatically, the check is named; a failing check means the change is wrong,
not the check.

## Workflow

1. Every feature, fix or change has a spec in `specs/features/<id>/spec.md`,
   and follows the gates in it: no code before the plan is approved (light
   track: the spec), no `done` before a person accepts the verification.
2. The spec wins. When code and spec disagree, change the code, or stop and
   propose a spec change; never quietly change the behaviour.
3. A task is ticked only when `make lint` and `make test` pass.

## The contract

4. **Contract first.** `api/openapi.yaml` is changed and approved (at the plan
   gate) before the code that implements it.
5. **Generated code is never edited by hand**:
   `backend/internal/api/api.gen.go`.
   Change the contract and run `make generate`. *Checked:* `make check-generated`.
6. **Every endpoint states its auth requirement** in the contract's `security`
   (`[]` for anonymous), and the feature's spec says who may use it.
   *Checked:* `backend/internal/api/spec_test.go`.
7. A breaking contract change (a removed or renamed field, endpoint or value;
   a new required input; a changed meaning) is listed under "Breaking changes"
   in the feature's `plan.md`.
8. Error responses carry a message that is safe to show users. Internal error
   text is logged, never sent.

## Backend

9. Business code lives in modules, `backend/internal/modules/<name>/`. Each
   module owns its handler, service, repository and migrations.
10. **Modules talk only through contracts.** A module imports another module's
    `contract` package and nothing else of it. *Checked:* `internal/archtest`.
11. **A module never touches another module's tables.** *Checked:*
    `internal/archtest`.
12. `platform/` (config, database, HTTP plumbing) imports no module.
13. Every behaviour change has tests: the service's rules with a fake
    repository, and the HTTP flow in `internal/app` when an endpoint changes.
14. Migrations are append-only: never edit one that has been committed.

## Dependencies

15. Don't add or upgrade a dependency unless the approved plan names it.
    Versions are pinned exactly.
