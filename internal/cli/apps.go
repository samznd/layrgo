package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/AlecAivazis/survey/v2"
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

// The answers to the wizard's question about apps, in order.
const (
	appsWebsite   = "A website: landing pages, or an app the public uses"
	appsDashboard = "A dashboard: an admin panel or an internal tool"
	appsBoth      = "A website and a dashboard"
	appsOther     = "Other: I'll list them"
	appsNone      = "None, only the API"
)

// frameworkChoices are the frameworks for each kind of app, the suggested one
// first, with the reason.
var frameworkChoices = map[string][]struct{ label, value string }{
	project.KindWebsite: {
		{"Next.js (suggested: pages arrive with their content, so search finds them)", "nextjs"},
		{"React + Vite", "vite"},
	},
	project.KindDashboard: {
		{"React + Vite (suggested: it's behind a login, so pages don't need a server)", "vite"},
		{"Next.js", "nextjs"},
	},
}

// promptApps asks which apps the project has. For two or more it shows the
// suggested layout; turning it down asks again.
func promptApps() ([]project.App, error) {
	for {
		var answer string
		if err := ask(&survey.Select{
			Message: "Which apps will this project have, besides the API?",
			Options: []string{appsWebsite, appsDashboard, appsBoth, appsOther, appsNone},
			Default: appsWebsite,
			Help:    "Every app is made against the same API contract as the backend. A website is styled with Tailwind CSS, a dashboard with shadcn/ui components.",
		}, &answer); err != nil {
			return nil, err
		}

		var apps []project.App
		switch answer {
		case appsNone:
			return nil, nil
		case appsWebsite:
			apps = []project.App{{Name: "web", Kind: project.KindWebsite}}
		case appsDashboard:
			apps = []project.App{{Name: "admin", Kind: project.KindDashboard}}
		case appsBoth:
			apps = []project.App{{Name: "web", Kind: project.KindWebsite}, {Name: "admin", Kind: project.KindDashboard}}
		case appsOther:
			var err error
			if apps, err = promptAppList(); err != nil {
				return nil, err
			}
		}
		for i := range apps {
			if apps[i].Framework != "" {
				continue
			}
			framework, err := promptFramework("the "+apps[i].Kind, apps[i].Kind)
			if err != nil {
				return nil, err
			}
			apps[i].Framework = framework
		}
		if len(apps) < 2 {
			return apps, nil
		}

		fmt.Printf("\nSuggested layout: a monorepo, because this project has %d apps.\n\n%s\n", len(apps), layoutSummary(apps))
		use := true
		if err := ask(&survey.Confirm{
			Message: "Use this layout?",
			Default: true,
			Help:    "No goes back to the question about apps. A project with one app has no apps/ folder.",
		}, &use); err != nil {
			return nil, err
		}
		if use {
			return apps, nil
		}
	}
}

// promptAppList asks for each app's name, kind and framework.
func promptAppList() ([]project.App, error) {
	kinds := []string{"A website", "A dashboard"}
	var apps []project.App
	for {
		var name string
		if err := ask(&survey.Input{
			Message: fmt.Sprintf("Name of app %d:", len(apps)+1),
			Help:    "It's the app's folder in apps/: lowercase letters, digits and hyphens, such as web or back-office.",
		}, &name); err != nil {
			return nil, err
		}
		name = strings.TrimSpace(name)
		err := project.ValidateAppName(name)
		if err == nil && slices.ContainsFunc(apps, func(a project.App) bool { return a.Name == name }) {
			err = fmt.Errorf("app %q is listed twice", name)
		}
		if err != nil {
			fmt.Printf("! %v\n", err)
			continue
		}

		var kind string
		if err := ask(&survey.Select{Message: fmt.Sprintf("What is %s?", name), Options: kinds, Default: kinds[0]}, &kind); err != nil {
			return nil, err
		}
		app := project.App{Name: name, Kind: project.KindWebsite}
		if kind == kinds[1] {
			app.Kind = project.KindDashboard
		}
		if app.Framework, err = promptFramework(name, app.Kind); err != nil {
			return nil, err
		}
		apps = append(apps, app)

		// Someone who picked "Other" most likely has more than one.
		more := len(apps) == 1
		if err := ask(&survey.Confirm{Message: "Add another app?", Default: more}, &more); err != nil {
			return nil, err
		}
		if !more {
			return apps, nil
		}
	}
}

func promptFramework(what, kind string) (string, error) {
	choices := frameworkChoices[kind]
	var labels []string
	for _, c := range choices {
		labels = append(labels, c.label)
	}
	var label string
	if err := ask(&survey.Select{
		Message: fmt.Sprintf("Framework for %s:", what),
		Options: labels,
		Default: labels[0],
		Help:    "Next.js renders pages on a server, so they arrive with their content. React + Vite makes an app that runs in the browser.",
	}, &label); err != nil {
		return "", err
	}
	return choices[slices.Index(labels, label)].value, nil
}
