# Getting started

You'll need two things installed:

- **Go**, the programming language Layrgo projects are written in. You can get
  it from [go.dev/dl](https://go.dev/dl/).
- **An AI coding assistant**, such as [Cursor](https://cursor.com),
  [Claude Code](https://claude.com/claude-code) or Codex.

If someone on your team writes code, they can do steps 1 and 2 for you in a few
minutes.

## 1. Install Layrgo

Open a terminal (on a Mac, that's the Terminal app) and run:

```bash
go install github.com/samznd/layrgo/cmd/layrgo@latest
```

## 2. Create a project

```bash
layrgo init
```

Layrgo will ask you some questions. If you're unsure, the suggested answers
work. The first asks whether your app has screens: the suggested answer,
**React + Vite**, gives you a website and the server behind it. That one needs
[Node.js](https://nodejs.org) and [pnpm](https://pnpm.io/installation)
installed; Layrgo tells you if they're missing. Two other questions affect what
this guide describes:

- **Set up spec-driven development?** Answer Yes. This is what makes the agent
  stop and ask, and it's already the default.
- **Are you a software developer?** Answer No if you'd like
  [guided mode](./guided-mode).

When it finishes, you'll have a new folder named after your project.

## 3. Open the project in your assistant

Open that folder in your AI assistant. In Cursor, that's *File → Open Folder*.
The agent finds the project's instructions on its own.

## 4. Ask for something

Describe what you want the way you'd tell a colleague, for example:

> Let customers save a phone number on their account, so we can call them back.

The agent will probably ask a few questions first, then show you its
description of the feature. From there, follow [the steps](./how-it-works#the-steps):
approve the description, approve the plan, and accept the result at the end.

## Already have a project?

You can use Layrgo in a project you already have, in any language, instead of
creating one. The project needs to use Git, as most do. This is new and can still change.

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
Follow the project's instructions and wait for my approval."* The page on [what works today](../what-works-today) lists which
assistants have been tested.

If a command fails, copy the whole message and ask your assistant, or a
developer, what it means.
