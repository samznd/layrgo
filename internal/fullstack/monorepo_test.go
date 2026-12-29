package fullstack

import (
	"encoding/json"
	"path"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/samznd/layrgo/v2/internal/project"
)

func monorepoFiles(t *testing.T, apps ...project.App) map[string]string {
	t.Helper()
	fs, err := Files(Options{Name: "shop", Framework: "stdlib", Database: "sqlite", Apps: apps})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range fs {
		got[f.Rel] = f.Content
	}
	return got
}

func website(name, framework string) project.App {
	return project.App{Name: name, Kind: project.KindWebsite, Framework: framework}
}

func dashboard(name, framework string) project.App {
	return project.App{Name: name, Kind: project.KindDashboard, Framework: framework}
}

func TestMonorepoLayout(t *testing.T) {
	files := monorepoFiles(t, website("web", FrontendNext), dashboard("admin", FrontendVite))
	for _, rel := range []string{
		"backend/cmd/server/main.go", "api/openapi.yaml", "Makefile",
		"package.json", "pnpm-workspace.yaml", "pnpm-lock.yaml", "tsconfig.base.json", "eslint.config.js", ".prettierrc.json", ".prettierignore",
		"packages/api-client/src/client.ts", "packages/api-client/src/schema.gen.ts",
		"packages/ui/src/theme.css", "packages/ui/src/components.css", "packages/ui/src/components/button.tsx", "packages/ui/components.json",
		"apps/web/next.config.ts", "apps/web/src/features/notes/api/get-notes.ts",
		"apps/admin/vite.config.ts", "apps/admin/src/app/dashboard-layout.tsx",
	} {
		if _, ok := files[rel]; !ok {
			t.Errorf("missing %s", rel)
		}
	}
	for rel, content := range files {
		if strings.HasPrefix(rel, "frontend/") || strings.HasPrefix(rel, "monorepo/") {
			t.Errorf("%s is in a monorepo", rel)
		}
		if dir, base, ok := strings.Cut(strings.TrimPrefix(rel, "apps/"), "/"); ok && dir != rel {
			for _, only := range monorepoRootOnly {
				if strings.HasPrefix(rel, "apps/") && base == only {
					t.Errorf("%s belongs to the workspace, not to an app", rel)
				}
			}
		}
		if strings.HasPrefix(rel, "apps/web/") && strings.Contains(content, "@repo/ui/components") {
			t.Errorf("the website uses shadcn/ui in %s", rel)
		}
		if strings.HasPrefix(rel, "apps/") && strings.Contains(content, "@/components/ui") {
			t.Errorf("%s imports components from the app", rel)
		}
	}
	for _, rel := range []string{"Makefile", "scripts/dev.sh", "scripts/e2e.sh", ".gitignore", ".gitattributes", ".github/dependabot.yml", ".github/workflows/ci.yml"} {
		if regexp.MustCompile(`frontend/|cd frontend|/frontend`).MatchString(files[rel]) {
			t.Errorf("%s mentions the frontend folder:\n%s", rel, files[rel])
		}
	}
}

// Websites share only the theme, so a project of websites has no shadcn/ui.
func TestMonorepoWithoutDashboards(t *testing.T) {
	for rel, content := range monorepoFiles(t, website("web", FrontendNext), website("blog", FrontendNext)) {
		for _, banned := range []string{"shadcn", "@base-ui", "class-variance-authority", "components.css"} {
			if strings.HasPrefix(rel, "backend/") {
				continue
			}
			if strings.Contains(rel+content, banned) {
				t.Errorf("%s mentions %q", rel, banned)
			}
		}
		if strings.HasPrefix(rel, "packages/ui/") && rel != "packages/ui/package.json" && rel != "packages/ui/src/theme.css" {
			t.Errorf("packages/ui has %s", rel)
		}
	}
}

