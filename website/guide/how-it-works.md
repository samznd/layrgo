# How it works

Layrgo sets up a software project so that work on it follows steps you can
check. An AI assistant such as Cursor, Claude Code or Codex can do the work, or
a developer can, with the same commands. This guide calls the assistant **the
agent**.

The agent writes down what it's doing, waits for your OK when the work is big
or risky, and can't call anything finished until the project's own tests pass.
The `layrgo` command checks each of these, so an agent that tries to skip a
step is stopped.

## Small fixes

1. <span class="agent">fix</span> The agent makes the fix and writes a test
   for it.
2. <span class="agent">check</span> It saves the work, and one command,
   `layrgo done`, writes a short note (what was wrong, what changed, and how
   you can check it) and runs the project's tests. Only when they pass is the
   fix marked finished.

If the fix touches something risky, such as logins, payments, personal
information or deleting data, the agent writes the note first, and stops for
<span class="you">your OK</span> before it changes anything.

## Larger work

1. <span class="agent">describe</span> The agent writes what the feature does,
   who can use it, and a list of things you'll be able to check once it's
   finished. If your request left something open, it asks you rather than
   picking an answer itself.
2. <span class="agent">plan</span> It works out how to build it, in a few
   steps, each with the tests that prove it.
3. <span class="you">approve</span> You read the description and the plan, and
   approve them or ask for changes. Nothing is built before this.
4. <span class="agent">build</span> The agent builds the steps in order, and
   each one is finished only when its tests pass.

The blue steps are the agent's. The amber ones are yours, and the work waits
for you at each of them. If you change the description or the plan after
approving it, your approval no longer counts and the agent asks again.

## Giving your OK

Approving takes one command, which the agent gives you. Run it in a terminal
opened in the project's folder. It shows you the work and asks you to confirm.
The agent can't do this for you. If your project is on GitHub, you can approve
the pull request there instead.

## Where things are kept

Every piece of work gets a folder in the project, under `specs/features/`,
holding its description, its plan and a record of where it stands: who
approved it and when, and which tests passed on which version of the code. You,
the agent, or a developer who joins later can open it and pick up where things
stopped.

## When the plan turns out wrong

Sometimes the agent discovers halfway through that the plan can't work as
written. Say it assumes a login system the app doesn't have. The agent stops,
explains what it found, suggests a change, and waits for you to approve the
new version. It won't build something different from what you agreed without
asking.

## A check on every change

Projects also get an automatic check that runs whenever someone proposes a
change on GitHub (a "pull request"). It fails if any file in the change isn't
part of work that was recorded and tested this way, and names the file.

Next: [Guided mode](./guided-mode), if you don't write code yourself.
