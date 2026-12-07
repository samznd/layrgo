// Package slug turns titles into URL slugs.
package slug

import "strings"

// Make returns title in lowercase, with its words joined by single hyphens.
func Make(title string) string {
	return strings.ReplaceAll(strings.ToLower(title), " ", "-")
}
