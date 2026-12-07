package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/samznd/layrgo/internal/project"
	"github.com/samznd/layrgo/internal/scaffold"
	"github.com/spf13/cobra"
)

var (
	flagFramework string
	flagDatabase  string
	flagORM       string
	flagNoORM     bool
	flagForce     bool

	flagSDD          bool
	flagSDDMode      string
	flagAgents       []string
	flagFrontend     string
	flagRepo         string
	flagArchitecture string

	// flagChanged reports whether a flag was set on the command line. RunE
	// points it at cobra's answer; tests set it directly.
	flagChanged = func(name string) bool { return false }

	// ask asks one interactive question. Tests replace it with scripted answers.
	ask = survey.AskOne
)

// The flags added for spec-driven development and the project's shape.
var sddFlags = []string{"sdd", "sdd-mode", "agents", "frontend", "repo", "architecture"}

// InitCmd scaffolds a new Go web application.
var InitCmd = &cobra.Command{
	Use:   "init [project-name]",
	Short: "Initialize a new Go web application",
	Long: `Initialize a new Go web application with a handler, service and data layer already wired up.

Run without flags for an interactive wizard, or pass a project name with
flags to scaffold non-interactively (great for scripts and demos).

Examples:
  layrgo init
  layrgo init myapi --framework gin --database Postgres --orm GORM
  layrgo init myapi --framework chi --database SQLite --no-orm
  layrgo init myapi --framework gin --database Postgres --no-orm --sdd-mode guided
  layrgo init myapi --framework gin --database Postgres --no-orm --sdd=false
  layrgo init shop --framework chi --database Postgres --frontend vite
  layrgo init shop --framework echo --database SQLite --architecture modular-monolith

By default the project is a layered API, packaged by feature: internal/message
holds the sample endpoint's handler, service, store and routes together.

--frontend vite makes a full-stack project: an OpenAPI contract (api/openapi.yaml),
a modular-monolith Go backend (backend/) and a React + Vite frontend (frontend/),
with one Makefile. --architecture modular-monolith alone gives the same backend
and contract without the frontend. Both use database/sql, and every framework
but Fiber.

Spec-driven development is on by default: the project gets layrgo.yaml, specs/
and the workflow skills, and coding agents write a spec and a plan and wait for
your approval before they build. --sdd=false generates the project exactly as
before. Next.js, separate repositories and microservices aren't available yet;
choosing one says where it stands.

Scaffolding refuses to write into a non-empty directory; pass --force to override.`,
	Args: cobra.MaximumNArgs(1),
	RunE: func(cmd *cobra.Command, args []string) error {
		flagChanged = cmd.Flags().Changed
		cfg, err := resolveConfig(args)
		if err != nil {
			return err
		}

		if err := ensureTargetDir(cfg.ProjectPath, flagForce); err != nil {
			return err
		}

		// Only clean up a directory we created.
		_, statErr := os.Stat(cfg.ProjectPath)
		weCreatedDir := os.IsNotExist(statErr)

		if err := os.MkdirAll(cfg.ProjectPath, 0o755); err != nil {
			return fmt.Errorf("create project directory: %w", err)
		}

		if err := scaffold.Scaffold(cfg); err != nil {
			if weCreatedDir {
				if rmErr := os.RemoveAll(cfg.ProjectPath); rmErr != nil {
					fmt.Printf("⚠️  could not clean up %s: %v\n", cfg.ProjectPath, rmErr)
				} else {
					fmt.Printf("🧹 Removed partially created %s\n", cfg.ProjectPath)
				}
			}
			return err
		}

		printSuccess(cfg)
		return nil
	},
}

func init() {
	InitCmd.Flags().StringVar(&flagFramework, "framework", "", "web framework: "+strings.Join(Frameworks, ", "))
	InitCmd.Flags().StringVar(&flagDatabase, "database", "", "database: Postgres, MySQL, or SQLite")
	InitCmd.Flags().StringVar(&flagORM, "orm", "", "ORM: GORM, XORM, or Ent")
	InitCmd.Flags().BoolVar(&flagNoORM, "no-orm", false, "use database/sql instead of an ORM")
	InitCmd.Flags().BoolVar(&flagForce, "force", false, "scaffold into a non-empty directory, overwriting existing files")

	InitCmd.Flags().BoolVar(&flagSDD, "sdd", true, "set up spec-driven development (layrgo.yaml, specs/, skills); --sdd=false generates the project as before")
	InitCmd.Flags().StringVar(&flagSDDMode, "sdd-mode", "standard", "SDD mode: standard, or guided for people who aren't software developers")
	InitCmd.Flags().StringSliceVar(&flagAgents, "agents", project.Agents, "coding agents to set up for: "+strings.Join(project.Agents, ", "))
	InitCmd.Flags().StringVar(&flagFrontend, "frontend", "none", "frontend: none (API only) or vite (React + Vite, with the modular monolith); nextjs is not available yet")
	InitCmd.Flags().StringVar(&flagRepo, "repo", "monorepo", "repository layout: monorepo; separate is not available yet")
	InitCmd.Flags().StringVar(&flagArchitecture, "architecture", "layered", "backend architecture: layered or modular-monolith; microservices is not available yet")
}

