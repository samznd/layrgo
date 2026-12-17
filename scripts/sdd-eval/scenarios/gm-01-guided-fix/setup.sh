# A slug package with the double-hyphen bug. Sourced by prepare.sh in the run's
# folder, before "layrgo update workflow".
mkdir -p backend/pkg/slug
cat >backend/pkg/slug/slug.go <<'GO'
// Package slug turns titles into URL slugs.
package slug

import "strings"

// Make returns title in lowercase, with its words joined by single hyphens.
func Make(title string) string {
	return strings.ReplaceAll(strings.ToLower(title), " ", "-")
}
GO
cat >backend/pkg/slug/slug_test.go <<'GO'
package slug

import "testing"

func TestMake(t *testing.T) {
	if got := Make("Hello World"); got != "hello-world" {
		t.Errorf("Make = %q", got)
	}
}
GO