// Each app has a port of its own, the same one everywhere it's named.
func TestMonorepoPorts(t *testing.T) {
	files := monorepoFiles(t, website("web", FrontendNext), dashboard("admin", FrontendVite), dashboard("ops", FrontendNext), website("help-desk", FrontendVite))
	for app, port := range map[string]string{"web": "3001", "admin": "5173", "ops": "3002", "help-desk": "5174"} {
		if !strings.Contains(files["apps/"+app+"/cypress.config.ts"], "localhost:"+port) {
			t.Errorf("%s: Cypress isn't on %s", app, port)
		}
		own := files["apps/"+app+"/package.json"] + files["apps/"+app+"/vite.config.ts"]
		if !strings.Contains(own, "port "+port) && !strings.Contains(own, "port: "+port) {
			t.Errorf("%s: its dev server isn't on %s", app, port)
		}
		if !strings.Contains(files["Makefile"], app+" on :"+port) {
			t.Errorf("%s: the Makefile doesn't say %s", app, port)
		}
		if !strings.Contains(files["scripts/e2e.sh"], "http://localhost:"+port+"/") {
			t.Errorf("%s: e2e.sh doesn't wait for %s", app, port)
		}
	}
	if !strings.Contains(files["eslint.config.js"], "  \"help-desk\": \"vite\",\n") {
		t.Errorf("eslint.config.js:\n%s", files["eslint.config.js"])
	}
}

// Every version is in the catalog, once, and the catalog has nothing unused.
func TestMonorepoCatalog(t *testing.T) {
	for _, apps := range [][]project.App{
		{website("web", FrontendNext), dashboard("admin", FrontendVite)},
		{website("web", FrontendVite), website("blog", FrontendVite)},
		{dashboard("a", FrontendNext), dashboard("b", FrontendNext)},
	} {
		files := monorepoFiles(t, apps...)
		used := map[string]bool{}
		for rel, content := range files {
			if path.Base(rel) != "package.json" {
				continue
			}
			var p frontendPackages
			if err := json.Unmarshal([]byte(content), &p); err != nil {
				t.Fatalf("%s: %v", rel, err)
			}
			for _, deps := range []map[string]string{p.Dependencies, p.DevDependencies} {
				for name, version := range deps {
					if strings.HasPrefix(name, "@repo/") {
						if version != "workspace:*" {
							t.Errorf("%s: %s is %q", rel, name, version)
						}
						continue
					}
					if version != "catalog:" {
						t.Errorf("%s: %s is %q, not from the catalog", rel, name, version)
					}
					used[name] = true
				}
			}
		}
		catalog := catalogOf(t, files["pnpm-workspace.yaml"])
		for name := range used {
			if catalog[name] == "" {
				t.Errorf("%v: %s isn't in the catalog", apps, name)
			}
		}
		for name := range catalog {
			if !used[name] {
				t.Errorf("%v: nothing uses %s from the catalog", apps, name)
			}
		}
	}
}

func catalogOf(t *testing.T, workspace string) map[string]string {
	t.Helper()
	_, rest, ok := strings.Cut(workspace, "\ncatalog:\n")
	if !ok {
		t.Fatalf("no catalog:\n%s", workspace)
	}
	list, _, _ := strings.Cut(rest, "\n\n")
	got := map[string]string{}
	for _, line := range strings.Split(list, "\n") {
		name, version, ok := strings.Cut(line, ": ")
		if !ok {
			t.Fatalf("catalog line %q", line)
		}
		got[unquote(name)] = strings.TrimSpace(version)
	}
	return got
}

// An app in a monorepo has the packages, scripts and versions of the same app
// on its own, so the one-app checks speak for both.
func TestMonorepoPackagesMatchOneApp(t *testing.T) {
	for _, fe := range []string{FrontendVite, FrontendNext} {
		alone := packagesOf(t, dashboardFiles(t, fe))
		files := monorepoFiles(t, website("web", fe), dashboard("admin", fe))
		versions := catalogOf(t, files["pnpm-workspace.yaml"])
		for name, version := range alone.Dependencies {
			if versions[name] != version {
				t.Errorf("%s: %s is %q alone and %q in a monorepo", fe, name, version, versions[name])
			}
			delete(versions, name)
		}
		for name, version := range alone.DevDependencies {
			if versions[name] != version {
				t.Errorf("%s: %s is %q alone and %q in a monorepo", fe, name, version, versions[name])
			}
			delete(versions, name)
		}
		// Only a monorepo has Nx. The packages are linted as Vite apps are, so
		// a project with only Next.js apps has the others too.
		for _, name := range []string{"nx", "@eslint/js", "eslint-plugin-react-hooks", "eslint-plugin-react-refresh", "globals", "typescript-eslint"} {
			delete(versions, name)
		}
		if len(versions) > 0 {
			t.Errorf("%s: only in a monorepo: %v", fe, versions)
		}
		var root, app frontendPackages
		for rel, into := range map[string]*frontendPackages{"package.json": &root, "apps/web/package.json": &app} {
			if err := json.Unmarshal([]byte(files[rel]), into); err != nil {
				t.Fatal(err)
			}
		}
		if root.PackageManager != alone.PackageManager || root.Engines["pnpm"] != alone.Engines["pnpm"] || root.Engines["node"] != alone.Engines["node"] {
			t.Errorf("%s: %s %v alone, %s %v in a monorepo", fe, alone.PackageManager, alone.Engines, root.PackageManager, root.Engines)
		}
		for name, script := range alone.Scripts {
			if name == "generate" || name == "lint" || name == "format" {
				continue
			}
			if app.Scripts[name] != script {
				t.Errorf("%s: script %s is %q alone and %q in a monorepo", fe, name, script, app.Scripts[name])
			}
		}
	}
}

