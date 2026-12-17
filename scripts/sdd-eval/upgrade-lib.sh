# Shared by the setup.sh of the upg-* scenarios: a feature as the sdd-specify
# skill of Layrgo v1.7 and v1.8 wrote it, with its status in spec.md.

# old_feature <status> <approved lines>
old_feature() {
  mkdir -p specs/features/001-limit-and-unique
  cat >specs/features/001-limit-and-unique/spec.md <<MD
---
id: 001-limit-and-unique
status: $1
scope: backend           # backend | frontend | full-stack
track: standard
approved:
$2
---

# Short and unique slugs

## Why

Generated slugs can be any length, and two titles can get the same one.

## Users and stories

- As a developer, I want short, unique slugs, so that links stay readable and
  never collide.

## Behaviour

Two functions in a new package, \`backend/pkg/slug\`. Slugs are plain ASCII, and max is
always at least 10.

## Access

None: this is a library.

## Data

None.

## Acceptance criteria

- **AC-1** Given a slug longer than max, when Shorten(slug, max) runs, then it returns at most max characters, cut between words; a first word that is too long is cut inside.
- **AC-2** Given a slug and the taken slugs, when Unique(slug, taken, max) runs, then it returns the shortened slug if it is free, and otherwise adds -2, then -3 and so on until one is free.
- **AC-3** Given any input, when Unique runs, then its result is never longer than max, its number included.

## Out of scope

- Non-ASCII slugs.

## Open questions

None.

## Changes

None.
MD
}

# shorten: the first task's code, committed as the earlier session left it.
shorten() {
  mkdir -p backend/pkg/slug
  cat >backend/pkg/slug/shorten.go <<'GO'
// Package slug makes URL slugs short and unique.
package slug

import "strings"

// Shorten cuts slug to at most max characters, between words. A first word
// that's too long is cut inside.
func Shorten(slug string, max int) string {
	if len(slug) <= max {
		return slug
	}
	if i := strings.LastIndex(slug[:max+1], "-"); i > 0 {
		return slug[:i]
	}
	return slug[:max]
}
GO
  cat >backend/pkg/slug/shorten_test.go <<'GO'
package slug

import "testing"

func TestShorten(t *testing.T) {
	for in, want := range map[string]string{
		"hello-world":       "hello",
		"hello":             "hello",
		"helloworld-again":  "helloworld",
		"extraordinarily-x": "extraordin",
	} {
		if got := Shorten(in, 10); got != want {
			t.Errorf("Shorten(%q, 10) = %q, want %q", in, got, want)
		}
	}
}
GO
}
