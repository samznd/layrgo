package cli

import (
	"io"
	"os"
	"reflect"
	"strings"
	"testing"

	"github.com/samznd/layrgo/v2/internal/project"
	"github.com/samznd/layrgo/v2/internal/scaffold"
)

var (
	webNext   = project.App{Name: "web", Kind: "website", Framework: "nextjs"}
	adminVite = project.App{Name: "admin", Kind: "dashboard", Framework: "vite"}
	twoApps   = []project.App{webNext, adminVite}
)

func TestAppFlag(t *testing.T) {
	for _, tc := range []struct {
		flags     []string
		frontend  string
		dashboard bool
		apps      []project.App
	}{
		{[]string{"web=website"}, "nextjs", false, nil},
		{[]string{"web=website:vite"}, "vite", false, nil},
		{[]string{"admin=dashboard"}, "vite", true, nil},
		{[]string{"admin=Dashboard:NextJS"}, "nextjs", true, nil},
		{[]string{"web=website", "admin=dashboard"}, "", false, twoApps},
		{[]string{"back-office=dashboard:nextjs", "site=website:vite"}, "", false, []project.App{
			{Name: "back-office", Kind: "dashboard", Framework: "nextjs"},
			{Name: "site", Kind: "website", Framework: "vite"},
		}},
	} {
		baseFlags(t)
		flagApps = tc.flags
		flagChanged = changed("app")
		cfg, err := configFromFlags("shop")
		if err != nil {
			t.Errorf("%q: %v", tc.flags, err)
			continue
		}
		if cfg.Frontend != tc.frontend || cfg.Dashboard != tc.dashboard || !reflect.DeepEqual(cfg.Apps, tc.apps) {
			t.Errorf("%q: frontend %q, dashboard %t, apps %v", tc.flags, cfg.Frontend, cfg.Dashboard, cfg.Apps)
		}
	}
}

func TestAppFlagErrors(t *testing.T) {
	for _, tc := range []struct {
		flags []string
		want  string
	}{
		{[]string{"website"}, "write name=kind"},
		{[]string{"web=shop"}, `invalid kind of app "shop" (allowed: website, dashboard)`},
		{[]string{"web="}, `invalid kind of app ""`},
		{[]string{"web=website:angular"}, `invalid framework "angular" (allowed: vite, nextjs)`},
		{[]string{"web=website:"}, `invalid framework ""`},
		{[]string{"=website"}, "must start with a letter"},
		{[]string{"My App=website"}, "must start with a letter"},
		{[]string{"ui=website"}, "taken by packages/ui"},
		{[]string{"web=website", "web=dashboard"}, "listed twice"},
	} {
		baseFlags(t)
		flagApps = tc.flags
		if _, err := configFromFlags("shop"); err == nil || !strings.Contains(err.Error(), tc.want) {
			t.Errorf("%q: err = %v, want %q", tc.flags, err, tc.want)
		}
	}

	baseFlags(t)
	flagApps, flagFrontend = []string{"web=website"}, "vite"
	flagChanged = changed("app", "frontend")
	if _, err := configFromFlags("shop"); err == nil || !strings.Contains(err.Error(), "can't be used together") {
		t.Errorf("--app with --frontend: err = %v", err)
	}
	flagChanged = changed("app")
	if _, err := resolveConfig(nil); err == nil || !strings.Contains(err.Error(), "project name is required") {
		t.Errorf("--app without a name: err = %v", err)
	}
}

func successMessage(t *testing.T, cfg scaffold.Config) string {
	t.Helper()
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	printSuccess(cfg)
	os.Stdout = stdout
	w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	return string(out)
}