func TestTrimLockfile(t *testing.T) {
	files := monorepoFiles(t, website("web", FrontendVite), website("blog", FrontendVite))
	lock := files["pnpm-lock.yaml"]
	for _, want := range []string{"\n  apps/blog:\n", "\n  apps/web:\n", "\n  packages/ui: {}\n", "\n  .:\n"} {
		if !strings.Contains(lock, want) {
			t.Errorf("the lockfile has no %q", want)
		}
	}
	for _, banned := range []string{"apps/next", "apps/vite", "\n  next@", "@base-ui/react", "eslint-config-next"} {
		if strings.Contains(lock, banned) {
			t.Errorf("the lockfile still has %q", banned)
		}
	}

	src := files["pnpm-lock.yaml"]
	for name, imp := range map[string]importer{
		"no importer":        {from: "apps/mobile"},
		"0 of the 1":         {from: "packages/api-client", dependencies: map[string]string{"left-pad": "catalog:"}},
		"package.json has ^": {from: "packages/api-client", dependencies: map[string]string{"openapi-fetch": "^1.0.0"}},
	} {
		if _, err := trimLockfile(src, map[string]importer{"packages/api-client": imp}); err == nil || !strings.Contains(err.Error(), name) {
			t.Errorf("err = %v, want %q", err, name)
		}
	}
}

// Nx caches the output each kind of app has, asks nothing and reports nothing.
func TestMonorepoNx(t *testing.T) {
	for _, tc := range []struct {
		apps    []project.App
		outputs []string
		env     bool
		builds  string
	}{
		{[]project.App{website("web", FrontendNext), dashboard("admin", FrontendVite)}, []string{"{projectRoot}/dist", "{projectRoot}/.next", "!{projectRoot}/.next/cache"}, true, "--projects=@repo/web\n"},
		{[]project.App{website("web", FrontendNext), website("blog", FrontendNext)}, []string{"{projectRoot}/.next", "!{projectRoot}/.next/cache"}, true, "--projects=@repo/web,@repo/blog\n"},
		{[]project.App{website("web", FrontendVite), website("blog", FrontendVite)}, []string{"{projectRoot}/dist"}, false, ""},
	} {
		files := monorepoFiles(t, tc.apps...)
		var nx struct {
			Analytics           *bool
			NeverConnectToCloud bool
			TargetDefaults      map[string]struct {
				Cache   bool
				Inputs  []any
				Outputs []string
			}
		}
		if err := json.Unmarshal([]byte(files["nx.json"]), &nx); err != nil {
			t.Fatalf("%v\n%s", err, files["nx.json"])
		}
		if nx.Analytics == nil || *nx.Analytics || !nx.NeverConnectToCloud {
			t.Errorf("Nx reports usage or connects to its cloud:\n%s", files["nx.json"])
		}
		build := nx.TargetDefaults["build"]
		if !slices.Equal(build.Outputs, tc.outputs) {
			t.Errorf("%v: outputs %q, want %q", tc.apps, build.Outputs, tc.outputs)
		}
		if got := strings.Contains(files["nx.json"], "BACKEND_URL"); got != tc.env {
			t.Errorf("%v: BACKEND_URL is an input: %t, want %t", tc.apps, got, tc.env)
		}
		for _, rel := range []string{"Makefile", "scripts/e2e.sh"} {
			if tc.builds == "" && strings.Contains(files[rel], "-t build") || !strings.Contains(files[rel], tc.builds) {
				t.Errorf("%v: %s doesn't build %q:\n%s", tc.apps, rel, tc.builds, files[rel])
			}
		}
		if _, ok := nx.TargetDefaults["lint"]; ok || !strings.Contains(files["package.json"], `"lint": "eslint . `) {
			t.Error("ESLint has to run from the root: in an app's folder it misses imports from other apps")
		}
	}
}
