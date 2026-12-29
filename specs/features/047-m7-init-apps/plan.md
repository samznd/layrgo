# Plan: init asks which apps a project has

## Design

### The wizard

The frontend question becomes a question about apps. The common answers take one
choice:

```text
? Which apps will this project have, besides the API?
> A website: landing pages, or an app the public uses
  A dashboard: an admin panel or an internal tool
  A website and a dashboard
  Other: I'll list them
  None, only the API

? Framework for the website:
> Next.js (suggested: pages arrive with their content, so search finds them)
  React + Vite

? Framework for the dashboard:
> React + Vite (suggested: a dashboard is behind a login, so it doesn't need a server for its pages)
  Next.js
```

- *A website and a dashboard* makes `web` and `admin`. *Other* asks for each
  app's name, kind and framework, then whether there's another. A name that
  can't be used says why and asks again.
- **With two or more apps**, the wizard shows the layout and the reasons, then
  asks. No goes back to the apps question.

```text
Suggested layout: a monorepo, because this project has 2 apps.

  apps/web              a website: Next.js, Tailwind CSS
  apps/admin            a dashboard: React + Vite, shadcn/ui
  packages/ui           the theme, and the dashboard's components
  packages/api-client   the API client, generated from api/openapi.yaml

One theme, one API client and one version of each package, so the apps
can't drift apart, and one command checks them all.

? Use this layout? (Y/n)
```

- **With one app or none**, there's nothing to choose, so it doesn't ask. The
  app is in `frontend/`, as today.
- **The first choice changes.** Today the wizard starts on React + Vite. It now
  starts on a website, which suggests Next.js, as the milestone's plan says.

### The flag

`--app name=kind[:framework]`, once for each app:

```bash
layrgo init shop --database sqlite --app web=website --app admin=dashboard
layrgo init shop --database sqlite --app admin=dashboard:nextjs
```

- Without a framework, a website gets Next.js and a dashboard gets Vite.
- One `--app` makes the layout with `frontend/`. The name isn't used, and
  `init` says so.
- `--app` with `--frontend` is an error. `--frontend vite` and
  `--frontend nextjs` keep making a website.
- With the flag, `init` doesn't ask. It prints the layout and the reasons at the
  end, with each app's address.

### What a project records

- **The decision record** is `0002-repository-layout.md`, in a monorepo made
  with the workflow: the apps, the choice, the reasons, what was ruled out
  (separate copies, separate repositories) and when to look at it again.
- **A project whose one app is a dashboard** gets `kind: dashboard` under
  `frontend:` in `layrgo.yaml`. A website's file stays as it is.
- **`layrgo update agents`** finds the apps and their kinds from the files when
  there's no `layrgo.yaml`. Today it would rewrite a monorepo made with
  `--sdd=false` as a project with only an API.

### Left for part 6

`AGENTS.md`, the constitution and the `layrgo-frontend` skill still describe one
frontend in `frontend/`, and the docs' project layout page does too. A release
waits for that part.

## Units

### U1: The apps from flags, and what's recorded

- Criteria: AC-1, AC-2, AC-4, AC-5, AC-6

`--app`, the suggested frameworks, `kind:` in `layrgo.yaml`, the decision
record, finding apps from files, and the closing message. Tests cover each form
of the flag and each error. A real monorepo is made with the built command, and
`make check` runs in it.

### U2: The wizard

- Criteria: AC-3
- Depends on: U1

The questions and the suggested layout. Tests answer the questions in each
order, including going back and names that can't be used. It's also run in a real
terminal.

### U3: The docs

- Criteria: AC-7
- Depends on: U2

The README, `init`'s page, the `layrgo.yaml` page and the changelog.

## Risks

- **A different first choice** in the wizard means someone pressing Enter gets a
  Next.js website, where they got React + Vite. Scripts use flags and aren't
  affected. The changelog says so.
- **One answer makes two apps with fixed names.** `web` and `admin` can be
  changed later, but in several files. *Other* asks for the names first.
