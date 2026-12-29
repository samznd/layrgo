package cli

import (
	"fmt"
	"slices"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/samznd/layrgo/v2/internal/project"
	"github.com/samznd/layrgo/v2/internal/scaffold"
)

// guidedChoices are what someone who isn't a software developer can ask for.
// Everything else about the project is decided for them.
var guidedChoices = []struct {
	label string
	kinds []string
}{
	{"A website: pages the public visits, such as a shop or a landing page", []string{project.KindWebsite}},
	{"A dashboard: private screens for you or your team, such as an admin panel", []string{project.KindDashboard}},
	{"A website and a dashboard", []string{project.KindWebsite, project.KindDashboard}},
}

// guidedAppNames are the names of the apps in a project with both.
var guidedAppNames = map[string]string{project.KindWebsite: "web", project.KindDashboard: "admin"}

// promptGuided asks someone who isn't a software developer what they want, and
// fills in the rest of cfg with what Layrgo suggests. It shows them the result
// in plain words; turning it down asks again.
func promptGuided(cfg *scaffold.Config) error {
	// SQLite, as PostgreSQL needs Docker.
	cfg.Database = "sqlite"

	var labels []string
	for _, c := range guidedChoices {
		labels = append(labels, c.label)
	}
	for {
		var answer string
		if err := ask(&survey.Select{
			Message: "What will people use?",
			Options: labels,
			Default: labels[0],
			Help:    "If you're not sure, start with a website.",
		}, &answer); err != nil {
			return err
		}
		var apps []project.App
		for _, kind := range guidedChoices[slices.Index(labels, answer)].kinds {
			apps = append(apps, project.App{Name: guidedAppNames[kind], Kind: kind, Framework: project.SuggestedFramework[kind]})
		}
		setApps(cfg, apps)

		// Someone who goes back to change the apps isn't asked this again.
		if cfg.SDD == nil {
			agents, err := promptAgents()
			if err != nil {
				return err
			}
			cfg.SDD = &scaffold.SDD{Mode: "guided", Agents: agents}
		}

		fmt.Printf("\nHere's what you'll get:\n\n%s\n", guidedSummary(apps))
		use := true
		if err := ask(&survey.Confirm{
			Message: "Make this project?",
			Default: true,
			Help:    "No goes back to the question about what people will use.",
		}, &use); err != nil {
			return err
		}
		if use {
			return nil
		}
	}
}

// guidedSummary says what a project will have, for someone who doesn't write
// code.
func guidedSummary(apps []project.App) string {
	var b strings.Builder
	for _, a := range apps {
		switch a.Kind {
		case project.KindWebsite:
			fmt.Fprintf(&b, "  A website, made with %s. Search engines can find its pages.\n", frameworkLabels[a.Framework])
		case project.KindDashboard:
			fmt.Fprintf(&b, "  A dashboard, made with %s. It's for private screens.\n", frameworkLabels[a.Framework])
		}
	}
	if len(apps) > 1 {
		b.WriteString("  They share one look: change a colour once and both change.\n")
	}
	b.WriteString("  A database that needs nothing installed (SQLite).\n")
	b.WriteString("  Guided mode: your agent explains each change in plain words and waits for\n  your OK.\n")
	return b.String()
}
