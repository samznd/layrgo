# M7 part 4: a monorepo for projects with several apps

_Where this stands is in `state.yaml`: run `layrgo spec status 046-m7-monorepo`._

## Problem

A project with a website and an admin panel needs both to look like one product and call the API the same way. Layrgo makes one frontend at most, so separate copies of the theme and the API client drift apart.

## What will change

For two or more apps, make a pnpm workspace: apps/<name> for each, packages/ui for the theme and shadcn/ui components, packages/api-client for the generated client, one ESLint config and one version of each package. layrgo init doesn't offer it until part 5.

## How to check

- **AC-1** A project with a website and a dashboard installs and passes make check, Cypress included in both apps, and so does one with the other two combinations of kind and framework
- **AC-2** The website's production build has no shadcn/ui code, and a colour changed in packages/ui changes in both apps
- **AC-3** ESLint fails when an app imports another app, or a package imports an app
- **AC-4** A contract change that an app's code doesn't match fails its type check
- **AC-5** The lockfile a project gets is the one pnpm would write for its apps
- **AC-6** layrgo.yaml lists the apps, and projects with one frontend or none come out as they do now
- **AC-7** The weekly update job covers the monorepo's packages
