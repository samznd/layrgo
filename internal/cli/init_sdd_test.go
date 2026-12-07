package cli

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/AlecAivazis/survey/v2"
	"github.com/samznd/layrgo/internal/project"
)

func baseFlags(t *testing.T) {
	t.Helper()
	resetInitFlags()
	t.Cleanup(resetInitFlags)
	flagFramework = "Gin"
	flagDatabase = "Postgres"
	flagNoORM = true
}

func changed(names ...string) func(string) bool {
	return func(n string) bool { return slices.Contains(names, n) }
}

func TestSDDFlags_DefaultsTurnSDDOn(t *testing.T) {
	baseFlags(t)
	cfg, err := configFromFlags("myapi")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SDD == nil || cfg.SDD.Mode != "standard" || !slices.Equal(cfg.SDD.Agents, []string{"codex", "claude", "cursor"}) {
		t.Errorf("SDD = %+v, want standard with all three agents", cfg.SDD)
	}
	if cfg.Frontend != "none" || cfg.Repository != "monorepo" || cfg.Architecture != "layered" {
		t.Errorf("shape = %q %q %q", cfg.Frontend, cfg.Repository, cfg.Architecture)
	}
}

func TestSDDFlags_Off(t *testing.T) {
	baseFlags(t)
	flagSDD = false
	flagChanged = changed("sdd")
	cfg, err := configFromFlags("myapi")
	if err != nil || cfg.SDD != nil {
		t.Fatalf("--sdd=false: SDD %+v, err %v", cfg.SDD, err)
	}

	flagSDDMode = "guided"
	flagChanged = changed("sdd", "sdd-mode")
	if _, err := configFromFlags("myapi"); err == nil || !strings.Contains(err.Error(), "only apply with spec-driven development on") {
		t.Errorf("--sdd=false with --sdd-mode: err = %v", err)
	}
}

func TestSDDFlags_ModeAndAgents(t *testing.T) {
	baseFlags(t)
	flagSDDMode = "Guided"
	flagAgents = []string{"Cursor", " claude ", "cursor"}
	flagChanged = changed("sdd-mode", "agents")
	cfg, err := configFromFlags("myapi")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SDD.Mode != "guided" || !slices.Equal(cfg.SDD.Agents, []string{"cursor", "claude"}) {
		t.Errorf("SDD = %+v, want guided with cursor, claude (canonical, deduplicated)", cfg.SDD)
	}

	flagAgents = []string{"copilot"}
	if _, err := configFromFlags("myapi"); err == nil || !strings.Contains(err.Error(), `invalid agent "copilot"`) {
		t.Errorf("unknown agent: err = %v", err)
	}

	flagAgents = []string{"claude"}
	flagSDDMode = "expert"
	if _, err := configFromFlags("myapi"); err == nil || !strings.Contains(err.Error(), `invalid sdd-mode "expert"`) {
		t.Errorf("unknown mode: err = %v", err)
	}
}

func TestSDDFlags_UnshippedShapes(t *testing.T) {
	for _, tc := range []struct {
		set    func()
		status string
	}{
		{func() { flagFrontend = "NextJS" }, "planned"},
		{func() { flagRepo = "separate" }, "deferred"},
		{func() { flagArchitecture = "Microservices" }, "deferred"},
		{func() { flagArchitecture = "modular-monolith"; flagFramework = "fiber" }, "Fiber v2"},
		{func() { flagFrontend = "vite"; flagNoORM = false; flagORM = "GORM" }, `orm "gorm"`},
		{func() { flagArchitecture = "microservices"; flagSDD = false }, "deferred"},
	} {
		baseFlags(t)
		tc.set()
		_, err := configFromFlags("myapi")
		if !errors.Is(err, project.ErrNotAvailable) || !strings.Contains(err.Error(), tc.status) {
			t.Errorf("err = %v, want not available, saying %s", err, tc.status)
		}
	}

	// A frontend with the layered layout is refused, not "not available".
	baseFlags(t)
	flagFrontend = "vite"
	flagArchitecture = "layered"
	flagChanged = changed("frontend", "architecture")
	if _, err := configFromFlags("myapi"); err == nil || errors.Is(err, project.ErrNotAvailable) ||
		!strings.Contains(err.Error(), "modular-monolith") {
		t.Errorf("vite + layered: err = %v", err)
	}

	baseFlags(t)
	flagArchitecture = "hexagonal"
	if _, err := configFromFlags("myapi"); err == nil || errors.Is(err, project.ErrNotAvailable) {
		t.Errorf("unknown architecture: err = %v, want an invalid-value error", err)
	}
}

func TestShapeFlags_PhaseTwo(t *testing.T) {
	// --frontend vite alone implies the modular monolith.
	baseFlags(t)
	flagFrontend = "Vite"
	flagChanged = changed("frontend")
	cfg, err := configFromFlags("shop")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Frontend != "vite" || cfg.Architecture != "modular-monolith" {
		t.Errorf("shape = %q %q, want vite modular-monolith", cfg.Frontend, cfg.Architecture)
	}

	// The API-only modular monolith.
	baseFlags(t)
	flagArchitecture = "modular-monolith"
	flagChanged = changed("architecture")
	cfg, err = configFromFlags("shop")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Frontend != "none" || cfg.Architecture != "modular-monolith" {
		t.Errorf("shape = %q %q, want none modular-monolith", cfg.Frontend, cfg.Architecture)
	}
}

