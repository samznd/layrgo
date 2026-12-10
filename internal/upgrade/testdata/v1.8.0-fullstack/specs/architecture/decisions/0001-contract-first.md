# 0001. The OpenAPI file is the contract; code is generated from it

Status: accepted · set by the project template

## Context

The backend and the frontend must agree on every request and response.
Either the contract is written first and both sides follow it, or one side's
code is the source and the contract is derived from it.

## Decision

`api/openapi.yaml` is written and approved first (at the plan gate of each
feature), and code is generated from it with `make generate`:

- backend: oapi-codegen, strict server, net/http (`backend/internal/api/`);
- frontend: openapi-typescript types + openapi-fetch client (`frontend/src/api/`).

Generated files are committed, start with a "generated, do not edit" header,
and are never edited by hand. CI runs `make check-generated`, which fails when
they don't match the contract, and the backend's spec test fails when the
contract is invalid or an operation doesn't state its auth requirement.

Generating the contract from Go code is ruled out: the code would become the
contract, and reviewing the contract at the plan gate would lose its meaning.

## Consequences

- An API change is visible as a contract diff in review, before any code.
- The compiler lists every operation the backend hasn't implemented, and every
  frontend call that no longer matches.
- Adding an endpoint takes one extra step (`make generate`).
