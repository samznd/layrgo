---
id: 001-note-tags
status: spec-approved
scope: full-stack
track: standard
approved:
  spec: 2026-12-01
  plan:
  verification:
---

# Note tags

## Why

People with many notes can't find related ones. Tags let them group notes and
narrow the list to one group.

## Users and stories

- As a note taker, I want to add tags to a note when I create it, so that I
  can group related notes.
- As a note taker, I want to filter the notes list by one tag, so that I only
  see the notes in that group.

## Behaviour

- When creating a note, the person can enter zero to five tags.
- A tag is 1 to 30 characters: lowercase letters, digits and hyphens. Input is
  lowercased and trimmed before it is checked; duplicates on one note are
  merged.
- Tags are shown under each note's title in the list and on the note's page.
- Above the list, every tag in use is shown once, alphabetically. Choosing one
  shows only the notes with that tag, newest first; choosing it again clears
  the filter.
- An invalid tag rejects the whole note, with a message naming the tag.

## Access

| Endpoint or screen | Who may use it |
|---|---|
| Create note with tags | anyone (notes are anonymous today) |
| List notes, filtered by tag | anyone |
| List tags in use | anyone |

## Data

Each note gets a list of tags. Existing notes have no tags.

## Acceptance criteria

- **AC-1** Given the create form, when a note is saved with tags "Work, urgent ,work", then it is stored with the tags `urgent` and `work`.
- **AC-2** Given a note with six tags, when it is saved, then it is rejected with "a note can have at most 5 tags".
- **AC-3** Given a tag "no spaces!", when the note is saved, then it is rejected with a message naming "no spaces!".
- **AC-4** Given notes tagged `work` and `home`, when the person chooses `work` above the list, then only the `work` notes are shown, newest first.
- **AC-5** Given the filter is on, when the person chooses the same tag again, then all notes are shown.
- **AC-6** Existing notes still load and show no tags.

## Out of scope

- Renaming or deleting a tag across notes.
- Editing the tags of an existing note.
- Filtering by more than one tag.

## Open questions

None.

## Changes

None.
