package fullstack

import (
	"io/fs"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/samznd/layrgo/v2/internal/project"
	"github.com/samznd/layrgo/v2/skills"
)

var frontendPath = regexp.MustCompile("`((?:frontend/|apps/|packages/)[^`]*|src/[^`]+|@/[^`]+)`")

var instructionProjects = map[string]Options{
	"vite":           {Frontend: FrontendVite},
	"next":           {Frontend: FrontendNext},
	"vite dashboard": {Frontend: FrontendVite, Dashboard: true},
	"next dashboard": {Frontend: FrontendNext, Dashboard: true},
	"website and dashboard": {Apps: []project.App{
		{Name: "web", Kind: project.KindWebsite, Framework: FrontendNext},
		{Name: "admin", Kind: project.KindDashboard, Framework: FrontendVite},
	}},
	"vite websites": {Apps: []project.App{
		{Name: "shop", Kind: project.KindWebsite, Framework: FrontendVite},
		{Name: "blog", Kind: project.KindWebsite, Framework: FrontendVite},
	}},
	"next dashboards": {Apps: []project.App{
		{Name: "admin", Kind: project.KindDashboard, Framework: FrontendNext},
		{Name: "back-office", Kind: project.KindDashboard, Framework: FrontendNext},
	}},
}

// instructions returns a project's Markdown files, and the paths of all its
// files.
func instructions(t *testing.T, o Options) (docs map[string]string, paths []string) {
	t.Helper()
	files, err := Files(o)
	if err != nil {
		t.Fatal(err)
	}
	if o.SDD {
		specs, err := SpecFiles(o)
		if err != nil {
			t.Fatal(err)
		}
		files = append(files, specs...)
	}
	docs = map[string]string{}
	for _, f := range files {
		paths = append(paths, f.Rel)
		if strings.HasSuffix(f.Rel, ".md") {
			docs[f.Rel] = f.Content
		}
	}
	return docs, paths
}

// Agents and people follow what a project's own instructions say, so every
// frontend path they name has to exist in the project they're in.
func TestInstructionsNameRealFrontendPaths(t *testing.T) {
	for name, o := range instructionProjects {
		for _, sdd := range []bool{true, false} {
			o.Name, o.Framework, o.Database, o.SDD, o.Tracked = "shop", "stdlib", "sqlite", sdd, sdd
			docs, paths := instructions(t, o)
			apps := []string{"frontend/"}
			if len(o.Apps) > 0 {
				apps = nil
				for _, a := range o.Apps {
					apps = append(apps, "apps/"+a.Name+"/")
				}
			}
			for doc, content := range docs {
				for _, m := range frontendPath.FindAllStringSubmatch(content, -1) {
					if strings.Contains(m[1], "node_modules/") {
						continue // there once the packages are installed
					}
					for _, app := range apps {
						want := strings.Replace(m[1], "@/", "src/", 1)
						want = strings.Replace(want, "apps/<name>/", app, 1)
						if strings.HasPrefix(want, "src/") {
							// A package's row names files in the package.
							if strings.HasPrefix(want, "src/schema.gen.ts") {
								want = "packages/api-client/" + want
							} else if want == "src/theme.css" || (want == "src/components/" && len(o.Apps) > 0) {
								want = "packages/ui/" + want
							} else {
								want = app + want
							}
						}
						want, _, _ = strings.Cut(want, "<") // features/<name>/
						// Only a Next.js or a Vite app has these, and the text says so.
						if len(o.Apps) > 0 && (want == app+"src/config/" || want == app+"src/app/router.tsx") {
							want = strings.TrimPrefix(want, app)
						}
						if !slices.ContainsFunc(paths, func(p string) bool {
							return strings.HasPrefix(p, want) || (strings.HasPrefix(want, "src/") && strings.Contains(p, "/"+want))
						}) {
							t.Errorf("%s (sdd %v): %s names %s, which the project doesn't have", name, sdd, doc, m[1])
						}
					}
				}
				if len(o.Apps) > 0 && strings.Contains(content, "frontend/") {
					t.Errorf("%s (sdd %v): %s mentions frontend/", name, sdd, doc)
				}
			}
		}
	}
}

// A monorepo's AGENTS.md lists its apps, and where they're served.
func TestAgentsListTheApps(t *testing.T) {
	o := instructionProjects["website and dashboard"]
	o.Name, o.Framework, o.Database, o.SDD, o.Tracked = "shop", "stdlib", "sqlite", true, true
	docs, _ := instructions(t, o)
	for _, want := range []string{
		"| `apps/web` | website | Next.js, Tailwind CSS | http://localhost:3001 |",
		"| `apps/admin` | dashboard | React + Vite, shadcn/ui | http://localhost:5173 |",
		"Websites use Tailwind CSS alone",
	} {
		if !strings.Contains(docs["AGENTS.md"], want) {
			t.Errorf("AGENTS.md doesn't have %q", want)
		}
	}
	for _, want := range []string{"apps/web (Next.js server, :3001)", "apps/admin (Vite dev server :5173"} {
		if !strings.Contains(docs["specs/architecture/overview.md"], want) {
			t.Errorf("the overview doesn't have %q", want)
		}
	}

	o.Apps = instructionProjects["vite websites"].Apps
	docs, _ = instructions(t, o)
	for doc, content := range docs {
		if strings.Contains(content, "shadcn") || strings.Contains(content, "Next.js") {
			t.Errorf("%s, in a project with Vite websites, mentions shadcn/ui or Next.js", doc)
		}
	}
}

// The skill the project has says how to find its layout.
func TestFrontendSkillPaths(t *testing.T) {
	b, err := fs.ReadFile(skills.FS(), "layrgo-frontend/SKILL.md")
	if err != nil {
		t.Fatal(err)
	}
	skill := string(b)
	if strings.Contains(skill, "src/shared") || strings.Contains(skill, "@/shared") {
		t.Error("the frontend skill names the old src/shared folder")
	}

	// Every path is in a project with one app or in one with several.
	var all []string
	for _, name := range []string{"vite dashboard", "next dashboard", "website and dashboard"} {
		o := instructionProjects[name]
		o.Name, o.Framework, o.Database = "shop", "stdlib", "sqlite"
		_, paths := instructions(t, o)
		all = append(all, paths...)
	}
	for _, m := range frontendPath.FindAllStringSubmatch(skill, -1) {
		want := strings.Replace(m[1], "@/", "src/", 1)
		want = strings.Replace(want, "apps/<name>/", "", 1)
		want, _, _ = strings.Cut(want, "<")
		if !slices.ContainsFunc(all, func(p string) bool {
			return strings.HasPrefix(p, want) || strings.Contains(p, "/"+want)
		}) {
			t.Errorf("the frontend skill names %s, which no project has", m[1])
		}
	}
	for _, want := range []string{"`frontend:`", "`apps:`", "@repo/ui/components/", "Tailwind CSS\n  alone"} {
		if !strings.Contains(skill, want) {
			t.Errorf("the frontend skill doesn't mention %q", want)
		}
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
