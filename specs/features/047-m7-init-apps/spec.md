# M7 part 5: init asks which apps a project has, and suggests a layout

_Where this stands is in `state.yaml`: run `layrgo spec status 047-m7-init-apps`._

## Problem

Layrgo can make dashboards and projects with several apps, but layrgo init offers neither. People who need them have to pick a layout and set it up on their own.

## What will change

The wizard asks which apps the project has, suggests a framework for each and a layout for all of them, and says why. --app does the same in a script. A project with several apps records the choice in specs/architecture/decisions/0002-repository-layout.md.

## How to check

- **AC-1** layrgo init shop --app web=website --app admin=dashboard --database sqlite makes a monorepo where make install and make check pass, Cypress included
- **AC-2** One --app makes the layout with frontend/, as a website or a dashboard, with the framework the kind suggests unless the flag names one
- **AC-3** The wizard makes the same projects, shows the layout and the reasons before it writes a monorepo, and lets the person go back
- **AC-4** A monorepo made with the workflow has the decision record, naming its apps and the reasons
- **AC-5** layrgo update agents keeps a dashboard or a monorepo what it is, with or without layrgo.yaml
- **AC-6** --frontend works as it does now, and the projects it makes come out the same
- **AC-7** The README, init's page, the layrgo.yaml page and the changelog describe the questions and the flag
