# M7 plan: styling by kind of app

_Where this stands is in `state.yaml`: run `layrgo spec status 041-plan-m7-app-kinds`._

## Problem

The M7 plan gave every app the same shadcn/ui components, but the maintainer wants them for dashboards and admin panels only.

## Fix

Apps are websites, on Tailwind CSS alone, or dashboards, on shadcn/ui; both share the theme and the API client.

## How to check

- **AC-1** The plan uses shadcn/ui for dashboards and admin panels, and Tailwind CSS alone for landing pages and website apps
- **AC-2** The plan says what this means for packages/ui and for a project with one app
- **AC-3** The plan is still a draft waiting for approval
