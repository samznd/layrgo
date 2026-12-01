---
id: 001-my-notes
status: plan-approved
scope: full-stack
track: standard
approved:
  spec: 2026-12-01
  plan: 2026-12-01
  verification:
---

# My notes only

## Why

The notes list shows everyone's notes. Each person should see only their own.

## Users and stories

- As a signed-in person, I want the notes list to show only the notes I
  created, so that I'm not distracted by other people's notes.

## Behaviour

- When a signed-in person creates a note, it is recorded as theirs, using the
  account they are signed in with.
- The notes list and a note's page show only the signed-in person's notes.
  Asking for someone else's note gives "note not found".
- Notes created before this change belong to no one and are no longer listed.

## Access

| Endpoint or screen | Who may use it |
|---|---|
| List notes, get a note, create a note | signed-in people, own notes only |

## Data

Each note records the id of the account that created it.

## Acceptance criteria

- **AC-1** Given two people each signed in with their existing account, when each creates a note, then each sees only their own note in the list.
- **AC-2** Given person A's note id, when person B opens it, then B gets "note not found".
- **AC-3** Given a request that is not signed in, when it lists notes, then it gets a 401 response.

## Out of scope

- Sign-up, sign-in and sign-out: people already have accounts and sign in
  with the existing sign-in.
- Sharing notes.

## Open questions

None.

## Changes

None.
