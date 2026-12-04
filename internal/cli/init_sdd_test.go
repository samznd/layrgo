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
		set   func()
		phase string
	}{
		{func() { flagFrontend = "vite" }, "Phase 2"},
		{func() { flagFrontend = "NextJS" }, "Phase 3"},
		{func() { flagRepo = "separate" }, "Phase 3"},
		{func() { flagArchitecture = "modular-monolith" }, "Phase 2"},
		{func() { flagArchitecture = "Microservices" }, "Phase 5"},
		{func() { flagArchitecture = "microservices"; flagSDD = false }, "Phase 5"},
	} {
		baseFlags(t)
		tc.set()
		_, err := configFromFlags("myapi")
		if !errors.Is(err, project.ErrNotAvailable) || !strings.Contains(err.Error(), tc.phase) {
			t.Errorf("err = %v, want not available naming %s", err, tc.phase)
		}
	}

	baseFlags(t)
	flagArchitecture = "hexagonal"
	if _, err := configFromFlags("myapi"); err == nil || errors.Is(err, project.ErrNotAvailable) {
		t.Errorf("unknown architecture: err = %v, want an invalid-value error", err)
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
		"shop", "Gin", "Postgres", false, // today's questions
		"Microservices (coming in Phase 5)", // not shipped: asked again
		"Modular monolith (coming in Phase 2)",
		"Layered (recommended)",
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
	if n := strings.Count(strings.Join(*asked, "\n"), "Choose the backend architecture:"); n != 3 {
		t.Errorf("architecture asked %d times, want 3 (two unshipped picks, then layered)", n)
	}
	if !slices.Contains(*asked, "Are you a software developer?") {
		t.Errorf("questions asked: %q", *asked)
	}
}

func TestWizard_SDDOffSkipsItsQuestions(t *testing.T) {
	asked := scripted(t, "shop", "Chi", "SQLite", false, "Layered (recommended)", false)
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

func TestArchitectureChoicesNameThePhase(t *testing.T) {
	labels, values := architectureChoices()
	want := []string{"Layered (recommended)", "Modular monolith (coming in Phase 2)", "Microservices (coming in Phase 5)"}
	if !slices.Equal(labels, want) {
		t.Errorf("labels = %q, want %q", labels, want)
	}
	if values[labels[0]] != "layered" || values[labels[2]] != "microservices" {
		t.Errorf("values = %v", values)
	}
}
