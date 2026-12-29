# Plan: the notes example as a dashboard

## Design

Built by hand with Vite first: lint, types, the same unit tests as the website,
the production build and Cypress pass. It was checked in a browser at desktop
and phone widths. The Next.js version hasn't been tried yet.

- **What it looks like.** A header with the project's name, and the notes page
  in two cards: the notes in a table, and the form beside it. No sidebar,
  charts or dark-mode switch: the example doesn't need them.
- **Components**, in `src/components/ui/`: button, card, field, input, label,
  separator, table and textarea (field uses label and separator). They're
  shadcn/ui's files, unchanged, and belong to the project. Prettier leaves that
  folder alone, because shadcn's tool compares the files with its own to tell
  which ones were changed.
- **Base UI underneath.** shadcn/ui now builds on Base UI unless asked for
  Radix. We take the default. Both add the same number of direct packages.
- **Five new direct packages:** `@base-ui/react`, `class-variance-authority`,
  `cn` (by shadcn's author, in place of clsx and tailwind-merge),
  `lucide-react` (icons, which most components added later import) and
  `tw-animate-css`. With what they need, that's 12 more packages than the
  website's 561.
- **Not the `shadcn` package.** Its setup adds it as a dependency, which brings
  130 more packages, for one CSS file and its command. The CSS file is copied
  into the project, and `pnpm dlx shadcn@latest add dialog` runs the command
  when it's needed. The web font its setup adds is left out too.
- **Where the templates go.** `Options` gets the kind of app: website, as
  today, or dashboard. Three new folders hold only what differs from the
  website: `dashboard-shared/`, `dashboard-vite/` and `dashboard-next/`. Their
  files take the place of the website's; everything else is shared. A test
  lists the files each one replaces, so nothing is replaced by accident.
- **The Cypress test** finds a note by its link, not by `li`, so the same test
  works for a list and a table.

`layrgo init` doesn't offer the dashboard yet: the questions and flags are
part 5, and the monorepo's `packages/ui` is part 4.

## Units

### U1: The dashboard on Vite

- Criteria: AC-1, AC-2, AC-3, AC-4

The kind of app in `Options`, `dashboard-shared/` and `dashboard-vite/`, and the
Cypress selector. Tests: which files a dashboard replaces, a website has no
shadcn/ui code, and existing output is unchanged. The integration test makes a
Vite dashboard and runs `make check`. A component is added by hand with shadcn's
tool, then lint, types and tests run again.

### U2: The dashboard on Next.js

- Criteria: AC-1, AC-3
- Depends on: U1

`dashboard-next/`, with Server Components loading the data as they do today. The
integration test covers it, production build included.

### U3: Weekly updates

- Criteria: AC-5
- Depends on: U2

`scripts/update-frontend.sh` updates the two dashboards too, and a test checks
that packages a dashboard shares with its website are on the same version.

## Risks

- **dependency:** five new direct packages, in dashboards only. Each is pinned,
  and the lockfiles are checked for what else they bring.
- **shadcn/ui changes often.** Its files are copied, so a project doesn't change
  until someone runs its tool. Layrgo's copies can fall behind; the weekly job
  updates packages, not these files.
- **Next.js might need something different**, since the components run on the
  server there too. If the design has to change, the work stops for a new
  approval.
