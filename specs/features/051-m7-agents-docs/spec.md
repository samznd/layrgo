# M7 part 6: agents and docs know about several apps

_Where this stands is in `state.yaml`: run `layrgo spec status 051-m7-agents-docs`._

## Problem

In a new monorepo, AGENTS.md, the constitution, the architecture overview and the frontend skill send people and agents to frontend/, which doesn't exist there, and nothing says which app or package a change belongs in or that a dashboard uses shadcn/ui.

## What will change

They describe the project they're in: its apps, their kinds and ports, what packages/ui and packages/api-client are for, and which kind of app uses shadcn/ui. The docs show both layouts.

## How to check

- **AC-1** In a monorepo, every path that AGENTS.md, the constitution, the overview, the first decision record and Copilot's file name exists in the project, for each combination of frameworks
- **AC-2** AGENTS.md lists each app with its kind, framework and address, and says where a change belongs
- **AC-3** The layrgo-frontend skill covers one app and several, says how to find out which it is, and which kind of app uses shadcn/ui components
- **AC-4** A project with no frontend, or with one website, gets the same project files as now
- **AC-5** layrgo update agents gives an existing monorepo or dashboard the corrected instructions
- **AC-6** The project layout page, Build a feature by hand, the README and the changelog describe projects with several apps
