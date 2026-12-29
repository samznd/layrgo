package fullstack

import (
	"path"
	"slices"
	"strconv"
	"strings"

	"github.com/samznd/layrgo/v2/internal/project"
)

// appData is an app of a monorepo, as the root's templates see it.
type appData struct {
	Name      string
	Framework string
	Next      bool
	Dashboard bool
	Port      string
	Quoted    bool // the name needs quotes as a JavaScript key
}

// monorepoUI is where a monorepo's dashboards import shadcn/ui's components
// from. The packages' scope isn't the project's name, so that names of any
// length leave the code formatted as Prettier wants it.
const monorepoUI = "@repo/ui/components"

// renderMonorepo renders a project with several apps: the backend and the root
// as in any project, the workspace files and packages in monorepo/root, and
// each app from the same templates as a project with one frontend, with
// monorepo/app-* a layer above.
func (o Options) renderMonorepo(r *renderer, d data) error {
	apps := appsWithPorts(o.Apps)
	d.Monorepo, d.Frontend, d.UI, d.Apps = true, true, monorepoUI, apps
	var next []string
	for _, a := range o.Apps {
		if a.Framework == FrontendNext {
			next = append(next, "@repo/"+a.Name)
		}
		d.Vite = d.Vite || a.Framework == FrontendVite
		d.Next = d.Next || a.Framework == FrontendNext
		d.Dashboard = d.Dashboard || a.Kind == project.KindDashboard
	}
	d.NextProjects = strings.Join(next, ",")
	if err := r.walk(d, monorepoRoot(d.Dashboard)); err != nil {
		return err
	}
	if r.root != "files" {
		return nil
	}
	for i, a := range o.Apps {
		app := Options{Frontend: a.Framework, Dashboard: a.Kind == project.KindDashboard}
		ad := d
		ad.AppName, ad.FrontendPort = a.Name, apps[i].Port
		ad.Vite, ad.Next, ad.Dashboard = a.Framework == FrontendVite, a.Framework == FrontendNext, app.Dashboard
		if err := r.walk(ad, app.monorepoApp(a.Name)); err != nil {
			return err
		}
	}
	return nil
}

// appsWithPorts gives each app a port of its own: the ones after the
// framework's usual port, in the order the apps are listed.
func appsWithPorts(apps []project.App) []appData {
	next := map[string]int{}
	var out []appData
	for _, a := range apps {
		first, _ := strconv.Atoi(frontendPorts[a.Framework])
		out = append(out, appData{
			Name:      a.Name,
			Framework: a.Framework,
			Next:      a.Framework == FrontendNext,
			Dashboard: a.Kind == project.KindDashboard,
			Port:      strconv.Itoa(first + next[a.Framework]),
			Quoted:    strings.Contains(a.Name, "-"),
		})
		next[a.Framework]++
	}
	return out
}

// DevPorts are the ports the apps' dev servers use, in the same order.
func DevPorts(apps []project.App) []string {
	var ports []string
	for _, a := range appsWithPorts(apps) {
		ports = append(ports, a.Port)
	}
	return ports
}

// monorepoMoved are the one-frontend templates that a monorepo has once, for
// every app.
var monorepoMoved = map[string]string{
	"frontend-shared/.prettierrc.json":      ".prettierrc.json",
	"frontend-shared/src/api/schema.gen.ts": "packages/api-client/src/schema.gen.ts",
	"dashboard-shared/src/app/globals.css":  "packages/ui/src/theme.css",
}

func monorepoRoot(dashboards bool) placement {
	return func(rel string) (int, string, bool) {
		if to, ok := monorepoMoved[rel]; ok {
			return 0, to, true
		}
		if rel == "dashboard-shared/src/app/shadcn.css" {
			return 0, "packages/ui/src/shadcn.css", dashboards
		}
		if rest, ok := strings.CutPrefix(rel, "dashboard-shared/src/components/ui/"); ok {
			return 0, "packages/ui/src/components/" + rest, dashboards
		}
		if rest, ok := strings.CutPrefix(rel, "monorepo/root/"); ok {
			return 0, rest, true
		}
		folder, _, _ := strings.Cut(rel, "/")
		return 0, rel, folder != "monorepo" && !strings.HasPrefix(folder, "frontend-") && !strings.HasPrefix(folder, "dashboard-")
	}
}

// monorepoRootOnly are the files of a frontend that a monorepo has at its root
// instead of in each app.
var monorepoRootOnly = []string{
	".gitignore", ".prettierignore", ".prettierrc.json", "components.json",
	"eslint.config.js", "eslint.config.mjs", "pnpm-lock.yaml", "pnpm-workspace.yaml",
	"src/api/schema.gen.ts", "src/app/shadcn.css",
}

func (o Options) monorepoApp(name string) placement {
	folders := append(o.frontendFolders(),
		templateFolder{"monorepo/app-shared/", 2, true},
		templateFolder{"monorepo/app-vite/", 2, o.Frontend == FrontendVite},
		templateFolder{"monorepo/app-next/", 2, o.Frontend == FrontendNext},
	)
	return func(rel string) (int, string, bool) {
		for _, f := range folders {
			if rest, found := strings.CutPrefix(rel, f.folder); found {
				skip := slices.Contains(monorepoRootOnly, rest) || path.Dir(rest) == "src/components/ui"
				return f.layer, "apps/" + name + "/" + rest, f.has && !skip
			}
		}
		return 0, "", false
	}
}

// LockfileApps are the apps monorepo/root/pnpm-lock.yaml is made for: one for
// each framework, as dashboards, which between them use every package.
var LockfileApps = []project.App{
	{Name: "next", Kind: project.KindDashboard, Framework: FrontendNext},
	{Name: "vite", Kind: project.KindDashboard, Framework: FrontendVite},
}

// LockfileWorkspace returns the files pnpm makes the monorepo's lockfile from:
// each package.json, and the workspace with its catalog.
func LockfileWorkspace() ([]File, error) {
	o := Options{Name: "layrgo", Framework: "stdlib", Database: "sqlite", Apps: LockfileApps}
	all, err := o.renderTemplates("files")
	if err != nil {
		return nil, err
	}
	var out []File
	for rel, f := range all {
		if path.Base(rel) == "package.json" || rel == "pnpm-workspace.yaml" {
			out = append(out, f)
		}
	}
	return out, nil
}
