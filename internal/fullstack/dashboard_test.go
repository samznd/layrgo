package fullstack

import (
	"path"
	"slices"
	"sort"
	"strings"
	"testing"
)

func dashboardFiles(t *testing.T, frontend string) map[string]string {
	t.Helper()
	fs, err := Files(Options{Name: "shop", Framework: "stdlib", Database: "sqlite", Frontend: frontend, Dashboard: true})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range fs {
		got[f.Rel] = f.Content
	}
	return got
}

// A dashboard differs from the website only in the files listed here, so a
// template never takes another's place by accident, and the notes logic and the
// API code stay shared.
func TestDashboardFiles(t *testing.T) {
	changed := map[string][]string{
		FrontendVite: {
			"AGENTS.md",
			"frontend/.prettierignore",
			"frontend/eslint.config.js",
			"frontend/package.json",
			"frontend/pnpm-lock.yaml",
			"frontend/src/app/globals.css",
			"frontend/src/app/router.tsx",
			"frontend/src/app/routes/error-page.tsx",
			"frontend/src/app/routes/not-found-page.tsx",
			"frontend/src/app/routes/note.tsx",
			"frontend/src/app/routes/notes.tsx",
			"frontend/src/features/notes/components/note-detail.tsx",
			"frontend/src/features/notes/components/note-form.tsx",
			"frontend/src/features/notes/components/notes-list.tsx",
		},
		FrontendNext: {
			"AGENTS.md",
			"frontend/.prettierignore",
			"frontend/package.json",
			"frontend/pnpm-lock.yaml",
			"frontend/src/app/error.tsx",
			"frontend/src/app/globals.css",
			"frontend/src/app/layout.tsx",
			"frontend/src/app/not-found.tsx",
			"frontend/src/app/notes/[noteId]/page.tsx",
			"frontend/src/app/page.tsx",
			"frontend/src/features/notes/components/note-detail.tsx",
			"frontend/src/features/notes/components/note-form.tsx",
			"frontend/src/features/notes/components/notes-list.tsx",
		},
	}
	added := []string{
		"frontend/components.json",
		"frontend/src/app/dashboard-layout.tsx",
		"frontend/src/app/shadcn.css",
	}
	for _, c := range []string{"button", "card", "field", "input", "label", "separator", "table", "textarea"} {
		added = append(added, "frontend/src/components/ui/"+c+".tsx")
	}
	for fe, wantChanged := range changed {
		website, dashboard := renderedFiles(t, fe), dashboardFiles(t, fe)
		var gotChanged, gotAdded []string
		for rel, content := range dashboard {
			if before, ok := website[rel]; !ok {
				gotAdded = append(gotAdded, rel)
			} else if before != content {
				gotChanged = append(gotChanged, rel)
			}
		}
		for rel := range website {
			if _, ok := dashboard[rel]; !ok {
				t.Errorf("%s: a dashboard has no %s", fe, rel)
			}
		}
		sort.Strings(gotChanged)
		sort.Strings(gotAdded)
		if !slices.Equal(gotChanged, wantChanged) {
			t.Errorf("%s: a dashboard changes\n%s\nwant\n%s", fe, strings.Join(gotChanged, "\n"), strings.Join(wantChanged, "\n"))
		}
		if !slices.Equal(gotAdded, added) {
			t.Errorf("%s: a dashboard adds\n%s\nwant\n%s", fe, strings.Join(gotAdded, "\n"), strings.Join(added, "\n"))
		}
	}
}

// Every shadcn/ui component a dashboard comes with is used, by the example or
// by another component.
func TestDashboardComponentsAreUsed(t *testing.T) {
	files := dashboardFiles(t, FrontendVite)
	for rel := range files {
		if path.Dir(rel) != "frontend/src/components/ui" {
			continue
		}
		imported := `"@/components/ui/` + strings.TrimSuffix(path.Base(rel), ".tsx") + `"`
		used := false
		for other, content := range files {
			used = used || other != rel && strings.Contains(content, imported)
		}
		if !used {
			t.Errorf("nothing uses %s", rel)
		}
	}
}

// A website has no shadcn/ui code or packages.
func TestWebsiteHasNoShadcn(t *testing.T) {
	for _, fe := range []string{FrontendVite, FrontendNext} {
		for rel, content := range renderedFiles(t, fe) {
			for _, banned := range []string{"shadcn", "@base-ui", "class-variance-authority", "components/ui"} {
				if strings.HasPrefix(rel, "frontend/") && strings.Contains(rel+content, banned) {
					t.Errorf("%s: %s mentions %q", fe, rel, banned)
				}
			}
		}
	}
}

func TestDashboardNeedsAFrontend(t *testing.T) {
	o := Options{Name: "shop", Framework: "stdlib", Database: "sqlite", Dashboard: true}
	if err := o.Validate(); err == nil {
		t.Error("a dashboard without a frontend is allowed")
	}
}
