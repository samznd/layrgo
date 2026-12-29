package cli

import (
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/samznd/layrgo/v2/internal/fullstack"
	"github.com/samznd/layrgo/v2/internal/project"
	"github.com/samznd/layrgo/v2/internal/scaffold"
	"github.com/spf13/cobra"
)

var (
	flagDatabase string
	flagFrontend string
	flagApps     []string
	flagForce    bool

	flagSDD     bool
	flagSDDMode string
	flagAgents  []string

	// Choices earlier releases offered. They stay as hidden flags so a script
	// written for them gets a clear answer instead of "unknown flag".
	flagFramework    string
	flagORM          string
	flagNoORM        bool
	flagArchitecture string
	flagRepo         string

	// flagChanged reports whether a flag was set on the command line. RunE
	// points it at cobra's answer; tests set it directly.
	flagChanged = func(name string) bool { return false }

	// ask asks one interactive question. Tests replace it with scripted answers.
	ask = survey.AskOne
)

// The flags that make init non-interactive besides --database.
var sddFlags = []string{"sdd", "sdd-mode", "agents", "frontend", "app"}

// Databases are the --database values, in the wizard's order.
var Databases = []string{"PostgreSQL", "SQLite"}

// InitCmd scaffolds a new Go web application.
var InitCmd = &cobra.Command{
	Use:   "init [project-name]",
	Short: "Initialize a new Go web application",
	Long: `Initialize a new Go web application: an OpenAPI contract (api/openapi.yaml),
a modular-monolith backend on net/http and database/sql (backend/), and the
apps you ask for, with one Makefile.

An app is a website (Tailwind CSS) or a dashboard (shadcn/ui), made with
Next.js or React + Vite. One app goes in frontend/. Two or more make a
monorepo: each in apps/, with a theme and an API client they share, and Nx to
run their tasks.

Run without flags for an interactive wizard, or pass a project name with
flags to scaffold non-interactively (great for scripts and demos).

Examples:
  layrgo init
  layrgo init shop --database postgres
  layrgo init shop --database sqlite --app web=website
  layrgo init shop --database sqlite --app web=website --app admin=dashboard
  layrgo init shop --database sqlite --app admin=dashboard:nextjs
  layrgo init shop --database postgres --sdd-mode guided
  layrgo init shop --database postgres --sdd=false

Spec-driven development is on by default: the project gets layrgo.yaml, specs/
and the workflow skills, and coding agents write a spec and a plan and wait for
your approval before they build. --sdd=false leaves all of that out.

Layrgo v1.9.0 was the last release with the layered layout, Gin, Echo, Chi,
Iris, Fiber, MySQL and the ORMs.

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

		cfg.LayrgoRef = layrgoRef()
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
		if len(flagApps) == 1 {
			fmt.Printf("The app is in frontend/, as a project with one app has no apps/ folder. The\nname in --app %s isn't used.\n\n", flagApps[0])
		}
		return nil
	},
}

func init() {
	f := InitCmd.Flags()
	f.StringVar(&flagDatabase, "database", "", "database: postgres or sqlite")
	f.StringVar(&flagFrontend, "frontend", "none", "a website in frontend/: none (API only), vite (React + Vite) or nextjs (Next.js)")
	f.StringArrayVar(&flagApps, "app", nil, "an app, as name=kind or name=kind:framework; repeat it for each app (kinds: website, dashboard; frameworks: nextjs, vite)")
	f.BoolVar(&flagForce, "force", false, "scaffold into a non-empty directory, overwriting existing files")

	f.BoolVar(&flagSDD, "sdd", true, "set up spec-driven development (layrgo.yaml, specs/, skills); --sdd=false leaves it out")
	f.StringVar(&flagSDDMode, "sdd-mode", "standard", "SDD mode: standard, or guided for people who aren't software developers")
	f.StringSliceVar(&flagAgents, "agents", project.Agents, "coding agents to set up for: "+strings.Join(project.Agents, ", "))

	f.StringVar(&flagFramework, "framework", "", "")
	f.StringVar(&flagORM, "orm", "", "")
	f.BoolVar(&flagNoORM, "no-orm", false, "")
	f.StringVar(&flagArchitecture, "architecture", "", "")
	f.StringVar(&flagRepo, "repo", "", "")
	for _, name := range []string{"framework", "orm", "no-orm", "architecture", "repo"} {
		_ = f.MarkHidden(name)
	}
}

func resolveConfig(args []string) (scaffold.Config, error) {
	if err := checkRetiredFlags(); err != nil {
		return scaffold.Config{}, err
	}
	if len(args) == 1 {
		return configFromFlags(args[0])
	}
	if hasNonInteractiveFlags() {
		return scaffold.Config{}, fmt.Errorf("project name is required when using --database, --frontend, --app or the SDD flags")
	}
	return promptConfig()
}

// checkRetiredFlags answers the flags of choices earlier releases offered.
// A value that names what init makes anyway is accepted, so --no-orm and
// --framework stdlib still work.
func checkRetiredFlags() error {
	retired := fmt.Sprintf("; Layrgo %s was the last release with it: go install github.com/samznd/layrgo/cmd/layrgo@%s",
		fullstack.LastRelease, fullstack.LastRelease)
	switch strings.ToLower(flagFramework) {
	case "", "stdlib", "net/http":
	default:
		return fmt.Errorf("--framework %s: projects use net/http now%s", flagFramework, retired)
	}
	if flagORM != "" && !strings.EqualFold(flagORM, "none") {
		return fmt.Errorf("--orm %s: projects use database/sql now%s", flagORM, retired)
	}
	switch strings.ToLower(flagArchitecture) {
	case "", "modular-monolith":
	default:
		return fmt.Errorf("--architecture %s: projects are a modular monolith now%s", flagArchitecture, retired)
	}
	switch strings.ToLower(flagRepo) {
	case "", "monorepo":
	default:
		return fmt.Errorf("--repo %s: separate repositories are not available yet", flagRepo)
	}
	return nil
}

func hasNonInteractiveFlags() bool {
	if flagDatabase != "" {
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
	}

	if err := validateProjectName(name); err != nil {
		return cfg, err
	}
	if flagDatabase == "" {
		return cfg, fmt.Errorf("--database is required for non-interactive init (postgres or sqlite)")
	}
	database, err := canonicalDatabase(flagDatabase)
	if err != nil {
		return cfg, err
	}
	cfg.Database = database

	if err := applyAppFlags(&cfg); err != nil {
		return cfg, err
	}
	if err := applySDDFlags(&cfg); err != nil {
		return cfg, err
	}
	return cfg, nil
}

// canonicalDatabase accepts postgres, postgresql or sqlite in any casing and
// returns the name the generator uses.
func canonicalDatabase(value string) (string, error) {
	switch strings.ToLower(value) {
	case "postgres", "postgresql":
		return "postgres", nil
	case "sqlite":
		return "sqlite", nil
	case "mysql":
		return "", fmt.Errorf("--database mysql: Layrgo %s was the last release with MySQL; use postgres or sqlite", fullstack.LastRelease)
	}
	return "", fmt.Errorf("invalid database %q (allowed: postgres, sqlite)", value)
}

// applyAppFlags validates --app or --frontend and sets them on cfg.
func applyAppFlags(cfg *scaffold.Config) error {
	if len(flagApps) > 0 {
		if flagChanged("frontend") {
			return fmt.Errorf("--app and --frontend can't be used together; --app web=website:vite makes what --frontend vite does")
		}
		apps, err := parseApps(flagApps)
		if err != nil {
			return err
		}
		setApps(cfg, apps)
		return nil
	}
	frontend := flagFrontend
	if frontend == "" {
		frontend = "none"
	}
	v, err := canonicalChoice("frontend", frontend, project.Frontends)
	if err != nil {
		return err
	}
	if err := project.CheckAvailable("frontend", v); err != nil {
		return err
	}
	cfg.Frontend = v
	return nil
}

// applySDDFlags validates the SDD flags and sets them on cfg.
func applySDDFlags(cfg *scaffold.Config) error {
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

	var database string
	if err := ask(&survey.Select{
		Message: "Choose your database:",
		Options: Databases,
		Help:    "SQLite needs nothing installed. PostgreSQL runs in Docker (make db).",
	}, &database); err != nil {
		return cfg, cancelErr(err)
	}
	if cfg.Database, err = canonicalDatabase(database); err != nil {
		return cfg, err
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
	{"Next.js, for pages found in search", "nextjs"},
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
			Help:    "Both frontends are generated against the same API contract as the backend. React + Vite makes an app that runs in the browser. Next.js renders pages on a server, so they arrive with their content: pick it when pages need to be found in search or show before JavaScript runs.",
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
