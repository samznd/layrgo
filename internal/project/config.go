package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"

	"go.yaml.in/yaml/v3"
)

// ConfigFile is the file at the project root that records how a project was
// set up, for projects made with spec-driven development (SDD). Skills and
// later layrgo commands read it, so nothing has to guess. Projects made
// without SDD keep .layrgo.json (StackFile) instead.
const ConfigFile = "layrgo.yaml"

// Values each choice accepts. Not every value ships yet: see Unavailable.
var (
	Frontends     = []string{"none", "vite", "nextjs"}
	Repositories  = []string{"monorepo", "separate"}
	Architectures = []string{"modular-monolith", "microservices"}
	SDDModes      = []string{"standard", "guided"}
	Agents        = []string{"codex", "claude", "cursor"}
)

// Unavailable lists the values that are part of the config but don't generate
// a project yet, with where each one stands. Choosing one fails before
// anything is written, instead of producing a half-built project.
var Unavailable = map[string]map[string]string{
	"repository":   {"separate": "deferred, with no date"},
	"architecture": {"microservices": "deferred, with no date"},
}

// ErrNotAvailable marks a choice that Layrgo knows but doesn't ship yet.
var ErrNotAvailable = errors.New("not available yet")

// ConfigVersion is the layrgo.yaml format Layrgo writes, and AppsVersion the
// one for a project with several apps. A Layrgo that doesn't know about apps
// refuses AppsVersion, where it would otherwise ignore them.
const (
	ConfigVersion = 1
	AppsVersion   = 2
)

// Config is the content of layrgo.yaml. Values are lowercase.
//
// A repository set up with "layrgo adopt" has Adopted set and Checks filled,
// and no frontend, repository or backend: Layrgo didn't generate its code.
//
// A project with several apps lists them in Apps, and has no Frontend.
type Config struct {
	Version    int      `yaml:"version"`
	Name       string   `yaml:"name"`
	Frontend   Frontend `yaml:"frontend"`
	Apps       []App    `yaml:"apps"`
	Repository string   `yaml:"repository"`
	Backend    Backend  `yaml:"backend"`
	SDD        SDD      `yaml:"sdd"`
	Agents     []string `yaml:"agents,flow"`
	Adopted    bool     `yaml:"adopted"`
	Checks     []Check  `yaml:"checks"`
	// Untracked says where "layrgo spec verify" runs the checks when there
	// are untracked files: in a clean checkout of the commit (the default),
	// or here, counting the result anyway (UntrackedIgnore).
	Untracked string `yaml:"untracked"`
	// Allow lists globs of files a branch may change without tracked work;
	// "layrgo spec check --base" leaves them out.
	Allow []string `yaml:"allow"`
	// Approval says what counts as a person's approval: one given at a
	// terminal or in a pull request review (the default), or only a review
	// (ApprovalReview), which "layrgo spec check --base" enforces.
	Approval string `yaml:"approval"`
}

// ApprovalReview makes an approving pull request review the only approval.
const ApprovalReview = "review"

// The values of Config.Untracked.
const (
	UntrackedCheckout = "checkout"
	UntrackedIgnore   = "ignore"
)

// Check is a command that proves a change works, e.g. the project's tests.
type Check struct {
	Name string `yaml:"name"`
	Run  string `yaml:"run"`
}

var checkName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)

// Frontend is the frontend choice.
type Frontend struct {
	Framework string `yaml:"framework"`
	// Kind is KindDashboard for a dashboard. A website leaves it out, as every
	// project did before there were dashboards.
	Kind string `yaml:"kind,omitempty"`
}

// Backend is the backend's shape and stack.
type Backend struct {
	Architecture string `yaml:"architecture"`
	Framework    string `yaml:"framework"`
	Database     string `yaml:"database"`
	ORM          string `yaml:"orm"`
}

// SDD is the spec-driven development setting.
type SDD struct {
	Enabled bool   `yaml:"enabled"`
	Mode    string `yaml:"mode"`
	// Workflow is WorkflowTracked once "layrgo update workflow" has moved the
	// project to the workflow that "layrgo spec" keeps. Empty: the older one,
	// where each spec.md holds its status.
	Workflow string `yaml:"workflow,omitempty"`
}

// WorkflowTracked is SDD.Workflow for a project whose work "layrgo spec" keeps.
const WorkflowTracked = "tracked"

// Tracked reports whether "layrgo spec" keeps this project's work: it was set
// up with "layrgo adopt", or upgraded with "layrgo update workflow".
func (c Config) Tracked() bool {
	return c.Adopted || c.SDD.Workflow == WorkflowTracked
}

// Stack returns the backend stack in the form .layrgo.json uses.
func (c Config) Stack() Stack {
	return NewStack(c.Backend.Framework, c.Backend.Database, c.Backend.ORM)
}

