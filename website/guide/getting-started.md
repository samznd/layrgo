# Getting started

You need two things on your computer:

- **Go**, the programming language Layrgo's projects are written in. Install it
  from [go.dev/dl](https://go.dev/dl/).
- **An AI coding assistant**: [Cursor](https://cursor.com),
  [Claude Code](https://claude.com/claude-code) or Codex.

If you have a developer on your team, they can do the first two steps for you
in a few minutes.

## 1. Install Layrgo

Open a terminal (on a Mac: the Terminal app) and run:

```bash
go install github.com/samznd/layrgo/cmd/layrgo@latest
```

## 2. Create a project

```bash
layrgo init
```

Layrgo asks a few questions. If you're not sure, the suggested answers are
fine. Two of them matter for this guide:

- **Set up spec-driven development?** Answer **Yes**. That's what makes the
  agent stop and ask (it's the default).
- **Are you a software developer?** Answer **No** to get
  [guided mode](./guided-mode).

When it finishes, there's a new folder with your project's name.

## 3. Open it in your AI assistant

Open that folder in your assistant, for example with *File → Open Folder* in
Cursor. The agent reads the project's instructions by itself.

## 4. Ask for a feature

Describe what you want in your own words, for example:

> Let customers save a phone number on their account, so we can call them back.

The agent will ask you a few questions, then show you the description to
approve. From there, follow the [steps](./how-it-works#the-steps): approve the
description, approve the plan, then accept the result.

## If something goes wrong

- **The agent starts writing code without asking.** Tell it: *"Stop. Follow
  the project's instructions: start with the sdd skill and wait for my
  approval."* Then check [what works today](../what-works-today) for your
  assistant.
- **A command fails.** Copy the full message and ask your assistant, or a
  developer, what it means.
