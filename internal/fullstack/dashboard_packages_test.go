package fullstack

import (
	"encoding/json"
	"testing"
)

type frontendPackages struct {
	PackageManager  string            `json:"packageManager"`
	Engines         map[string]string `json:"engines"`
	Scripts         map[string]string `json:"scripts"`
	Dependencies    map[string]string `json:"dependencies"`
	DevDependencies map[string]string `json:"devDependencies"`
}

func packagesOf(t *testing.T, files map[string]string) frontendPackages {
	t.Helper()
	var p frontendPackages
	if err := json.Unmarshal([]byte(files["frontend/package.json"]), &p); err != nil {
		t.Fatal(err)
	}
	return p
}

// A dashboard has its website's scripts, pnpm and packages, on the same
// versions, plus the ones shadcn/ui needs.
func TestDashboardPackages(t *testing.T) {
	same := func(fe, what string, website, dashboard map[string]string, extra ...string) {
		t.Helper()
		want := map[string]bool{}
		for _, name := range extra {
			want[name] = true
			if _, ok := dashboard[name]; !ok {
				t.Errorf("%s: a dashboard has no %s in %s", fe, name, what)
			}
		}
		for name, v := range website {
			if dashboard[name] != v {
				t.Errorf("%s: %s %s is %q in a website and %q in a dashboard", fe, what, name, v, dashboard[name])
			}
		}
		for name := range dashboard {
			if _, ok := website[name]; !ok && !want[name] {
				t.Errorf("%s: a dashboard adds %s to %s", fe, name, what)
			}
		}
	}
	var extras []map[string]string
	for _, fe := range []string{FrontendVite, FrontendNext} {
		website, dashboard := packagesOf(t, renderedFiles(t, fe)), packagesOf(t, dashboardFiles(t, fe))
		if website.PackageManager != dashboard.PackageManager {
			t.Errorf("%s: packageManager is %q in a website and %q in a dashboard", fe, website.PackageManager, dashboard.PackageManager)
		}
		same(fe, "engines", website.Engines, dashboard.Engines)
		same(fe, "scripts", website.Scripts, dashboard.Scripts)
		same(fe, "dependencies", website.Dependencies, dashboard.Dependencies, "@base-ui/react", "class-variance-authority", "cn", "lucide-react")
		same(fe, "devDependencies", website.DevDependencies, dashboard.DevDependencies, "tw-animate-css")

		extra := map[string]string{"tw-animate-css": dashboard.DevDependencies["tw-animate-css"]}
		for _, name := range []string{"@base-ui/react", "class-variance-authority", "cn", "lucide-react"} {
			extra[name] = dashboard.Dependencies[name]
		}
		extras = append(extras, extra)
	}
	for name, v := range extras[0] {
		if extras[1][name] != v {
			t.Errorf("%s is %q with Vite and %q with Next.js", name, v, extras[1][name])
		}
	}
}