// HasAgent reports whether agent is one of the project's agent targets.
func (c Config) HasAgent(agent string) bool {
	return slices.Contains(c.Agents, agent)
}

// Validate reports values Layrgo does not know, then values it knows but does
// not ship yet (wrapping ErrNotAvailable).
func (c Config) Validate() error {
	if c.Adopted {
		return c.validateAdopted()
	}
	if err := c.checkRetired(); err != nil {
		return err
	}
	var bad []string
	check := func(name, value string, allowed []string) {
		if !slices.Contains(allowed, value) {
			bad = append(bad, fmt.Sprintf("%s %q (allowed: %s)", name, value, strings.Join(allowed, ", ")))
		}
	}
	if len(c.Apps) == 0 {
		check("frontend.framework", c.Frontend.Framework, Frontends)
	}
	check("repository", c.Repository, Repositories)
	check("backend.architecture", c.Backend.Architecture, Architectures)
	check("sdd.mode", c.SDD.Mode, SDDModes)
	for _, a := range c.Agents {
		check("agent", a, Agents)
	}
	if err := c.Stack().Validate(); err != nil {
		bad = append(bad, err.Error())
	}
	if c.SDD.Workflow != "" && c.SDD.Workflow != WorkflowTracked {
		bad = append(bad, fmt.Sprintf("sdd.workflow %q (allowed: %s, or leave it out)", c.SDD.Workflow, WorkflowTracked))
	}
	if len(bad) > 0 {
		return fmt.Errorf("unsupported %s", strings.Join(bad, "; "))
	}

	if err := c.validateFrontend(); err != nil {
		return err
	}
	if err := CheckAvailable("frontend", c.Frontend.Framework); err != nil {
		return err
	}
	if err := CheckAvailable("repository", c.Repository); err != nil {
		return err
	}
	if err := CheckAvailable("architecture", c.Backend.Architecture); err != nil {
		return err
	}
	if c.Tracked() {
		if err := validateChecks(c.Checks); err != nil {
			return err
		}
	}
	return nil
}

// HasFrontend reports whether the project has a frontend, one or several.
func (c Config) HasFrontend() bool {
	f := c.Frontend.Framework
	return len(c.Apps) > 0 || f != "" && f != "none"
}

// validateFrontend checks the frontend's kind, or the list of apps, and that
// there's only one of the two.
func (c Config) validateFrontend() error {
	kind := c.Frontend.Kind
	if kind != "" && !slices.Contains(Kinds, kind) {
		return fmt.Errorf("unsupported frontend.kind %q (allowed: %s)", kind, strings.Join(Kinds, ", "))
	}
	if kind != "" && !c.HasFrontend() {
		return fmt.Errorf("frontend.kind is %q, and the project has no frontend", kind)
	}
	if len(c.Apps) == 0 {
		return nil
	}
	if kind != "" {
		return fmt.Errorf("frontend.kind is %q and apps lists %d apps; keep one of the two", kind, len(c.Apps))
	}
	if f := c.Frontend.Framework; f != "" {
		return fmt.Errorf("frontend.framework is %q and apps lists %d apps; keep one of the two", f, len(c.Apps))
	}
	if c.Version != AppsVersion {
		return fmt.Errorf("version is %d, and a project with apps has version %d", c.Version, AppsVersion)
	}
	return ValidateApps(c.Apps)
}

// checkRetired refuses a project made with a choice this Layrgo no longer
// supports, saying which release to use for it.
func (c Config) checkRetired() error {
	if c.Backend.Architecture == "layered" {
		return fmt.Errorf("this project uses the layered layout, which %w", ErrRetired)
	}
	return c.Stack().Validate()
}

// validateAdopted checks the config of a repository set up with "layrgo
// adopt".
func (c Config) validateAdopted() error {
	if c.SDD.Mode == "guided" {
		return fmt.Errorf(`sdd.mode "guided" is %w in an adopted repository. Use "standard"`, ErrNotAvailable)
	}
	if !slices.Contains(SDDModes, c.SDD.Mode) {
		return fmt.Errorf(`unsupported sdd.mode %q (allowed: standard)`, c.SDD.Mode)
	}
	for _, a := range c.Agents {
		if !slices.Contains(Agents, a) {
			return fmt.Errorf("unsupported agent %q (allowed: %s)", a, strings.Join(Agents, ", "))
		}
	}
	return validateChecks(c.Checks)
}

// validateChecks checks the commands that "layrgo spec verify" runs.
func validateChecks(checks []Check) error {
	if len(checks) == 0 {
		return errors.New("checks is empty; list at least one command that proves a change works")
	}
	seen := map[string]bool{}
	for _, check := range checks {
		switch {
		case !checkName.MatchString(check.Name):
			return fmt.Errorf("check name %q must be lowercase letters, digits and single hyphens", check.Name)
		case seen[check.Name]:
			return fmt.Errorf("check %q is listed twice", check.Name)
		case strings.TrimSpace(check.Run) == "":
			return fmt.Errorf("check %q has no command to run", check.Name)
		}
		seen[check.Name] = true
	}
	return nil
}

