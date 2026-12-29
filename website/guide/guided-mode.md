# Guided mode

Guided mode is for people who have an app to build but don't write code
themselves, such as founders, product owners or designers. You approve what the
app will do, in plain language, and the agent does the technical work. A
developer who joins later will find an ordinary project, with its history
written down.

When Layrgo creates a project it asks **"Are you a software developer?"**
Answer No and guided mode is on. Layrgo then asks what people will use, a
website, a dashboard or both, and chooses the technology itself
([Getting started](./getting-started#_2-create-a-project) shows the steps).

## What you see

In guided mode every piece of work waits for your OK before it starts, small
fixes included.

| Moment | In guided mode |
|---|---|
| <span class="you">approve</span> before any code | What's wrong or wanted, what will change, and how you'll be able to check it, in your words. Everything on the checklist is something you can check yourself, such as "On the orders page, the newest order is first". For larger work, also the steps in order, one plain sentence each, and the risks. |
| At the end | A short summary like "all 3 checks passed", and a few steps to try it yourself: what to click or type, and what you should see. |

To approve, you run a command the agent gives you, in a terminal opened in the
project's folder. It shows you the work and asks you to confirm. The agent
can't run it for you, so nothing is approved without you.

## Risks the agent has to mention

In guided mode, the agent must list any of the following under **Risks**, even
if they seem small:

1. Logins, passwords, or keeping people signed in
2. Payments or financial details
3. Sensitive personal information, such as health details, ID numbers,
   children's data, phone numbers or home addresses
4. Deleting, moving or converting information the app already holds
5. A new outside service, which may cost money and means information leaves
   your app
6. Anything that wasn't in the description you approved

For the first four, it also recommends that a developer reviews the change
before it goes live.

## How the agent talks to you

It explains a technical term the first time it uses one, or uses plain words
instead. It asks one question at a time, and always suggests an answer with a
reason, so you can reply "go with your suggestion". It won't tell you something
is done without saying how it checked.

## A word of caution

You still need a developer for the risky parts. When the agent recommends a developer review,
get one before real customers use that feature.

Next: [Getting started](./getting-started).
