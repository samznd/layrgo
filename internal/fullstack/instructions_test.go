package fullstack

import (
	"io/fs"
	"regexp"
	"strings"
	"testing"

	"github.com/samznd/layrgo/v2/skills"
)

var frontendPath = regexp.MustCompile("`((?:frontend/)?src/[^`]+|@/[^`]+)`")

// Agents and people follow what a project's own instructions say, so every
// frontend path they name has to exist in the project they're in.
func TestInstructionsNameRealFrontendPaths(t *testing.T) {
	for _, fe := range []string{FrontendVite, FrontendNext} {
		for _, sdd := range []bool{true, false} {
			o := Options{Name: "shop", Framework: "stdlib", Database: "sqlite", Frontend: fe, SDD: sdd, Tracked: sdd}
			files, err := Files(o)
			if err != nil {
				t.Fatal(err)
			}
			docs := map[string]string{}
			if sdd {
				specs, err := SpecFiles(o)
				if err != nil {
					t.Fatal(err)
				}
				files = append(files, specs...)
			}
			for _, f := range files {
				if strings.HasSuffix(f.Rel, ".md") {
					docs[f.Rel] = f.Content
				}
			}
			for name, content := range docs {
				for _, m := range frontendPath.FindAllStringSubmatch(content, -1) {
					want := strings.TrimPrefix(m[1], "frontend/")
					want = "frontend/" + strings.Replace(want, "@/", "src/", 1)
					want, _, _ = strings.Cut(want, "<") // features/<name>/
					found := false
					for _, f := range files {
						found = found || strings.HasPrefix(f.Rel, want)
					}
					if !found {
						t.Errorf("%s (sdd %v): %s names %s, which the project doesn't have", fe, sdd, name, m[1])
					}
				}
			}
		}
	}

	// The skill covers both frontends, so its paths can come from either.
	b, err := fs.ReadFile(skills.FS(), "layrgo-frontend/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	if strings.Contains(string(b), "src/shared") || strings.Contains(string(b), "@/shared") {
		t.Error("the frontend skill names the old src/shared folder")
	}
}

// Next.js projects aren't described as Vite ones.
func TestNextInstructionsDontMentionVite(t *testing.T) {
	o := Options{Name: "shop", Framework: "stdlib", Database: "sqlite", Frontend: FrontendNext, SDD: true, Tracked: true}
	files, err := SpecFiles(o)
	if err != nil {
		t.Fatal(err)
	}
	agents, err := AgentFiles(o)
	if err != nil {
		t.Fatal(err)
	}
	for _, f := range append(files, agents...) {
		if strings.Contains(f.Content, "Vite ") || strings.Contains(f.Content, "5173") {
			t.Errorf("%s mentions Vite", f.Rel)
		}
	}
}
