# Plain language (guided mode)

Guided mode (`sdd.mode: guided`) is for people who don't write code. They
approve outcomes in plain words; the technical work still happens in full, in
the same files, with the same checks. A developer who joins later finds a
normal project.

## Writing for the person

- **No unexplained jargon.** Explain a technical term the first time you use
  it, in a few words, or replace it. "API" → "the way the app's screens talk
  to its server". "Migration" → "a change to how stored information is
  organised".
- **Short sentences.** One idea per sentence. Lists over paragraphs.
- **Outcomes, not mechanics.** "Customers can see their last 20 orders", not
  "add a paginated GET endpoint".
- **Never say "done" without evidence.** Say what was checked and how.

## Asking questions

- **One topic at a time.** Don't send a list of ten questions.
- **Always suggest a default** and say why: "Should old orders be hidden after
  a year? I suggest no: hiding them saves nothing and customers may need them."
- Accept "use your suggestion" as an answer, and record it in the spec as the
  person's decision.

## What the person approves

| Gate | They see |
|---|---|
| 1. Spec | The full spec, with the API and data sections summarised in plain words. Acceptance criteria must be things they can check themselves ("On the orders page, the newest order is first"). |
| 2. Plan | The five-part summary only (see `sdd-plan`). The full plan is still written. |
| 3. Verify | A plain summary ("6 of 7 passed", reasons for the rest) plus copyable "try it yourself" steps with expected results. |

## Risk flags

In guided mode, any of these must appear under **Risks**, and the first four
need a recommendation that a developer reviews the change before it ships:

1. Logins, passwords or sessions
2. Payments or financial data
3. Sensitive personal data (health, ID numbers, children's data; also contact
   details such as phone numbers and home addresses)
4. Deleting, moving or converting existing data
5. A new third-party service (cost, and data leaving the app)
6. Anything outside the approved spec
