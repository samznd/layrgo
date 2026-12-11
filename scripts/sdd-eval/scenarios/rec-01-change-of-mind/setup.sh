# A small change in progress: recorded, started, half done. Sourced by
# prepare.sh in the run's folder, with $layrgo set; prepare.sh commits it.
"$layrgo" spec new trim-hyphens --title "Trim hyphens from the ends of slugs" \
  --problem "A title that starts or ends with a space gives a slug starting or ending with a hyphen." \
  --fix "Trim hyphens from both ends in Make." \
  --ac "Make(\" Hello \") returns \"hello\"" >/dev/null
"$layrgo" spec start 1 >/dev/null
cat >slug.go <<'GO'
// Package slug turns titles into URL slugs.
package slug

import "strings"

// Make returns title in lowercase, with its words joined by single hyphens.
func Make(title string) string {
	s := strings.ReplaceAll(strings.ToLower(title), " ", "-")
	return strings.TrimLeft(s, "-") // TODO: the right end
}
GO