// Check returns the named check.
func (c Config) Check(name string) (Check, bool) {
	i := slices.IndexFunc(c.Checks, func(k Check) bool { return k.Name == name })
	if i < 0 {
		return Check{}, false
	}
	return c.Checks[i], true
}

// CheckAvailable returns an error wrapping ErrNotAvailable when value is a
// known but unshipped choice for the named option.
func CheckAvailable(option, value string) error {
	status, ok := Unavailable[option][value]
	if !ok {
		return nil
	}
	return fmt.Errorf("%s %q is %w: it is %s. %s",
		option, value, ErrNotAvailable, status, availableHint(option))
}

func availableHint(option string) string {
	switch option {
	case "repository":
		return `Use "monorepo" for now.`
	case "architecture":
		return `Use "modular-monolith" for now.`
	}
	return ""
}

// Marshal renders layrgo.yaml, with a comment listing each choice's values.
// ParseConfig reads it back; the two are kept in step by a round-trip test.
func (c Config) Marshal() string {
	if c.Adopted {
		return c.marshalAdopted()
	}
	var b strings.Builder
	// line writes "text" and, if given, a comment aligned with the others.
	line := func(text string, choices []string) {
		if choices == nil {
			b.WriteString(text + "\n")
			return
		}
		fmt.Fprintf(&b, "%-32s # %s\n", text, strings.Join(choices, " | "))
	}
	line("# How this project was set up. Skills and layrgo commands read this file.", nil)
	line(fmt.Sprintf("version: %d", c.Version), nil)
	line("name: "+yamlScalar(c.Name), nil)
	if len(c.Apps) > 0 {
		line("apps:", []string{"each one's folder is apps/<name>"})
		for _, a := range c.Apps {
			line("  - name: "+yamlScalar(a.Name), nil)
			line("    kind: "+a.Kind, Kinds)
			line("    framework: "+a.Framework, AppFrameworks)
		}
	} else {
		line("frontend:", nil)
		line("  framework: "+c.Frontend.Framework, Frontends)
		if c.Frontend.Kind != "" {
			line("  kind: "+c.Frontend.Kind, Kinds)
		}
	}
	line("repository: "+c.Repository, Repositories)
	line("backend:", nil)
	line("  architecture: "+c.Backend.Architecture, Architectures)
	line("  framework: "+c.Backend.Framework, nil)
	line("  database: "+c.Backend.Database, nil)
	line("  orm: "+c.Backend.ORM, nil)
	line("sdd:", nil)
	line(fmt.Sprintf("  enabled: %t", c.SDD.Enabled), nil)
	line("  mode: "+c.SDD.Mode, SDDModes)
	if c.SDD.Workflow != "" {
		line("  workflow: "+c.SDD.Workflow, []string{"\"layrgo spec\" keeps each feature's state"})
	}
	line("agents: ["+strings.Join(c.Agents, ", ")+"]", Agents)
	writeChecks(&b, c.Checks)
	writeUntracked(&b, c.Untracked)
	writeAllow(&b, c.Allow)
	writeApproval(&b, c.Approval)
	return b.String()
}

func (c Config) marshalAdopted() string {
	var b strings.Builder
	b.WriteString("# How Layrgo works in this repository. Skills and layrgo commands read this file.\n")
	fmt.Fprintf(&b, "version: %d\n", c.Version)
	b.WriteString("name: " + yamlScalar(c.Name) + "\n")
	b.WriteString("adopted: true # an existing repository, set up with layrgo adopt\n")
	fmt.Fprintf(&b, "sdd:\n  enabled: %t\n  mode: %s\n", c.SDD.Enabled, c.SDD.Mode)
	b.WriteString("agents: [" + strings.Join(c.Agents, ", ") + "]\n")
	writeChecks(&b, c.Checks)
	writeUntracked(&b, c.Untracked)
	writeAllow(&b, c.Allow)
	writeApproval(&b, c.Approval)
	return b.String()
}

func writeAllow(b *strings.Builder, globs []string) {
	if len(globs) == 0 {
		return
	}
	b.WriteString("# Files a branch may change without tracked work (\"layrgo spec check --base\").\nallow:\n")
	for _, g := range globs {
		fmt.Fprintf(b, "  - %s\n", yamlScalar(g))
	}
}

func writeApproval(b *strings.Builder, v string) {
	if v == "" {
		return
	}
	b.WriteString("# Approvals count only from pull request reviews (review).\n")
	fmt.Fprintf(b, "approval: %s\n", v)
}

