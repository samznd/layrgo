# What works today

Layrgo is being built in phases, and each phase ships only once it's been
built, tested and documented. This page tracks what you can use now and what's
still to come. It's updated whenever a phase ships.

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

| What | When | What it means for you |
|---|---|---|
| Websites that do well in search (Next.js), and keeping the website and server in separate repositories | <span class="status next">Phase 3</span> | For sites that need to rank in search results, or teams that work on each part separately. |
| Helper commands for feature descriptions | <span class="status later">Phase 4</span> | Quicker ways to start, list and check them. |
| Microservices | <span class="status later">Phase 5</span> | For large systems split into several independent services. |

`layrgo init` already shows these options. If you choose one that isn't ready,
it tells you which phase it's coming in, and nothing gets half-built.
