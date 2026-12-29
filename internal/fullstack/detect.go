package fullstack

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"github.com/samznd/layrgo/v2/internal/project"
)

// FrontendOf is the frontend for layrgo.yaml's frontend.framework value, in
// which "none" means no frontend.
func FrontendOf(framework string) string {
	if framework == "none" {
		return FrontendNone
	}
	return framework
}

func fileExists(parts ...string) bool {
	_, err := os.Stat(filepath.Join(parts...))
	return err == nil
}

func hasNextConfig(dir string) bool {
	return fileExists(dir, "next.config.ts") || fileExists(dir, "next.config.mjs") || fileExists(dir, "next.config.js")
}

// DetectFrontend says which frontend the project at root has, from its
// files: a Next.js config means Next.js, any other frontend/package.json
// means Vite.
func DetectFrontend(root string) string {
	switch dir := filepath.Join(root, "frontend"); {
	case hasNextConfig(dir):
		return FrontendNext
	case fileExists(dir, "package.json"):
		return FrontendVite
	}
	return FrontendNone
}

// DetectDashboard reports whether the frontend of the project at root is a
// dashboard: it has the settings of shadcn/ui's tool.
func DetectDashboard(root string) bool {
	return DetectFrontend(root) != FrontendNone && fileExists(root, "frontend", "components.json")
}

// HasSharedFolder reports whether the project at root has a frontend with the
// layout of v2.2.1 and earlier.
func HasSharedFolder(root string) bool {
	return fileExists(root, "frontend", "src", "shared", "api")
}

// DetectApps lists the apps of a monorepo Layrgo made, from its files, for a
// project without layrgo.yaml. It's empty for any other project. The apps are
// in the order eslint.config.js lists them, as their ports depend on it.
func DetectApps(root string) ([]project.App, error) {
	if !fileExists(root, "pnpm-workspace.yaml") || !fileExists(root, "packages", "api-client", "package.json") || DetectFrontend(root) != FrontendNone {
		return nil, nil
	}
	folders, err := os.ReadDir(filepath.Join(root, "apps"))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var apps []project.App
	for _, f := range folders {
		dir := filepath.Join(root, "apps", f.Name())
		app := project.App{Name: f.Name(), Kind: project.KindWebsite}
		switch {
		case hasNextConfig(dir):
			app.Framework = FrontendNext
		case fileExists(dir, "vite.config.ts"):
			app.Framework = FrontendVite
		default:
			continue // not one of the kinds Layrgo makes
		}
		// Only a dashboard's stylesheet takes in the components' styles.
		css, err := os.ReadFile(filepath.Join(dir, "src", "app", "globals.css"))
		if err != nil && !errors.Is(err, fs.ErrNotExist) {
			return nil, err
		}
		if strings.Contains(string(css), "@repo/ui/components.css") {
			app.Kind = project.KindDashboard
		}
		apps = append(apps, app)
	}

	config, err := os.ReadFile(filepath.Join(root, "eslint.config.js"))
	if err != nil && !errors.Is(err, fs.ErrNotExist) {
		return nil, err
	}
	place := func(name string) int {
		at := regexp.MustCompile(`(?m)^  "?` + regexp.QuoteMeta(name) + `"?: "`).FindIndex(config)
		if at == nil {
			return len(config)
		}
		return at[0]
	}
	slices.SortStableFunc(apps, func(a, b project.App) int { return place(a.Name) - place(b.Name) })
	return apps, nil
}
