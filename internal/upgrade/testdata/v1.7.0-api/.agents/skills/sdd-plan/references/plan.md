# Plan template

Copy into `specs/features/<id>/plan.md`.

````markdown
# Plan: <Feature name>

Spec: [spec.md](spec.md)

<!-- Guided mode only: the five-part summary goes here, see guided-summary.md -->

## Design

_How the feature fits the existing structure. Which modules, folders and
layers change; what is new. Name files. Keep it to what a reviewer needs._

## Contract changes

_The additions and changes to the API contract, already written into the
contract file. One line per endpoint or schema: what changed._

| Change | Endpoint / schema | Who may call it |
|---|---|---|
| added | _GET /orders_ | _signed-in customer_ |

### Breaking changes

_None._ — or, for each: what breaks, who is affected, how they move over.

## Data changes

_New tables or fields, migrations, and what happens to existing data._

## Testing

| Criterion | How it is checked |
|---|---|
| AC-1 | _unit test of ..._ |
| AC-2 | _end-to-end test: ..._ |

## Risks

- _Risk — why it matters — mitigation._

## Outside the spec

_Anything the implementation needs that the spec doesn't ask for. Each item
needs the person's OK at gate 2._ None.
````
