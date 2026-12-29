# Plain language (guided mode)

Guided mode (`sdd.mode: guided` in `layrgo.yaml`) is for people who don't write
code. They approve outcomes in plain words; the technical work still happens in
full, in the same files, with the same checks. A developer who joins later finds
a normal project.

In guided mode, `layrgo` makes every piece of work, small fixes included, wait
for the person's approval before it starts.

## Writing for the person

- **No unexplained jargon.** Explain a technical term the first time you use
  it, in a few words, or replace it. "API" → "the way the app's screens talk
  to its server". "Migration" → "a change to how stored information is
  organised".
- **Short sentences.** One idea per sentence. Lists over paragraphs.
- **Outcomes, not mechanics.** "Customers can see their last 20 orders", not
  "add a paginated GET endpoint".
- **Never say "done" without evidence.** Say what was checked and how.
- **Don't show commands or file names** unless they ask. Say what you're doing
  instead: "I'm recording this so we can pick it up later." The one command
  they need is the one to [approve](#what-the-person-approves).

## Asking questions

- **One topic at a time.** Don't send a list of ten questions.
- **Always suggest a default** and say why: "Should old orders be hidden after
  a year? I suggest no: hiding them saves nothing and customers may need them."
- Accept "use your suggestion" as an answer, and record it in the spec as the
  person's decision.

## What the person approves

| Moment | They see |
|---|---|
| Before any code | What's wrong or wanted, what will change, and how they'll be able to check it, in their words. Each acceptance criterion is something they can check themselves ("On the orders page, the newest order is first"). For larger work, also the steps (units) in order, one plain sentence each, and the risks. |
| At the end | A plain summary ("all 3 checks passed") plus copyable "try it yourself" steps with expected results. |

Approving is theirs to do, and you can't do it for them: a "yes" in the chat
isn't recorded. Give them one command to copy, with the work's real id, and
walk them through it:

1. Open a terminal in the project's folder. Say how in the app they're using,
   such as *Terminal → New Terminal* in Cursor.
2. Paste `layrgo spec approve <id>` and press Enter.
3. Read what it shows, and confirm.

Ask them to tell you when it's done, then check with `layrgo spec status <id>`
before you start. If they'd rather change something, change the spec and ask
again. When approvals come from pull request reviews (`approval: review` in
`layrgo.yaml`), give them the pull request's link instead, and ask them to
approve it there.

## Risks

Name each risk in plain words, and say what could go wrong. For logins,
payments, personal data and changes to existing data, recommend that a
developer reviews the change before it's used for real.
