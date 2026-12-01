---
id: 001-sign-in
status: spec-approved
scope: full-stack
track: standard
approved:
  spec: 2026-12-01
  plan:
  verification:
---

# Sign in to see notes

## Why

Anyone who opens the app can read every note. Only staff should.

## Users and stories

- As the owner, I want staff to sign in with an email and a password before
  they can see or add notes, so that strangers can't read them.

## Behaviour

- Opening the app without being signed in shows a sign-in page.
- Staff accounts are created by the owner with a command; there is no public
  sign-up.
- After signing in, staff stay signed in for 7 days on that device, or until
  they choose "Sign out".
- Five wrong passwords in a row for one email lock that account for 15
  minutes.

In plain words: the app's screens and the server will check who is asking
before showing or saving any note.

## Access

| Endpoint or screen | Who may use it |
|---|---|
| Sign-in page | anyone |
| Notes list, note page, add note | signed-in staff |
| Sign out | signed-in staff |

## Data

The app will store staff accounts: email and a protected (hashed) form of the
password, and which devices are signed in.

## Acceptance criteria

- **AC-1** Opening the notes page without signing in shows the sign-in page instead.
- **AC-2** Signing in with a staff email and the right password shows the notes page.
- **AC-3** Signing in with a wrong password shows "Email or password is wrong" and stays on the sign-in page.
- **AC-4** After five wrong passwords in a row, even the right password is refused for 15 minutes, with "Too many attempts, try again later".
- **AC-5** After "Sign out", opening the notes page shows the sign-in page.
- **AC-6** A signed-in device is still signed in after closing and reopening the browser, for up to 7 days.

## Out of scope

- Public sign-up, password reset, sign-in with Google or similar.

## Open questions

None.

## Changes

None.
