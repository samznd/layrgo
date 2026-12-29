package project

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// App is one app of a project with several: a folder in apps/.
type App struct {
	Name      string `yaml:"name"`
	Kind      string `yaml:"kind"`      // KindWebsite or KindDashboard
	Framework string `yaml:"framework"` // vite or nextjs
}

// The kinds of app. The kind decides how an app is styled.
const (
	KindWebsite   = "website"   // Tailwind CSS alone
	KindDashboard = "dashboard" // shadcn/ui components, on Tailwind CSS
)

// Kinds and AppFrameworks list the values an app's settings accept.
var (
	Kinds         = []string{KindWebsite, KindDashboard}
	AppFrameworks = []string{"vite", "nextjs"}
)

// SuggestedFramework is the framework each kind of app gets unless a person
// picks another. A website's pages should arrive with their content, so search
// finds them. A dashboard is behind a login, and doesn't need a server for its
// pages.
var SuggestedFramework = map[string]string{KindWebsite: "nextjs", KindDashboard: "vite"}

// appName allows what works as a folder and as an npm package name.
var appName = regexp.MustCompile(`^[a-z][a-z0-9]*(-[a-z0-9]+)*$`)

// maxAppName keeps the package name, which adds the project's, within npm's
// limit of 214 characters.
const maxAppName = 50

// reservedAppNames are the packages every project with several apps has: an
// app is @<project>/<name>, and so are they.
var reservedAppNames = []string{"ui", "api-client"}

// ValidateApps checks the apps of a project with several. One app or none is
// the layout with frontend/, or without it, so apps has two or more, or is
// empty.
func ValidateApps(apps []App) error {
	if len(apps) == 1 {
		return fmt.Errorf("apps lists only %q; a project with one app keeps it in frontend/", apps[0].Name)
	}
	seen := map[string]bool{}
	for _, a := range apps {
		if err := ValidateApp(a); err != nil {
			return err
		}
		if seen[a.Name] {
			return fmt.Errorf("app %q is listed twice", a.Name)
		}
		seen[a.Name] = true
	}
	return nil
}

// ValidateApp checks one app on its own.
func ValidateApp(a App) error {
	if err := ValidateAppName(a.Name); err != nil {
		return err
	}
	if !slices.Contains(Kinds, a.Kind) {
		return fmt.Errorf("app %q has kind %q (allowed: %s)", a.Name, a.Kind, strings.Join(Kinds, ", "))
	}
	if !slices.Contains(AppFrameworks, a.Framework) {
		return fmt.Errorf("app %q has framework %q (allowed: %s)", a.Name, a.Framework, strings.Join(AppFrameworks, ", "))
	}
	return nil
}

// ValidateAppName checks that name works as a folder in apps/ and as a package
// name.
func ValidateAppName(name string) error {
	switch {
	case !appName.MatchString(name):
		return fmt.Errorf("app name %q must start with a letter and have only lowercase letters, digits and single hyphens", name)
	case len(name) > maxAppName:
		return fmt.Errorf("app name %q is longer than %d characters", name, maxAppName)
	case slices.Contains(reservedAppNames, name):
		return fmt.Errorf("app name %q is taken by packages/%s; pick another", name, name)
	}
	return nil
}
