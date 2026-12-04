# How it works

Layrgo creates new software projects. Along with the code, it leaves
instructions for the AI assistant you build with, whether that's Cursor,
Claude Code or Codex. This guide calls the assistant **the agent**.

The instructions slow the agent down in one particular way. Instead of going
straight from your request to code, it works through the same steps for every
feature, and three times along the way it stops until you reply.

## The steps

1. <span class="agent">spec</span> The agent writes a short description of
   the feature: what it does, who can use it, and a numbered list of things
   you'll be able to check once it's finished.
2. <span class="you">approve</span> You read it and either approve it or ask
   for changes. If your request left something open, the agent asks you about
   it rather than picking an answer itself.
3. <span class="agent">plan</span> The agent works out how to build it: what
   the app will store, what could go wrong, and a list of small tasks.
4. <span class="you">approve</span> You approve the plan.
5. <span class="agent">build</span> The agent builds the tasks one at a time
   and writes automated tests as it goes.
6. <span class="agent">verify</span> The agent goes back to the list from step
   1 and checks each item, noting what passed, what failed and anything it
   couldn't check.
7. <span class="you">accept</span> You look over the results. Once you accept
   them, the feature is done.

The blue steps are the agent's. The amber ones are yours, and the work waits
for you at each of them.

## Small fixes

A small bug fix skips the full plan. The agent writes a short note saying what's
wrong, how it will fix it and how to check the fix. You approve that once, and
it goes on to fix and check. When it asks for that first approval, it tells you
which route it's taking and why, and you can ask for the full one instead.

## Where things are kept

Every feature gets a folder in the project, under `specs/features/`, holding its
description, plan, task list and verification. The top of the description
records where the feature stands, for example still waiting for your approval,
or done. You, the agent, or a developer who joins later can open it and see.

## When the plan turns out wrong

Sometimes the agent discovers halfway through that the description can't work
as written. Say it assumes a login system the app doesn't have. The agent
stops at that point, explains what it found, suggests how to change the
description, and waits for you to approve the new version. It won't build
something different from what you agreed without asking.

## What the stops caught in testing

In our tests, the problems turned up during the reviews. Reviewing the plan for
a sign-up feature showed that the app would have revealed which email addresses
had accounts. It was fixed with one change to the plan, before any code was
written.

Next: [Guided mode](./guided-mode), if you don't write code yourself.
