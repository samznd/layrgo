# What works today

Layrgo is being built step by step, and each step ships only once it's been
built, tested and documented. This page tracks what you can use now and what's
still to come.

::: info Not released yet
This site describes the next version of Layrgo. Until it's released, a
developer can install it from the source code; the current release, v1.9.0,
still works the earlier way.
:::

## Available now

### Projects where the agent asks first

`layrgo init` creates a project where the agent writes down each piece of
work, waits for your approval before anything large or risky, and can't call
the work finished until the project's tests pass. [How it works](./guide/how-it-works)
walks through it.

[Guided mode](./guide/guided-mode) is available too, for people who don't
write code: approvals come in plain language, and risks are spelled out.

### Apps with screens, and a structure for large apps

The project is a complete app: the screens people use (a website built with
React and Vite) and the server behind them, connected by a written agreement
about what they send each other. Both sides are built from that agreement, and
an automatic check fails if one side drifts from it. You can also leave the
screens out and have only the server.

The server is organised for large apps: it's split into separate parts, one
per area of the business, and a check stops one part from reaching into
another.

### A check on every proposed change

Projects get an automatic check on GitHub that fails a proposed change (a
"pull request") when a file in it isn't part of work recorded and tested the
Layrgo way.

### AI assistants

| Assistant | Finds the instructions | Follows the steps |
|---|---|---|
| Cursor | Yes | Yes |
| Claude Code | Yes | Not tested yet |
| Codex | Not tested yet | Not tested yet |

If your assistant skips a step, tell it to stop and follow the project's
instructions.

## Ready to try

These are in Layrgo now, but can still change.

| Feature | What it means for you |
|---|---|
| **A project you already have** | Your assistant writes down each change, asks first when it's large or risky, and can't mark it done until its checks pass. [Small changes](./developers/small-changes) · [Larger work](./developers/larger-work) |
| **One command when it's done** | Save the work, run `layrgo done`, and it runs the tests and records the change. A developer and an assistant use the same command. [Details](./developers/small-changes) |
| **Approval in the pull request** | On GitHub, approving the pull request counts as your OK. [Details](./developers/small-changes#when-you-re-asked-to-approve) |
| **Upgrading projects made by Layrgo** | Projects Layrgo made in v1.8 and v1.9 move to the new way of working, and the features in progress carry on. [Details for developers](./developers/upgrading) |

## Why one kind of project

Layrgo used to offer many combinations of tools for the server. Testing it with
AI assistants showed that the useful part wasn't the choice of tools. It was
the way of working: the assistant writes a plan, waits for your approval, and
can't call the work done until the checks pass. Every extra combination spread
the work thinner and made that harder to keep right, so Layrgo now makes one
kind of project, and the effort goes into the way of working and into showing
it works on real projects.

Version 1.9.0 still has the earlier options, for developers who need them.

## Still to come

There are no dates yet, and the order can change.

| Step | What it means for you |
|---|---|
| **Evidence from real projects** | Layrgo used on real features, and a comparison of the same work with and without it. |
| **More assistants tested** | The instructions tried out properly in Claude Code and Codex, as they have been in Cursor. |
| **Search-friendly websites** | Websites that do well in search (Next.js). |
| **Releasing and looking after your app** | Help getting ready to release, and a plain-language handbook of what your app does. |
| **A direct connection for assistants** | Assistants can use Layrgo as a built-in tool (MCP). |
