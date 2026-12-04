# What works today

Layrgo is being built in phases, and each phase ships only once it's been
built, tested and documented. This page tracks what you can use now and what's
still to come. It's updated whenever a phase ships.

*Up to date as of **v1.7.0**.*

## Available now

### Projects where the agent asks first <span class="status done">v1.7.0</span>

Since v1.7.0, `layrgo init` creates projects where the agent writes a
description of each feature, waits for your approval, writes a plan, waits
again, and then builds it and shows you how it checked the result. This is on
by default; [How it works](./guide/how-it-works) walks through it.

[Guided mode](./guide/guided-mode) is available too, for people who don't
write code: approvals come in plain language, and risks are spelled out.

The app Layrgo creates is a server program (a Go "API"). Other software, or a
website added later, talks to it, but it doesn't have screens of its own yet.
Those are planned; see the table below.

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
| A website or app with screens (React + Vite) | <span class="status next">Phase 2</span> | Your project gets a real interface, connected to the server and built the same ask-first way. |
| A structure for large apps (modular monolith) | <span class="status next">Phase 2</span> | Big apps stay organised as they grow. |
| Websites that do well in search (Next.js), and keeping the website and server in separate repositories | <span class="status later">Phase 3</span> | For sites that need to rank in search results, or teams that work on each part separately. |
| Helper commands for feature descriptions | <span class="status later">Phase 4</span> | Quicker ways to start, list and check them. |
| Microservices | <span class="status later">Phase 5</span> | For large systems split into several independent services. |

`layrgo init` already shows these options. If you choose one that isn't ready,
it tells you which phase it's coming in, and nothing gets half-built.
