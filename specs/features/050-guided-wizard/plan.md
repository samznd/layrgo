# Plan: the wizard speaks plainly to people who don't write code

## Design

### The order

"Are you a software developer?" moves from near the end to second, right after
the project's name. **Yes** leads to the same questions as now, in the same
order, without that one.

### After No

```text
? What is your project name? shop
? Are you a software developer? No
? What will people use?
> A website: pages the public visits, such as a shop or a landing page
  A dashboard: private screens for you or your team, such as an admin panel
  A website and a dashboard
? Which coding agents will work on this project?

Here's what you'll get:

  A website, made with Next.js. Search engines can find its pages.
  A dashboard, made with React. It's for private screens.
  They share one look: change a colour once and both change.
  A database that needs nothing installed (SQLite).
  Guided mode: your agent explains each change in plain words and waits for
  your OK.

? Make this project? (Y/n)
```

| Question today | After No |
|---|---|
| Framework for each app | Not asked. The suggested one: Next.js for a website, React + Vite for a dashboard |
| *Other: I'll list them* and *None, only the API* | Not offered. Both need a developer's judgment, and `--app` still does them |
| Use this layout? | Replaced by the summary. No goes back to the question about apps |
| Database | Not asked. SQLite, because PostgreSQL needs Docker, which Getting started doesn't list |
| Set up spec-driven development? | Not asked. Guided mode is part of it, so it's on |
| Which coding agents? | Asked as now |

### What doesn't change

Flags, and what each choice makes. `--sdd-mode guided` without a name is still
an error, as every flag is. The skills and `AGENTS.md` already handle guided
mode.

## Units

### U1: The questions

- Criteria: AC-1, AC-2, AC-3, AC-4, AC-5

The new order, the short path and the summary. Tests answer the questions both
ways, go back once, and compare what a developer gets with today. It's run in a
real terminal of 80 columns, and `make check` runs in a project made by
answering No.

### U2: The docs

- Criteria: AC-6
- Depends on: U1

The guided mode page, Getting started (which still says the first question
suggests React + Vite), `init`'s page and the changelog.

## Risks

- **SQLite is chosen for them.** It suits one server, which is where most such
  projects start. Moving to PostgreSQL later is a developer's job: the SQL is
  written to work on both, but existing data has to be moved. The summary names
  the database, and Getting started will say this.
- **A developer sees one question earlier than before.** Anyone scripting the
  wizard by sending it keystrokes would notice; scripts should use flags.
