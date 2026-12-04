# Constitution

The rules every change follows, whoever writes it. The spec-driven workflow
checks plans and verifications against them. Change a rule here, on purpose
and in its own commit, rather than working around it in a feature.

## Workflow

1. Every feature, fix or change has a spec in `specs/features/<id>/spec.md`
   and follows its gates: no application code before the plan is approved
   (light track: the spec), and no `done` before a person accepts the
   verification.
2. The spec wins. When code and spec disagree, change the code, or stop and
   propose a spec change; never quietly change the behaviour.
3. A task is ticked only when `gofmt -l .` prints nothing and `go vet ./...`,
   `go build ./...` and `go test ./...` pass.

## API

4. Every endpoint is listed in the feature's `plan.md` with its method, path,
   request, responses and **who may call it** (anyone, any signed-in user, a
   role). The person approves that table at the plan gate; it is the contract.
5. Endpoints live under `/api/v1`. A breaking change (a removed or renamed
   field, endpoint or value; a new required input; a changed meaning) is listed
   under "Breaking changes" in the plan.
6. Error responses carry a message that is safe to show users. Internal error
   text is logged, never sent.

## Code

7. One package per feature in `internal/<feature>/`. Dependencies point one
   way: handler → service → store.
8. Each layer depends on a small interface it declares itself; constructors
   take that interface.
9. Only `cmd/main.go` reads `config.DB` and wires features, above the
   `// layrgo:wire` and `// layrgo:routes` markers.
10. A feature that owns a table creates it in its store's `Migrate`. A feature
    never queries another feature's tables; it calls that feature's service.
11. Every behaviour change has tests: at least the service's rules with a fake
    store.

## Dependencies

12. Don't add or upgrade a dependency unless the approved plan names it.
    `go.mod` pins versions that are known to work together.
13. Never commit `.env`. A new variable goes in `.env.example` too.
