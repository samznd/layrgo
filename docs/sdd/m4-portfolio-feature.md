# M4: a real feature in a repository that isn't Go

Part 4 of the [M4 plan](../specs/ai-dlc-m4.md), second half: one real feature,
built with `layrgo adopt` and `layrgo done` in the maintainer's portfolio site,
a Next.js 16 app in TypeScript. The agent was Claude Code, using Layrgo
v2.0.0 from the release. Written 2026-12-20.

## The setup

- `layrgo adopt` with two checks, typecheck (`npx tsc --noEmit`) and build
  (`npm run build`). Lint was left out: on `master`, `npm run lint` fails
  because Next 16 dropped `next lint`, and running ESLint directly fails on a
  dependency clash. Fixing that changes dependencies, which is work of its own
  with an approval, so it wasn't done here.
- The site had no test runner. The feature added one without a new
  dependency: Node's own (`node --experimental-strip-types --test`), as
  `npm test`, and a third check in `layrgo.yaml`.

## The feature

[`001-rss-feed`](https://github.com/samznd/samzandian.com/tree/master/specs/features/001-rss-feed):
`/feed.xml`, an RSS 2.0 feed of the blog's posts built at build time, linked
from every page's head. Minimal depth, no risk, recorded at `layrgo done`.
About 160 lines of code and tests in one commit.

## What the workflow caught

- **A tracked file the build rewrites.** `next build` rewrites
  `next-env.d.ts`, which the site had committed. `layrgo done` ran the build
  as a check, found the working tree changed afterwards, marked the results
  provisional and refused to complete. Next's own docs say the file should be
  in `.gitignore`. It was fixed as separate work,
  [`002-untrack-next-env`](https://github.com/samznd/samzandian.com/tree/master/specs/features/002-untrack-next-env),
  in a commit of its own, and the feed then completed.
- **The two pieces of work stayed apart.** The pull-request check passed, with
  each of the branch's 18 changed files counted to the feed or to the fix.

## What got in the way

- **The hook trusted whatever `layrgo spec current` printed.** The `layrgo` on
  the maintainer's PATH was an older build without that command. It printed
  its help text and exited 0, and the hook wrote about 40 lines of it into the
  commit message as the work id. The commit was fixed by hand. The hook should
  accept only a line that looks like a work id.
- **`adopt` doesn't try the checks.** It accepted `npm run lint` as readily as
  a check that works; finding that lint was broken took running each one by
  hand first. Running each check once at adoption, and saying which fail,
  would catch it.
- **A stopped `done` commits under the same message.** When `layrgo done` stops
  on provisional results, it still commits its record, as a second
  "layrgo: 001-rss-feed recorded". It holds the provisional results, not the
  record.
- **Smaller things.** `layrgo adopt --help` still describes the workflow as
  `layrgo spec` commands, from before `layrgo done`. A build from source
  writes `@master` into the CI workflow; it should name the released
  version. The adoption commit, which isn't part of any work, was counted to
  the feed by the pull-request check, since it's the next commit with a link.

## What it missed

- **The feed link would have disappeared from most pages.** Next replaces a
  layout's `alternates` with a page's instead of merging them, and the site's
  pages set their own for the canonical URL. A link only in the layout would
  have shown on no page that sets `alternates`. This was caught by reading the
  code and Next's docs, as the repository's `AGENTS.md` asks, not by a check:
  the tests cover the feed's XML, and the build passes either way.
- **Whether the feed works for a reader.** The XML being well-formed, and each
  page's head linking to it, were checked by hand in the build output.

## Steps

| | Feed | Fix |
|---|---|---|
| Commits by hand | 1 | 1 |
| `layrgo` commands | 2: `done --new`, refused on provisional results, then `done` | 1: `done --new` |
| Commits by Layrgo | 3, one of them the extra "recorded" | 2 |

Plus `layrgo adopt` and one commit for the setup. Each `done` took about 10
seconds, mostly the build.
