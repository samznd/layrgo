# Nx runs a monorepo's tasks

_Where this stands is in `state.yaml`: run `layrgo spec status 048-m7-nx`._

## Problem

A project with several apps runs its tasks with pnpm -r, so every check runs for every app each time, whatever changed. The maintainer wants the monorepo on Nx.

## What will change

Projects with several apps get Nx: it runs type checks, tests and builds, skips what hasn't changed, and can run only what a change affects. pnpm stays underneath, because Nx doesn't install or link packages. This replaces decision 1 of docs/specs/ai-dlc-m7.md.

## How to check

- **AC-1** A monorepo passes make check with type checks, tests and builds run by Nx, Cypress included, for both kinds of app with both frameworks
- **AC-2** Running them again with nothing changed takes every result from the cache; a change in one app reruns only that app
- **AC-3** A change to the contract, the theme, a package version, the lockfile, a shared tsconfig or BACKEND_URL reruns what depends on it
- **AC-4** ESLint still fails on an import from one app to another, from a package to an app, and between features
- **AC-5** Nx sends no usage data, doesn't connect to Nx Cloud, asks no questions, and installs without running its install script
- **AC-6** The lockfile is the one pnpm would write, and the weekly update job updates Nx
- **AC-7** Projects with one frontend or none come out the same as before