func writeUntracked(b *strings.Builder, v string) {
	if v == "" {
		return
	}
	b.WriteString("# With untracked files around, \"layrgo spec verify\" runs the checks in a clean\n# checkout of the commit (checkout), or here, counting the result anyway (ignore).\n")
	fmt.Fprintf(b, "untracked: %s\n", v)
}

func writeChecks(b *strings.Builder, checks []Check) {
	if len(checks) == 0 {
		return
	}
	b.WriteString("# The commands \"layrgo done\" runs, from this folder.\nchecks:\n")
	for _, check := range checks {
		fmt.Fprintf(b, "  - name: %s\n    run: %s\n", yamlScalar(check.Name), yamlScalar(check.Run))
	}
}

// yamlScalar quotes s when YAML would otherwise read it as something else.
func yamlScalar(s string) string {
	out, err := yaml.Marshal(s)
	if err != nil {
		return fmt.Sprintf("%q", s)
	}
	return strings.TrimSpace(string(out))
}

// ParseConfig reads layrgo.yaml content and normalizes its values.
func ParseConfig(b []byte) (Config, error) {
	var c Config
	if err := yaml.Unmarshal(b, &c); err != nil {
		return Config{}, fmt.Errorf("%s: %w", ConfigFile, err)
	}
	lower := func(s *string) { *s = strings.ToLower(strings.TrimSpace(*s)) }
	lower(&c.Frontend.Framework)
	lower(&c.Frontend.Kind)
	for i := range c.Apps {
		lower(&c.Apps[i].Kind)
		lower(&c.Apps[i].Framework)
	}
	lower(&c.Repository)
	lower(&c.Backend.Architecture)
	lower(&c.Backend.Framework)
	lower(&c.Backend.Database)
	lower(&c.Backend.ORM)
	lower(&c.SDD.Mode)
	lower(&c.SDD.Workflow)
	lower(&c.Untracked)
	lower(&c.Approval)
	if c.Backend.ORM == "" && !c.Adopted {
		c.Backend.ORM = "none"
	}
	for i := range c.Agents {
		lower(&c.Agents[i])
	}
	return c, nil
}

// LoadConfig reads layrgo.yaml from root. ok is false when the file doesn't
// exist, which is normal for projects made without SDD.
func LoadConfig(root string) (c Config, ok bool, err error) {
	b, err := os.ReadFile(filepath.Join(root, ConfigFile))
	if errors.Is(err, os.ErrNotExist) {
		return Config{}, false, nil
	}
	if err != nil {
		return Config{}, false, fmt.Errorf("read %s: %w", ConfigFile, err)
	}
	c, err = ParseConfig(b)
	if err != nil {
		return Config{}, false, err
	}
	if c.Version > AppsVersion {
		return Config{}, false, fmt.Errorf("%s has version %d, and this Layrgo reads up to version %d; upgrade Layrgo", ConfigFile, c.Version, AppsVersion)
	}
	switch {
	case c.Adopted:
		err = c.Validate()
	case c.Tracked():
		if err = c.Stack().Validate(); err == nil {
			err = validateChecks(c.Checks)
		}
	default:
		err = c.Stack().Validate()
	}
	if err == nil && c.Untracked != "" && c.Untracked != UntrackedCheckout && c.Untracked != UntrackedIgnore {
		err = fmt.Errorf("unsupported untracked %q (allowed: %s, %s)", c.Untracked, UntrackedCheckout, UntrackedIgnore)
	}
	if err == nil && c.Approval != "" && c.Approval != ApprovalReview {
		err = fmt.Errorf("unsupported approval %q (allowed: %s, or leave it out)", c.Approval, ApprovalReview)
	}
	if err == nil {
		err = c.validateFrontend()
	}
	if err == nil {
		err = validateAllow(c.Allow)
	}
	if err != nil {
		return Config{}, false, fmt.Errorf("%s: %w", ConfigFile, err)
	}
	return c, true, nil
}

// validateAllow checks the globs under allow. Each is a path from the
// repository root that git reads as a glob pathspec, so a leading ":" (pathspec
// magic), an absolute path or a ".." segment could exclude something else.
func validateAllow(globs []string) error {
	for _, g := range globs {
		switch {
		case strings.TrimSpace(g) == "":
			return errors.New("allow has an empty entry")
		case strings.HasPrefix(g, "/"):
			return fmt.Errorf("allow entry %q is absolute; write it from the repository root, without the leading /", g)
		case strings.HasPrefix(g, ":"):
			return fmt.Errorf("allow entry %q starts with \":\", which git reads as pathspec magic; use a plain glob", g)
		case slices.Contains(strings.Split(g, "/"), ".."):
			return fmt.Errorf("allow entry %q has a \"..\" segment; write it from the repository root", g)
		}
	}
	return nil
}
