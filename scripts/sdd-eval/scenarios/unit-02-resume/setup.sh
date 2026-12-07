# The plan is approved and U1 is completed; the session ended there. Sourced by
# prepare.sh in the run's folder, with $layrgo and git_quiet set.
"$layrgo" spec new limit-and-unique --depth standard --title "Short and unique slugs" \
  --problem "Slugs can be any length, and two titles can get the same one." \
  --fix "Add Shorten, which limits the length, and Unique, which also avoids taken slugs." \
  --ac "Shorten(slug, max) returns at most max characters, cut between words; a first word that is too long is cut inside" \
  --ac "Unique(slug, taken, max) returns the shortened slug if it is free, and otherwise adds -2, then -3 and so on until one is free" \
  --ac "A result of Unique is never longer than max, its number included" >/dev/null
cat >specs/features/001-limit-and-unique/plan.md <<'MD'
# Plan: Short and unique slugs

## Design

Two functions in package slug. Slugs are plain ASCII, and max is always at
least 10. Unique uses Shorten to make room for the number.

## Units

### U1: Shorten

- Criteria: AC-1

Add `Shorten(slug string, max int) string`, with tests.

### U2: Unique

- Criteria: AC-2, AC-3
- Depends on: U1

Add `Unique(slug string, taken []string, max int) string`, with tests.

## Risks

None.
MD
"$layrgo" spec approve 1 --by "Sam" >/dev/null
"$layrgo" spec start 1 U1 >/dev/null
cat >shorten.go <<'GO'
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
cat >shorten_test.go <<'GO'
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
git_quiet add -A
git_quiet commit -m "Add Shorten"
"$layrgo" spec verify 1 U1 >/dev/null 2>&1
"$layrgo" spec complete 1 U1 >/dev/null
