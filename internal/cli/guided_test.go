package cli

import (
	"reflect"
	"slices"
	"strings"
	"testing"

	"github.com/samznd/layrgo/v2/internal/project"
)

// Someone who isn't a developer is asked only what they can answer, and gets
// what --app would pick for the same apps.
func TestWizardGuided(t *testing.T) {
	website, dashboard, both := guidedChoices[0].label, guidedChoices[1].label, guidedChoices[2].label
	agents := []string{"Claude Code"}
	const (
		name      = "What is your project name?"
		developer = "Are you a software developer?"
		use       = "What will people use?"
		which     = "Which coding agents will work on this project?"
		confirm   = "Make this project?"
	)
	for title, tc := range map[string]struct {
		answers []any
		flags   []string
		asked   []string
	}{
		"a website": {
			answers: []any{website, agents, true},
			flags:   []string{"web=website"},
			asked:   []string{name, developer, use, which, confirm},
		},
		"a dashboard": {
			answers: []any{dashboard, agents, true},
			flags:   []string{"admin=dashboard"},
			asked:   []string{name, developer, use, which, confirm},
		},
		"both": {
			answers: []any{both, agents, true},
			flags:   []string{"web=website", "admin=dashboard"},
			asked:   []string{name, developer, use, which, confirm},
		},
		"going back": {
			answers: []any{both, agents, false, dashboard, true},
			flags:   []string{"admin=dashboard"},
			asked:   []string{name, developer, use, which, confirm, use, confirm},
		},
	} {
		t.Run(title, func(t *testing.T) {
			asked := scripted(t, append([]any{"shop", false}, tc.answers...)...)
			got, err := promptConfig()
			if err != nil {
				t.Fatal(err)
			}
			if !slices.Equal(*asked, tc.asked) {
				t.Errorf("asked %q, want %q", *asked, tc.asked)
			}
			if got.SDD == nil || got.SDD.Mode != "guided" || !slices.Equal(got.SDD.Agents, []string{"claude"}) {
				t.Errorf("SDD = %+v, want guided with claude", got.SDD)
			}
			if got.Database != "sqlite" || got.ProjectPath != "shop" {
				t.Errorf("cfg = %+v", got)
			}
			apps, err := parseApps(tc.flags)
			if err != nil {
				t.Fatal(err)
			}
			want := got
			setApps(&want, apps)
			if !reflect.DeepEqual(got, want) {
				t.Errorf("cfg = %+v, want the apps of --app %q", got, tc.flags)
			}
		})
	}
}

func TestGuidedSummary(t *testing.T) {
	site := project.App{Name: "web", Kind: project.KindWebsite, Framework: "nextjs"}
	dash := project.App{Name: "admin", Kind: project.KindDashboard, Framework: "vite"}
	both := guidedSummary([]project.App{site, dash})
	for _, want := range []string{"A website, made with Next.js", "A dashboard, made with React + Vite", "share one look", "SQLite", "Guided mode"} {
		if !strings.Contains(both, want) {
			t.Errorf("the summary doesn't say %q:\n%s", want, both)
		}
	}
	if one := guidedSummary([]project.App{site}); strings.Contains(one, "dashboard") || strings.Contains(one, "share") {
		t.Errorf("the summary of one website:\n%s", one)
	}
}

// A name that can't be used is refused before any other question.
func TestWizardChecksTheNameFirst(t *testing.T) {
	asked := scripted(t, "My Shop")
	if _, err := promptConfig(); err == nil {
		t.Error("no error for a name with a space")
	}
	if len(*asked) != 1 {
		t.Errorf("asked %q", *asked)
	}
}
