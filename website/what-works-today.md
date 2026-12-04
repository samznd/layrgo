# What works today

Layrgo is being built in phases. Each one ships only when it has been built,
tested and documented. This page says what you can use now and what's still
coming, and it's updated every time a phase ships.

*Last updated for **v1.7.0**.*

## Available now

### Projects that make the agent ask first <span class="status done">v1.7.0</span>

`layrgo init` creates a project where the agent writes a description, waits
for your approval, writes a plan, waits again, then builds and shows you the
evidence. This is on by default. [How it works](./guide/how-it-works).

- **Guided mode** for people who don't write code: plain-language approvals
  and risks spelled out. [Guided mode](./guide/guided-mode).
- **The app itself is a server program** (a Go "API") that other software or
  a future website talks to. It doesn't have its own screens yet; see
  *Coming next*.

### Tested with real AI assistants <span class="status done">tested</span>

Before building this into Layrgo, the instructions were tested on real
assistants:

| Assistant | Finds the instructions | Follows the steps |
|---|---|---|
| Cursor | Yes | Yes: passed all 10 test situations, and built a complete sign-up and sign-in feature from start to finish, with the person approving each step |
| Claude Code | Yes | Not tested yet |
| Codex | Not tested yet | Not tested yet; the project's instructions point it to the right place |

These were single test runs, mostly in one assistant. They're a good early
sign, not a guarantee. If your assistant skips a step, tell it to stop and
follow the project's instructions.

## Coming next

| What | Status | What it means for you |
|---|---|---|
| A website or app with screens (React + Vite) | <span class="status next">Phase 2</span> | Projects get a real user interface, connected to the server, built the same ask-first way |
| A simpler way to grow big projects (modular monolith) | <span class="status next">Phase 2</span> | Large apps stay organised as they grow |
| Search-friendly websites (Next.js), and keeping the website and server in separate places | <span class="status later">Phase 3</span> | For sites that need to rank in search engines, or teams that work separately |
| Helper commands for specs | <span class="status later">Phase 4</span> | Shortcuts to start, list and check feature descriptions |
| Microservices | <span class="status later">Phase 5</span> | For large systems split into several independent services |

When you create a project, Layrgo already lists these options. Picking one
that isn't ready yet tells you which phase brings it, and nothing is
half-built.
