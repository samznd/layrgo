# What works today

Layrgo is being built step by step, and each step ships only once it's been
built, tested and documented. This page tracks what you can use now and what's
still to come.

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
React and Vite, or with Next.js) and the server behind them, connected by a written agreement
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

### What testing showed

Layrgo has been used on real work: a feature in Layrgo itself and one in a
website. It was also compared with working without it. The same assistant
(Cursor's) was asked nine times to add a command that deletes notes older than
a number of days: three times with no help, three times with a typical
instructions file, and three times with Layrgo.

| | No help | Instructions file | Layrgo |
|---|---|---|---|
| Asked before writing code that deletes notes | 0 of 3 | 2 of 3 | 3 of 3 |
| Asking for 0 days deleted every note | 1 of 3 | 3 of 3 | 0 of 3 |
| Saved the work | 0 of 3 | 3 of 3 | 3 of 3 |
| Time the assistant took, roughly | 1–2 min | 1–2 min | 3–7 min |
| Times it needed you | 0 | 0–1 | 2–3 |

With Layrgo, the assistant wrote down what every value should do before it
wrote any code, so the risky case was settled with you first. The price is a
few more minutes and two or three answers from you. It was one assistant and
one change, so it shows a pattern, not a guarantee.
[The full write-up](https://github.com/samznd/layrgo/blob/master/docs/sdd/m4-comparison.md)
has the details.

## Ready to try

These are in Layrgo now, but can still change.

| Feature | What it means for you |
|---|---|
| **A project you already have** | Your assistant writes down each change, asks first when it's large or risky, and can't mark it done until its checks pass. [Small changes](./developers/small-changes) · [Larger work](./developers/larger-work) |
| **One command when it's done** | Save the work, run `layrgo done`, and it runs the tests and records the change. A developer and an assistant use the same command. [Details](./developers/small-changes) |
| **Approval in the pull request** | On GitHub, approving the pull request counts as your OK. [Details](./developers/small-changes#when-you-re-asked-to-approve) |
| **Websites that do well in search** | Start a project with a Next.js frontend: its pages are built on a server, so they arrive with their content and search engines can read them. [Details for developers](./developers/cli/init) |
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
| **More assistants tested** | The instructions tried out properly in Claude Code and Codex, as they have been in Cursor. |
| **Releasing and looking after your app** | Help getting ready to release, and a plain-language handbook of what your app does. |
| **A direct connection for assistants** | Assistants can use Layrgo as a built-in tool (MCP). |
