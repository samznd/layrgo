# Getting started

You'll need three things installed:

- **Git**, which keeps the history of your project. Most computers that have
  been used for coding have it; otherwise see [git-scm.com](https://git-scm.com/downloads).
- **Go**, the programming language Layrgo projects are written in. You can get
  it from [go.dev/dl](https://go.dev/dl/).
- **An AI coding assistant**, such as [Cursor](https://cursor.com),
  [Claude Code](https://claude.com/claude-code) or Codex.

If someone on your team writes code, they can do steps 1 and 2 for you in a few
minutes.

## 1. Install Layrgo

Open a terminal (on a Mac, that's the Terminal app) and run:

```bash
go install github.com/samznd/layrgo/v2/cmd/layrgo@latest
```

## 2. Create a project

```bash
layrgo init
```

Layrgo asks for your project's name, then **"Are you a software developer?"**
Answer No, and it asks only two more things:

- **What will people use?** Choose a website for pages the public visits, a
  dashboard for private screens such as an admin panel, or both. If you're not
  sure, start with a website.
- **Which coding agents will work on this project?** All three are selected.
  Keep them if you don't know yet.

It then shows what you'll get, in plain words, and asks before it makes
anything. Layrgo picks the technology for you and turns on
[guided mode](./guided-mode).

::: info This needs the next release
Layrgo v2.3.2 asks everyone the technical questions first. The suggested
answers work there, and "Are you a software developer?" comes near the end.
:::

The website or dashboard needs [Node.js](https://nodejs.org) and
[pnpm](https://pnpm.io/installation) 12 installed; Layrgo tells you if pnpm is
missing or too old.

Your project keeps its information in SQLite, a database with nothing to
install. It suits an app that runs on one server. If you outgrow it, a developer
can move the project to PostgreSQL.

When it finishes, you'll have a new folder named after your project. Save its
first version, so Layrgo can tell later what changed (replace `shop` with your
project's name):

```bash
cd shop
git init && layrgo spec hook && git add -A && git commit -m "Project made by layrgo init"
```

## 3. Open the project in your assistant

Open that folder in your AI assistant. In Cursor, that's *File → Open Folder*.
The agent finds the project's instructions on its own.

## 4. Ask for something

Describe what you want the way you'd tell a colleague, for example:

> Let customers save a phone number on their account, so we can call them back.

The agent will probably ask a few questions first, then show you its
description of the feature and its plan, and wait for
[your approval](./how-it-works#giving-your-ok). The rest is in
[the steps](./how-it-works#larger-work).

## Already have a project?

You can use Layrgo in a project you already have, in any language, instead of
creating one. The project needs to use Git, as most do. This is new and can
still change.

After step 1, open a terminal in the project's folder and run `layrgo adopt`,
naming the command that runs your project's tests, for example:

```bash
layrgo adopt --check "test=npm test"
```

If you don't know the command, ask whoever set the project up. Layrgo adds
its instructions without changing your code. Then continue from step 3.
For small changes, your assistant asks you first only when there's a risk, such
as personal data. [More for developers](../developers/small-changes)

## If something goes wrong

If the agent starts writing code without asking you first, tell it: *"Stop.
Follow the project's instructions and wait for my approval."* The page on
[what works today](../what-works-today) lists which assistants have been
tested.

If a command fails, copy the whole message and ask your assistant, or a
developer, what it means.
