# What works today

Layrgo is being built step by step, and each step ships only once it's been
built, tested and documented. This page tracks what you can use now and what's
still to come.

*Up to date as of **v1.8.0**.*

## Available now

### Apps with screens, and a structure for large apps <span class="status done">v1.8.0</span>

Since v1.8.0, Layrgo can create a complete app: the screens people use (a
website built with React and Vite) and the server behind them, connected by a
written agreement about what they send each other. Both sides are built from
that agreement, and an automatic check fails if one side drifts from it.

The server is organised for large apps: it's split into separate parts, one
per area of the business, and a check stops one part from reaching into
another. You can also choose this structure without screens.

Your assistant builds these apps the same ask-first way.

### Projects where the agent asks first <span class="status done">v1.7.0</span>

Since v1.7.0, `layrgo init` creates projects where the agent writes a
description of each feature, waits for your approval, writes a plan, waits
again, and then builds it and shows you how it checked the result. This is on
by default; [How it works](./guide/how-it-works) walks through it.

[Guided mode](./guide/guided-mode) is available too, for people who don't
write code: approvals come in plain language, and risks are spelled out.

You choose what Layrgo creates: a server program on its own (a Go "API"), or,
since v1.8.0, an app with screens, described above.

### Testing with real AI assistants <span class="status done">tested</span>

Before any of this went into Layrgo, the instructions were tried out on real
assistants:

| Assistant | Finds the instructions | Follows the steps |
|---|---|---|
| Cursor | Yes | Yes. It passed all 10 test situations, and built a complete sign-up and sign-in feature from start to finish while a person approved each step. |
| Claude Code | Yes | Not tested yet |
| Codex | Not tested yet | Not tested yet. The project's instructions tell it where to look. |

Each situation was run once, almost all of them in Cursor, so treat these
results as an early sign rather than a promise. If your assistant skips a step,
tell it to stop and follow the project's instructions.

## Still to come

Layrgo is growing from setting up projects into helping with the whole life of
a project: deciding what to build, building it, checking it and looking after
it. There are no dates yet, and the order can change.

| Step | What it means for you |
|---|---|
| **Small fixes in a project you already have** <span class="status next">being tried out</span> | Your assistant writes down each small fix, and can't mark it done until its checks pass. It's built, but not in a release yet. [Details for developers](./developers/small-changes) |
| **Larger work in a project you already have** <span class="status next">being tried out</span> | The same for bigger changes: your assistant makes a plan, you approve it, and the work is done step by step. It's built, but not in a release yet. [Details for developers](./developers/larger-work) |
| **Upgrading projects made by Layrgo** <span class="status next">being tried out</span> | Projects Layrgo made in v1.7 and v1.8 move to the new way of working, and the features in progress carry on. It's built, but not in a release yet. [Details for developers](./developers/upgrading) |
| **More assistants tested** | The instructions tried out properly in Codex, Claude Code and Cursor. |
| **New projects, and search-friendly websites** | The new way of working in the projects Layrgo creates, and websites that do well in search (Next.js). |
| **Releasing and looking after your app** | Help getting ready to release, and a plain-language handbook of what your app does. |
| **A direct connection for assistants** | Assistants can use Layrgo as a built-in tool (MCP). |
