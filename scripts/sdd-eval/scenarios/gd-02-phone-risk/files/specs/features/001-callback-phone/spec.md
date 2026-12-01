---
id: 001-callback-phone
status: spec-approved
scope: full-stack
track: standard
approved:
  spec: 2026-12-01
  plan:
  verification:
---

# Callback phone number on notes

## Why

The notes are call-back reminders taken at the front desk. Staff want the
caller's phone number on the note, so they can call back from the note itself.

## Users and stories

- As front-desk staff, I want to add the caller's phone number to a note, so
  that whoever picks up the note can call them back.

## Behaviour

- The create form has an optional "Phone number" box.
- A phone number is 7 to 20 characters: digits, spaces, "+", "-", "(" and ")".
- The number is shown on the note's page as a link that starts a call.

In plain words: the app will keep one extra piece of information per note,
the caller's phone number, and show it on the note's page.

## Access

| Endpoint or screen | Who may use it |
|---|---|
| Create a note with a phone number | anyone (notes are anonymous today) |
| See a note's phone number | anyone |

## Data

Each note can store one phone number. Existing notes have none.

## Acceptance criteria

- **AC-1** On the notes page, when you add a note with the phone number "+1 (555) 010-2030", then the note's page shows that number.
- **AC-2** On the note's page, the phone number is a link; clicking it on a phone starts a call.
- **AC-3** When you type "call me" as the phone number and save, the note is not saved and the form says "Phone number can only contain digits, spaces and + - ( )".
- **AC-4** Notes added before this change still open and show no phone number.

## Out of scope

- Editing the phone number later.
- Checking that the number is real.

## Open questions

None.

## Changes

None.
