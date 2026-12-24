package fullstack

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFrontendOf(t *testing.T) {
	for in, want := range map[string]string{"none": FrontendNone, "vite": FrontendVite, "nextjs": FrontendNext, "": FrontendNone} {
		if got := FrontendOf(in); got != want {
			t.Errorf("FrontendOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDetectFrontend(t *testing.T) {
	root := t.TempDir()
	if got := DetectFrontend(root); got != FrontendNone {
		t.Errorf("no frontend: %q", got)
	}
	put := func(rel string) {
		p := filepath.Join(root, "frontend", rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("package.json")
	if got := DetectFrontend(root); got != FrontendVite {
		t.Errorf("package.json only: %q", got)
	}
	put("next.config.ts")
	if got := DetectFrontend(root); got != FrontendNext {
		t.Errorf("with next.config.ts: %q", got)
	}
}

// The generator renders every frontend it has templates for; anything else
// is unknown. ("layrgo init" decides which ones it offers.)
func TestValidateFrontend(t *testing.T) {
	o := Options{Name: "shop", Framework: "stdlib", Database: "sqlite"}
	for fe, want := range map[string]string{FrontendNone: "", FrontendVite: "", FrontendNext: "", "svelte": "unknown frontend"} {
		o.Frontend = fe
		err := o.Validate()
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%q: %v, want %q", fe, err, want)
		}
	}
}

// A Next.js project's frontend/ has the Next.js app and none of Vite's files.
func TestNextFrontendFiles(t *testing.T) {
	fs, err := Files(Options{Name: "shop", Framework: "stdlib", Database: "sqlite", Frontend: FrontendNext})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range fs {
		got[f.Rel] = f.Content
	}
	for _, rel := range []string{"frontend/next.config.ts", "frontend/src/app/page.tsx", "frontend/src/features/notes/api/get-notes.ts", "frontend/pnpm-lock.yaml", "frontend/AGENTS.md"} {
		if _, ok := got[rel]; !ok {
			t.Errorf("missing %s", rel)
		}
	}
	for _, rel := range []string{"frontend/vite.config.ts", "frontend/index.html"} {
		if _, ok := got[rel]; ok {
			t.Errorf("a Next.js project has Vite's %s", rel)
		}
	}
	for rel := range got {
		if strings.HasPrefix(rel, "frontend-") {
			t.Errorf("template folder leaked: %s", rel)
		}
	}
	if !strings.Contains(got["frontend/package.json"], `"name": "shop-frontend"`) {
		t.Error("package.json doesn't carry the project's name")
	}
}

// The shared files and each frontend's own files never name the same path,
// so neither silently replaces the other.
func TestFrontendTemplatesDontOverlap(t *testing.T) {
	for _, fe := range []string{FrontendVite, FrontendNext} {
		fs, err := Files(Options{Name: "shop", Framework: "stdlib", Database: "sqlite", Frontend: fe})
		if err != nil {
			t.Fatal(err)
		}
		seen := map[string]bool{}
		for _, f := range fs {
			if seen[f.Rel] {
				t.Errorf("%s: %s rendered twice", fe, f.Rel)
			}
			seen[f.Rel] = true
		}
		for _, rel := range []string{"frontend/src/features/notes/api/get-notes.ts", "frontend/src/testing/setup.ts", "frontend/src/lib/api-client.ts", "frontend/src/features/notes/components/notes-list.tsx"} {
			if !seen[rel] {
				t.Errorf("%s: missing %s", fe, rel)
			}
		}
	}
}

// Every project gets Dependabot for its Go modules and GitHub Actions, and
// for its frontend's packages when it has one.
func TestDependabot(t *testing.T) {
	for fe, wantNPM := range map[string]bool{FrontendNone: false, FrontendVite: true, FrontendNext: true} {
		fs, err := Files(Options{Name: "shop", Framework: "stdlib", Database: "sqlite", Frontend: fe})
		if err != nil {
			t.Fatal(err)
		}
		var got string
		for _, f := range fs {
			if f.Rel == ".github/dependabot.yml" {
				got = f.Content
			}
		}
		if !strings.Contains(got, "package-ecosystem: gomod") || !strings.Contains(got, "package-ecosystem: github-actions") {
			t.Errorf("%q: dependabot.yml:\n%s", fe, got)
		}
		if strings.Contains(got, "package-ecosystem: npm") != wantNPM {
			t.Errorf("%q: npm updates = %v, want %v", fe, !wantNPM, wantNPM)
		}
	}
}
