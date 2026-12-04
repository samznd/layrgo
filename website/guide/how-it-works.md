# How it works

Layrgo is a tool that creates a new software project. It also gives the AI
assistant that works on the project, such as Cursor, Claude Code or Codex, a
set of instructions to follow. This guide calls that assistant **the agent**.

Those instructions change one thing about how the agent works: it doesn't jump
straight to writing code. It goes through the same steps for every feature,
and at three of them it stops and waits for you.

## The steps

1. <span class="agent">spec</span> The agent writes a short description of the
   feature: what it does, who can use it, and a numbered list of things you'll
   be able to check when it's done.
2. <span class="you">approve</span> You read it and say yes, or ask for
   changes. If something wasn't clear in your request, the agent asks you
   instead of guessing.
3. <span class="agent">plan</span> The agent writes how it will build the
   feature, what information the app will store, any risks, and a list of
   small tasks.
4. <span class="you">approve</span> You approve the plan.
5. <span class="agent">build</span> The agent builds the feature one task at a
   time, with automated tests for each.
6. <span class="agent">verify</span> The agent checks every item on the list
   from step 1 and writes down the evidence: what passed, what didn't, and
   what it couldn't check.
7. <span class="you">accept</span> You accept the result, and the feature is
   done.

Blue steps are the agent's work. Amber steps are yours: nothing moves on until
you take them.

## Small fixes take a shorter path

A small bug fix doesn't need a full plan. The agent writes a short note with
the problem, the fix and how to check it, you approve it once, and it goes
straight to building and checking. The agent says which path it's taking and
why when it asks for your first approval, and you can ask for the other one.

## Where everything is saved

Each feature gets its own folder in the project, under `specs/features/`. It
holds the description, the plan, the task list and the verification. Its
status is written at the top of the description (for example *waiting for
approval* or *done*), so you, the agent, or a developer who joins later can
always see where things stand.

## What happens if the plan turns out wrong

Sometimes the agent finds out, while building, that the description can't
work as written. For example, it relies on a login system the app doesn't
have. The agent stops, explains the problem, proposes a change to the
description, and waits for you to approve it again. It doesn't quietly build
something different.

## Why the stops matter

When we tested this, the problems were caught **at the stops**: in one
feature, reviewing the plan found a weakness that would have let anyone find
out which email addresses had accounts, before any code existed. Fixing it
there took a sentence. After launch, it would have been a security problem.

Next: [Guided mode](./guided-mode), if you don't write code yourself.
