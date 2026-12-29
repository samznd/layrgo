package cli

import (
	"fmt"
	"strings"

	"github.com/samznd/layrgo/v2/internal/fullstack"
	"github.com/samznd/layrgo/v2/internal/project"
	"github.com/samznd/layrgo/v2/internal/scaffold"
)

// parseApp reads one --app value: name=kind, or name=kind:framework. Without a
// framework the app gets the one suggested for its kind.
func parseApp(value string) (project.App, error) {
	name, rest, ok := strings.Cut(value, "=")
	if !ok {
		return project.App{}, fmt.Errorf("invalid --app %q: write name=kind or name=kind:framework, such as web=website or admin=dashboard:nextjs", value)
	}
	kind, framework, picked := strings.Cut(rest, ":")
	app := project.App{Name: strings.TrimSpace(name)}
	if err := project.ValidateAppName(app.Name); err != nil {
		return app, err
	}
	var err error
	if app.Kind, err = canonicalChoice("kind of app", strings.TrimSpace(kind), project.Kinds); err != nil {
		return app, fmt.Errorf("--app %s: %w", value, err)
	}
	if !picked {
		app.Framework = project.SuggestedFramework[app.Kind]
		return app, nil
	}
	if app.Framework, err = canonicalChoice("framework", strings.TrimSpace(framework), project.AppFrameworks); err != nil {
		return app, fmt.Errorf("--app %s: %w", value, err)
	}
	return app, nil
}

// parseApps reads every --app value.
func parseApps(values []string) ([]project.App, error) {
	var apps []project.App
	for _, v := range values {
		app, err := parseApp(v)
		if err != nil {
			return nil, err
		}
		apps = append(apps, app)
	}
	if len(apps) > 1 {
		if err := project.ValidateApps(apps); err != nil {
			return nil, err
		}
	}
	return apps, nil
}

// setApps gives cfg its layout: no frontend, one in frontend/, or a monorepo
// for two or more.
func setApps(cfg *scaffold.Config, apps []project.App) {
	cfg.Frontend, cfg.Dashboard, cfg.Apps = "none", false, nil
	switch len(apps) {
	case 0:
	case 1:
		cfg.Frontend, cfg.Dashboard = apps[0].Framework, apps[0].Kind == project.KindDashboard
	default:
		cfg.Frontend, cfg.Apps = "", apps
	}
}

var frameworkLabels = map[string]string{"vite": "React + Vite", "nextjs": "Next.js"}

// describeApp says what an app is made with: "a website: Next.js, Tailwind CSS".
func describeApp(a project.App) string {
	styling := "Tailwind CSS"
	if a.Kind == project.KindDashboard {
		styling = "shadcn/ui"
	}
	return fmt.Sprintf("a %s: %s, %s", a.Kind, frameworkLabels[a.Framework], styling)
}

// layoutSummary shows the monorepo suggested for apps, and why.
func layoutSummary(apps []project.App) string {
	theme := "the theme"
	for _, a := range apps {
		if a.Kind == project.KindDashboard {
			theme = "the theme, and the dashboards' components"
		}
	}
	rows := [][2]string{}
	for _, a := range apps {
		rows = append(rows, [2]string{"apps/" + a.Name, describeApp(a)})
	}
	rows = append(rows,
		[2]string{"packages/ui", theme},
		[2]string{"packages/api-client", "the API client, generated from api/openapi.yaml"},
		[2]string{"backend", "the API"},
	)
	width := 0
	for _, r := range rows {
		width = max(width, len(r[0]))
	}
	var b strings.Builder
	for _, r := range rows {
		fmt.Fprintf(&b, "  %-*s   %s\n", width, r[0], r[1])
	}
	b.WriteString("\nThe apps share one theme, one API client and one version of each package, so\nthey can't drift apart. One command checks them all, and Nx skips the apps a\nchange doesn't touch.\n")
	return b.String()
}

// devAddresses lists where `make dev` serves each app.
func devAddresses(apps []project.App) []string {
	var out []string
	for i, port := range fullstack.DevPorts(apps) {
		out = append(out, fmt.Sprintf("%s on http://localhost:%s", apps[i].Name, port))
	}
	return out
}