func TestSDDFlags_NeedAProjectName(t *testing.T) {
	resetInitFlags()
	t.Cleanup(resetInitFlags)
	flagChanged = changed("sdd-mode")
	if _, err := resolveConfig(nil); err == nil || !strings.Contains(err.Error(), "project name is required") {
		t.Errorf("SDD flag without a name: err = %v", err)
	}
}

// scripted replaces ask with answers given in order, and records each
// question asked.
func scripted(t *testing.T, answers ...any) *[]string {
	t.Helper()
	asked := &[]string{}
	prev := ask
	t.Cleanup(func() { ask = prev })
	ask = func(p survey.Prompt, response interface{}, _ ...survey.AskOpt) error {
		switch q := p.(type) {
		case *survey.Input:
			*asked = append(*asked, q.Message)
		case *survey.Select:
			*asked = append(*asked, q.Message)
		case *survey.Confirm:
			*asked = append(*asked, q.Message)
		case *survey.MultiSelect:
			*asked = append(*asked, q.Message)
		}
		if len(answers) == 0 {
			return fmt.Errorf("no scripted answer for %q", (*asked)[len(*asked)-1])
		}
		a := answers[0]
		answers = answers[1:]
		switch r := response.(type) {
		case *string:
			*r = a.(string)
		case *bool:
			*r = a.(bool)
		case *[]string:
			*r = a.([]string)
		default:
			return fmt.Errorf("unexpected response type %T", response)
		}
		return nil
	}
	return asked
}

func TestWizard_UnshippedArchitectureAsksAgain(t *testing.T) {
	asked := scripted(t,
		"shop",
		"Next.js (not available yet)", // not shipped: asked again
		"None, API only",
		"Microservices (not available yet)", // not shipped: asked again
		"Layered (recommended)",
		"Gin", "Postgres", false,
		true,  // set up SDD
		false, // not a developer: guided
		[]string{"Cursor", "Claude Code"},
	)
	cfg, err := promptConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Architecture != "layered" || cfg.Frontend != "none" || cfg.Repository != "monorepo" {
		t.Errorf("shape = %q %q %q", cfg.Architecture, cfg.Frontend, cfg.Repository)
	}
	if cfg.SDD == nil || cfg.SDD.Mode != "guided" || !slices.Equal(cfg.SDD.Agents, []string{"claude", "cursor"}) {
		t.Errorf("SDD = %+v, want guided with claude, cursor", cfg.SDD)
	}
	if n := strings.Count(strings.Join(*asked, "\n"), "Choose the backend architecture:"); n != 2 {
		t.Errorf("architecture asked %d times, want 2 (an unshipped pick, then layered)", n)
	}
	if n := strings.Count(strings.Join(*asked, "\n"), "Choose the frontend:"); n != 2 {
		t.Errorf("frontend asked %d times, want 2", n)
	}
	if !slices.Contains(*asked, "Are you a software developer?") {
		t.Errorf("questions asked: %q", *asked)
	}
}

func TestWizard_SDDOffSkipsItsQuestions(t *testing.T) {
	asked := scripted(t, "shop", "None, API only", "Layered (recommended)", "Chi", "SQLite", false, false)
	cfg, err := promptConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SDD != nil {
		t.Errorf("SDD = %+v, want off", cfg.SDD)
	}
	for _, q := range *asked {
		if q == "Are you a software developer?" || q == "Which coding agents will work on this project?" {
			t.Errorf("asked %q with SDD off", q)
		}
	}
}

// Choosing React + Vite skips the architecture and ORM questions, and Fiber
// isn't offered.
func TestWizard_FullStack(t *testing.T) {
	var frameworks []string
	asked := scripted(t, "shop", "React + Vite (recommended)", "Echo", "Postgres", true, true, []string{"Claude Code"})
	prev := ask
	ask = func(p survey.Prompt, response interface{}, opts ...survey.AskOpt) error {
		if s, ok := p.(*survey.Select); ok && s.Message == "Choose your web framework:" {
			frameworks = s.Options
		}
		return prev(p, response, opts...)
	}
	cfg, err := promptConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Frontend != "vite" || cfg.Architecture != "modular-monolith" || cfg.ORM != "none" || cfg.Framework != "Echo" {
		t.Errorf("cfg = %+v", cfg)
	}
	for _, q := range *asked {
		if q == "Choose the backend architecture:" || q == "Would you like to use an ORM?" {
			t.Errorf("asked %q for a full-stack project", q)
		}
	}
	if slices.Contains(frameworks, "Fiber") || !slices.Contains(frameworks, "Echo") {
		t.Errorf("framework options = %q", frameworks)
	}
}

func TestArchitectureChoicesSayWhatIsNotAvailable(t *testing.T) {
	labels, values := architectureChoices()
	want := []string{"Layered (recommended)", "Modular monolith", "Microservices (not available yet)"}
	if !slices.Equal(labels, want) {
		t.Errorf("labels = %q, want %q", labels, want)
	}
	if values[labels[0]] != "layered" || values[labels[2]] != "microservices" {
		t.Errorf("values = %v", values)
	}
}
