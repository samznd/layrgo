# The wizard speaks plainly to people who don't write code

_Where this stands is in `state.yaml`: run `layrgo spec status 050-guided-wizard`._

## Problem

layrgo init asks everyone to choose frameworks, a database and a repository layout, and only then asks whether they're a software developer. Someone who isn't has no way to judge the first three.

## What will change

The wizard asks first. Someone who isn't a developer says which apps they want, in plain words, and gets the suggested framework, database and layout, guided mode included.

## How to check

- **AC-1** The wizard asks whether the person is a software developer right after the project's name
- **AC-2** Someone who answers No is asked only for the project's name, its apps and their coding agents, and sees what they will get in plain words before it's made
- **AC-3** Their project has the suggested framework for each app, SQLite, the workflow and guided mode, and make check passes in it
- **AC-4** Someone who answers Yes gets the same questions and choices as now, apart from the order
- **AC-5** Flags work as they do now
- **AC-6** The guided mode page, Getting started, init's page and the changelog describe it
