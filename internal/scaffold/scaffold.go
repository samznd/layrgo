package scaffold

import (
	"fmt"
	"runtime"
	"strconv"
	"strings"

	"github.com/samznd/layrgo/v2/internal/fullstack"
	"github.com/samznd/layrgo/v2/internal/project"
)

// Scaffold generates a complete project at cfg.ProjectPath and installs its
// dependencies.
func Scaffold(cfg Config) error {
	if err := WriteFiles(cfg); err != nil {
		return err
	}
	return installFullStack(cfg)
}

// WriteFiles generates the files and directories without touching the
// network, so tests can cover every shape without running "go get".
func WriteFiles(cfg Config) error {
	if cfg.Frontend == "" && len(cfg.Apps) == 0 {
		cfg.Frontend = "none"
	}
	if err := validateConfig(cfg); err != nil {
		return err
	}
	var layrgoYAML project.Config
	if cfg.SDD != nil {
		layrgoYAML = projectConfig(cfg)
		if err := layrgoYAML.Validate(); err != nil {
			return err
		}
	}
	return writeFullStack(cfg, layrgoYAML)
}

// projectConfig builds layrgo.yaml's content from the scaffold settings.
func projectConfig(cfg Config) project.Config {
	stack := project.NewStack(Framework, cfg.Database, "none")
	mode := strings.ToLower(cfg.SDD.Mode)
	if mode == "" {
		mode = "standard"
	}
	agents := make([]string, 0, len(cfg.SDD.Agents))
	for _, a := range cfg.SDD.Agents {
		agents = append(agents, strings.ToLower(a))
	}
	version := project.ConfigVersion
	if len(cfg.Apps) > 0 {
		version = project.AppsVersion
	}
	kind := ""
	if cfg.Dashboard {
		kind = project.KindDashboard
	}
	return project.Config{
		Version:    version,
		Name:       cfg.ProjectName,
		Frontend:   project.Frontend{Framework: strings.ToLower(cfg.Frontend), Kind: kind},
		Apps:       cfg.Apps,
		Repository: "monorepo",
		Backend: project.Backend{
			Architecture: Architecture,
			Framework:    stack.Framework,
			Database:     stack.Database,
			ORM:          stack.ORM,
		},
		SDD:    project.SDD{Enabled: true, Mode: mode, Workflow: project.WorkflowTracked},
		Agents: agents,
		Checks: fullstack.Checks(),
	}
}

func validateConfig(cfg Config) error {
	if cfg.ProjectName == "" || cfg.ProjectPath == "" {
		return fmt.Errorf("project name and path are required")
	}
	if cfg.Database == "" {
		return fmt.Errorf("a database is required")
	}
	if err := checkToolchain(runtime.Version()); err != nil {
		return err
	}
	if err := project.CheckAvailable("frontend", strings.ToLower(cfg.Frontend)); err != nil {
		return err
	}
	return fullStackOptions(cfg).Validate()
}

// minStdlibRoutingGo is the first Go minor version where http.ServeMux
// understands "GET /path" patterns. Older versions treat the whole string as a
// path, so the project builds and runs but every request 404s.
const minStdlibRoutingGo = 22

// checkToolchain rejects a Go toolchain too old for net/http's routing.
// goVersion is runtime.Version() ("go1.23.4", or a devel/custom string).
func checkToolchain(goVersion string) error {
	minor, ok := goMinor(goVersion)
	if !ok {
		// Can't parse it (a devel build?), so don't block.
		return nil
	}
	if minor < minStdlibRoutingGo {
		return fmt.Errorf("Layrgo projects need Go 1.%d or newer for net/http routing, but this toolchain is %s; upgrade Go", minStdlibRoutingGo, goVersion)
	}
	return nil
}

// goMinor extracts the minor version from a "go1.23.4" style string. It reports
// false when the string is not a released "go1.N" version.
func goMinor(goVersion string) (int, bool) {
	rest, ok := strings.CutPrefix(goVersion, "go1.")
	if !ok {
		return 0, false
	}
	if i := strings.IndexFunc(rest, func(r rune) bool { return r < '0' || r > '9' }); i >= 0 {
		rest = rest[:i]
	}
	if rest == "" {
		return 0, false
	}
	minor, err := strconv.Atoi(rest)
	if err != nil {
		return 0, false
	}
	return minor, true
}