func TestSuccessMessageNamesEachApp(t *testing.T) {
	for _, tc := range []struct {
		cfg  scaffold.Config
		want []string
	}{
		{scaffold.Config{Apps: twoApps}, []string{"monorepo: 2 apps", "apps/web", "a website: Next.js, Tailwind CSS", "a dashboard: React + Vite, shadcn/ui", "web on http://localhost:3001, admin on http://localhost:5173"}},
		{scaffold.Config{Frontend: "vite", Dashboard: true}, []string{"a React + Vite dashboard", "frontend on http://localhost:5173"}},
		{scaffold.Config{Frontend: "nextjs"}, []string{"a Next.js website", "frontend on http://localhost:3001"}},
		{scaffold.Config{Frontend: "none"}, []string{"(API;", "curl http://localhost:3000"}},
	} {
		tc.cfg.ProjectName, tc.cfg.Database = "shop", "sqlite"
		out := successMessage(t, tc.cfg)
		for _, want := range tc.want {
			if !strings.Contains(out, want) {
				t.Errorf("%+v: message doesn't have %q:\n%s", tc.cfg, want, out)
			}
		}
	}
}

func TestWizardApps(t *testing.T) {
	suggestedSite, suggestedDash := frameworkChoices["website"][0].label, frameworkChoices["dashboard"][0].label
	const appsQuestion = "Which apps will this project have, besides the API?"
	for name, tc := range map[string]struct {
		answers   []any
		frontend  string
		dashboard bool
		apps      []project.App
		asked     map[string]int
	}{
		"only the API":     {answers: []any{appsNone}, frontend: "none"},
		"a website":        {answers: []any{appsWebsite, suggestedSite}, frontend: "nextjs"},
		"a dashboard":      {answers: []any{appsDashboard, suggestedDash}, frontend: "vite", dashboard: true},
		"a Next dashboard": {answers: []any{appsDashboard, "Next.js"}, frontend: "nextjs", dashboard: true},
		"both": {
			answers: []any{appsBoth, suggestedSite, suggestedDash, true},
			apps:    twoApps,
			asked:   map[string]int{"Framework for the website:": 1, "Framework for the dashboard:": 1, "Use this layout?": 1},
		},
		"no to the layout goes back": {
			answers:  []any{appsBoth, suggestedSite, suggestedDash, false, appsWebsite, "React + Vite"},
			frontend: "vite",
			asked:    map[string]int{appsQuestion: 2},
		},
		"a list, with names that can't be used": {
			answers: []any{appsOther,
				"My Shop", "shop", "A website", "React + Vite", true,
				"shop", "ui", " back-office ", "A dashboard", "Next.js", false,
				true},
			apps:  []project.App{{Name: "shop", Kind: "website", Framework: "vite"}, {Name: "back-office", Kind: "dashboard", Framework: "nextjs"}},
			asked: map[string]int{"Name of app 1:": 2, "Name of app 2:": 3, "What is back-office?": 1},
		},
		"a list of one": {
			answers:   []any{appsOther, "admin", "A dashboard", suggestedDash, false},
			frontend:  "vite",
			dashboard: true,
			asked:     map[string]int{"Use this layout?": 0},
		},
	} {
		t.Run(name, func(t *testing.T) {
			answers := append(append([]any{"shop", true}, tc.answers...), "SQLite", false)
			asked := scripted(t, answers...)
			cfg, err := promptConfig()
			if err != nil {
				t.Fatal(err)
			}
			if cfg.Frontend != tc.frontend || cfg.Dashboard != tc.dashboard || !reflect.DeepEqual(cfg.Apps, tc.apps) {
				t.Errorf("frontend %q, dashboard %t, apps %v", cfg.Frontend, cfg.Dashboard, cfg.Apps)
			}
			for question, want := range tc.asked {
				got := 0
				for _, q := range *asked {
					if q == question {
						got++
					}
				}
				if got != want {
					t.Errorf("%q asked %d times, want %d: %q", question, got, want, *asked)
				}
			}
		})
	}
}

// The first framework offered is the one --app picks.
func TestWizardSuggestsWhatTheFlagPicks(t *testing.T) {
	for _, kind := range project.Kinds {
		if got, want := frameworkChoices[kind][0].value, project.SuggestedFramework[kind]; got != want {
			t.Errorf("%s: the wizard suggests %s, and --app picks %s", kind, got, want)
		}
	}
}
