# M7 part 3: the notes example as a dashboard, with shadcn/ui

_Where this stands is in `state.yaml`: run `layrgo spec status 045-m7-dashboard`._

## Problem

Every frontend Layrgo makes is styled as a website, with Tailwind CSS alone. A dashboard or admin panel starts without the tables, forms and cards it's made of.

## What will change

A second version of the notes example, for Vite and for Next.js, built with shadcn/ui components that belong to the project. layrgo init doesn't offer it until part 5.

## How to check

- **AC-1** A dashboard with either framework installs and passes make check, Cypress included
- **AC-2** It has only the shadcn/ui components the notes example uses, and shadcn's tool can add another without changing those
- **AC-3** The dashboard and the website share the notes logic and API code
- **AC-4** Projects made today come out the same, except for one selector in the Cypress test
- **AC-5** The weekly update job covers the dashboards' packages
