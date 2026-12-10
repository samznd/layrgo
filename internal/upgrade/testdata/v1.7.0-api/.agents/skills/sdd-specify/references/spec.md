# Spec template (standard track)

Copy into `specs/features/<id>/spec.md`. Delete the guidance in italics.
Leave a section with "None." rather than deleting it.

````markdown
---
id: <NNN-short-name>
status: draft
scope: full-stack        # backend | frontend | full-stack
track: standard
approved:
  spec:
  plan:
  verification:
---

# <Feature name>

## Why

_One paragraph: the problem, for whom, and what changes when it's solved._

## Users and stories

- As a <who>, I want <what>, so that <why>.

## Behaviour

_What the system does, step by step, including what happens when things go
wrong (invalid input, not found, not allowed, conflicts). Describe behaviour,
not code._

## Access

| Endpoint or screen | Who may use it |
|---|---|
| _e.g. Order history page_ | _any signed-in customer, own orders only_ |

## Data

_What information is stored, changed or deleted, in plain words. What existing
data is affected._

## Acceptance criteria

- **AC-1** Given <state>, when <action>, then <observable result>.
- **AC-2** ...

## Out of scope

- _What this feature deliberately does not do._

## Open questions

- _Question — suggested default — blocks AC-n? yes/no_

## Changes

_Filled in when an approved spec is changed: date, what changed, why._
````