func resolveConfig(args []string) (scaffold.Config, error) {
	if len(args) == 1 {
		return configFromFlags(args[0])
	}
	if hasNonInteractiveFlags() {
		return scaffold.Config{}, fmt.Errorf("project name is required when using --framework, --database, --orm or the SDD flags")
	}
	return promptConfig()
}

func hasNonInteractiveFlags() bool {
	if flagFramework != "" || flagDatabase != "" || flagORM != "" || flagNoORM {
		return true
	}
	for _, name := range sddFlags {
		if flagChanged(name) {
			return true
		}
	}
	return false
}

func configFromFlags(name string) (scaffold.Config, error) {
	cfg := scaffold.Config{
		ProjectName: name,
		ProjectPath: filepath.Join(".", name),
		Framework:   flagFramework,
		Database:    flagDatabase,
		ORM:         "none",
	}

	if err := validateProjectName(name); err != nil {
		return cfg, err
	}

	if cfg.Framework == "" || cfg.Database == "" {
		return cfg, fmt.Errorf("--framework and --database are required for non-interactive init")
	}

	if flagNoORM && flagORM != "" {
		return cfg, fmt.Errorf("use either --no-orm or --orm, not both")
	}

	if flagORM != "" {
		cfg.ORM = flagORM
	}

	framework, err := canonicalChoice("framework", cfg.Framework, Frameworks)
	if err != nil {
		return cfg, err
	}
	cfg.Framework = framework

	database, err := canonicalChoice("database", cfg.Database, []string{"Postgres", "MySQL", "SQLite"})
	if err != nil {
		return cfg, err
	}
	cfg.Database = database

	if cfg.ORM != "none" {
		orm, err := canonicalChoice("orm", cfg.ORM, []string{"GORM", "XORM", "Ent"})
		if err != nil {
			return cfg, err
		}
		cfg.ORM = orm
	}

	if err := applySDDFlags(&cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// applySDDFlags validates the shape and SDD flags and sets them on cfg. A
// known but unshipped shape fails here, before any directory is created.
func applySDDFlags(cfg *scaffold.Config) error {
	shape := []struct {
		option, flag string
		value        *string
		dflt         string
		allowed      []string
		set          *string
	}{
		{"frontend", "frontend", &flagFrontend, "none", project.Frontends, &cfg.Frontend},
		{"repository", "repo", &flagRepo, "monorepo", project.Repositories, &cfg.Repository},
		{"architecture", "architecture", &flagArchitecture, "layered", project.Architectures, &cfg.Architecture},
	}
	// A frontend needs the modular monolith's contract, so --frontend vite
	// implies it unless --architecture says otherwise.
	if strings.EqualFold(flagFrontend, "vite") && !flagChanged("architecture") {
		flagArchitecture = "modular-monolith"
	}
	for _, o := range shape {
		value := *o.value
		if value == "" {
			value = o.dflt
		}
		v, err := canonicalChoice(o.flag, value, o.allowed)
		if err != nil {
			return err
		}
		if err := project.CheckAvailable(o.option, v); err != nil {
			return err
		}
		*o.set = v
	}
	if err := project.CheckShape(cfg.Frontend, cfg.Architecture,
		strings.ToLower(cfg.Framework), strings.ToLower(cfg.ORM)); err != nil {
		return err
	}

	if !flagSDD {
		if flagChanged("sdd-mode") || flagChanged("agents") {
			return fmt.Errorf("--sdd-mode and --agents only apply with spec-driven development on; drop them, or drop --sdd=false")
		}
		cfg.SDD = nil
		return nil
	}

	mode := flagSDDMode
	if mode == "" {
		mode = "standard"
	}
	mode, err := canonicalChoice("sdd-mode", mode, project.SDDModes)
	if err != nil {
		return err
	}
	agents := flagAgents
	if !flagChanged("agents") && len(agents) == 0 {
		agents = project.Agents
	}
	var canonical []string
	for _, a := range agents {
		a = strings.TrimSpace(a)
		if a == "" {
			continue
		}
		c, err := canonicalChoice("agent", a, project.Agents)
		if err != nil {
			return err
		}
		if !slices.Contains(canonical, c) {
			canonical = append(canonical, c)
		}
	}
	cfg.SDD = &scaffold.SDD{Mode: mode, Agents: canonical}
	return nil
}

// Frameworks is the list of supported frameworks. The flag help, validation
// and the wizard all read it.
var Frameworks = []string{"Fiber", "Gin", "Echo", "Chi", "Iris", "stdlib"}

// canonicalChoice matches value case-insensitively and returns the spelling
// from allowed.
func canonicalChoice(name, value string, allowed []string) (string, error) {
	for _, a := range allowed {
		if strings.EqualFold(value, a) {
			return a, nil
		}
	}
	return "", fmt.Errorf("invalid %s %q (allowed: %s)", name, value, strings.Join(allowed, ", "))
}

func promptConfig() (scaffold.Config, error) {
	var cfg scaffold.Config

	if err := ask(&survey.Input{Message: "What is your project name?"}, &cfg.ProjectName); err != nil {
		return cfg, cancelErr(err)
	}

	frontend, err := promptFrontend()
	if err != nil {
		return cfg, cancelErr(err)
	}
	cfg.Frontend = frontend
	cfg.Repository = "monorepo"

	// A frontend needs the modular monolith, so the question is skipped.
	cfg.Architecture = "modular-monolith"
	if frontend == "none" {
		arch, err := promptArchitecture()
		if err != nil {
			return cfg, cancelErr(err)
		}
		cfg.Architecture = arch
	}
	layered := cfg.Architecture == "layered"

	frameworks := Frameworks
	if !layered {
		// The modular monolith's code generator doesn't support Fiber v3.
		frameworks = slices.DeleteFunc(slices.Clone(Frameworks), func(f string) bool { return f == "Fiber" })
	}
	if err := ask(&survey.Select{
		Message: "Choose your web framework:",
		Options: frameworks,
	}, &cfg.Framework); err != nil {
		return cfg, cancelErr(err)
	}

	if err := ask(&survey.Select{
		Message: "Choose your database system:",
		Options: []string{"Postgres", "MySQL", "SQLite"},
	}, &cfg.Database); err != nil {
		return cfg, cancelErr(err)
	}

	cfg.ORM = "none"

	// The modular monolith's modules use database/sql.
	if layered {
		var useORM bool
		if err := ask(&survey.Confirm{Message: "Would you like to use an ORM?"}, &useORM); err != nil {
			return cfg, cancelErr(err)
		}

		if useORM {
			if err := ask(&survey.Select{
				Message: "Choose your ORM framework:",
				Options: []string{"GORM", "XORM", "Ent"},
			}, &cfg.ORM); err != nil {
				return cfg, cancelErr(err)
			}
		}
	}

	sdd, err := promptSDD()
	if err != nil {
		return cfg, cancelErr(err)
	}
	cfg.SDD = sdd

	if err := validateProjectName(cfg.ProjectName); err != nil {
		return cfg, err
	}

	cfg.ProjectPath = filepath.Join(".", cfg.ProjectName)
	return cfg, nil
}

// frontendChoices are the wizard's frontend options, in order, with their
// layrgo.yaml values. The labels say which ones aren't available yet.
var frontendChoices = []struct{ label, value string }{
	{"React + Vite (recommended)", "vite"},
	{"None, API only", "none"},
	{"Next.js", "nextjs"},
}

// promptFrontend asks for the frontend. Picking one that doesn't ship yet
// says where it stands and asks again.
func promptFrontend() (string, error) {
	labels := make([]string, len(frontendChoices))
	values := map[string]string{}
	for i, c := range frontendChoices {
		label := c.label
		if _, unavailable := project.Unavailable["frontend"][c.value]; unavailable {
			label += " (not available yet)"
		}
		labels[i] = label
		values[label] = c.value
	}
	for {
		var label string
		if err := ask(&survey.Select{
			Message: "Choose the frontend:",
			Options: labels,
			Default: labels[0],
			Help:    "React + Vite adds a frontend generated against the same API contract as the backend.",
		}, &label); err != nil {
			return "", err
		}
		value := values[label]
		if err := project.CheckAvailable("frontend", value); err != nil {
			fmt.Printf("ℹ️  %v\n", err)
			continue
		}
		return value, nil
	}
}

// architectureChoices are the wizard's architecture options, in order. The
// labels say which ones aren't available yet.
func architectureChoices() (labels []string, values map[string]string) {
	values = map[string]string{}
	names := map[string]string{
		"layered":          "Layered (recommended)",
		"modular-monolith": "Modular monolith",
		"microservices":    "Microservices",
	}
	for _, v := range project.Architectures {
		label := names[v]
		if _, unavailable := project.Unavailable["architecture"][v]; unavailable {
			label += " (not available yet)"
		}
		labels = append(labels, label)
		values[label] = v
	}
	return labels, values
}

// promptArchitecture asks for the backend architecture. Picking one that
// doesn't ship yet says where it stands and asks again, so the wizard never
// stops halfway or builds a partial project.
func promptArchitecture() (string, error) {
	labels, values := architectureChoices()
	for {
		var label string
		if err := ask(&survey.Select{
			Message: "Choose the backend architecture:",
			Options: labels,
			Default: labels[0],
		}, &label); err != nil {
			return "", err
		}
		value := values[label]
		if err := project.CheckAvailable("architecture", value); err != nil {
			fmt.Printf("ℹ️  %v\n", err)
			continue
		}
		return value, nil
	}
}

// agentChoices maps the wizard's agent labels to layrgo.yaml values.
var agentChoices = []struct{ label, value string }{
	{"Codex", "codex"},
	{"Claude Code", "claude"},
	{"Cursor", "cursor"},
}

// promptSDD asks whether to set up spec-driven development and, if so, the
// mode and the coding agents. It returns nil when SDD is off.
func promptSDD() (*scaffold.SDD, error) {
	useSDD := true
	if err := ask(&survey.Confirm{
		Message: "Set up spec-driven development?",
		Default: true,
		Help:    "Adds layrgo.yaml, specs/ and the workflow skills. Coding agents write a spec and a plan, and wait for your approval before they build.",
	}, &useSDD); err != nil {
		return nil, err
	}
	if !useSDD {
		return nil, nil
	}

	developer := true
	if err := ask(&survey.Confirm{
		Message: "Are you a software developer?",
		Default: true,
		Help:    "No: approvals come as plain-language summaries (guided mode).",
	}, &developer); err != nil {
		return nil, err
	}
	mode := "standard"
	if !developer {
		mode = "guided"
	}

	labels := make([]string, len(agentChoices))
	for i, a := range agentChoices {
		labels[i] = a.label
	}
	var picked []string
	if err := ask(&survey.MultiSelect{
		Message: "Which coding agents will work on this project?",
		Options: labels,
		Default: labels,
	}, &picked); err != nil {
		return nil, err
	}
	agents := []string{}
	for _, a := range agentChoices {
		if slices.Contains(picked, a.label) {
			agents = append(agents, a.value)
		}
	}
	return &scaffold.SDD{Mode: mode, Agents: agents}, nil
}

func cancelErr(err error) error {
	fmt.Println("\nOperation canceled by user.")
	return err
}

// ensureTargetDir refuses a non-empty directory unless force is set, so a
// mistyped name can't overwrite an existing project.
func ensureTargetDir(path string, force bool) error {
	if force {
		return nil
	}

	entries, err := os.ReadDir(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil
		}
		return fmt.Errorf("inspect project directory: %w", err)
	}
	if len(entries) > 0 {
		return fmt.Errorf("directory %s is not empty (use --force to scaffold into it anyway)", path)
	}
	return nil
}

// validateProjectName rejects names that can't be a Go module path or that
// would put the project outside the current directory.
func validateProjectName(name string) error {
	if strings.TrimSpace(name) == "" {
		return fmt.Errorf("project name is required")
	}
	if name != filepath.Clean(name) || filepath.IsAbs(name) {
		return fmt.Errorf("invalid project name %q: must be a plain directory name", name)
	}
	if strings.ContainsAny(name, `/\`) || name == ".." || name == "." {
		return fmt.Errorf("invalid project name %q: must not contain path separators", name)
	}
	if strings.ContainsAny(name, " \t\n\"'`!$&*()[]{}<>|;:?") {
		return fmt.Errorf("invalid project name %q: must be a valid Go module path (letters, digits, '.', '-', '_')", name)
	}
	return nil
}
