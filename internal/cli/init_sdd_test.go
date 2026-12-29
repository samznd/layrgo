package cli

import (
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/AlecAivazis/survey/v2"
	"github.com/samznd/layrgo/v2/internal/project"
)

func baseFlags(t *testing.T) {
	t.Helper()
	resetInitFlags()
	t.Cleanup(resetInitFlags)
	flagDatabase = "Postgres"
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
	if cfg.Frontend != "none" {
		t.Errorf("frontend = %q, want none", cfg.Frontend)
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

func TestSDDFlags_Frontend(t *testing.T) {
	baseFlags(t)
	flagFrontend = "NextJS"
	flagChanged = changed("frontend")
	if cfg, err := configFromFlags("myapi"); err != nil || cfg.Frontend != "nextjs" {
		t.Errorf("--frontend NextJS: cfg %+v, err %v", cfg, err)
	}

	baseFlags(t)
	flagFrontend = "Vite"
	flagChanged = changed("frontend")
	cfg, err := configFromFlags("shop")
	if err != nil || cfg.Frontend != "vite" {
		t.Errorf("--frontend Vite: cfg %+v, err %v", cfg, err)
	}

	baseFlags(t)
	flagFrontend = "angular"
	if _, err := configFromFlags("myapi"); err == nil || errors.Is(err, project.ErrNotAvailable) {
		t.Errorf("unknown frontend: err = %v, want an invalid-value error", err)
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

// A developer is asked for each choice, in this order.
func TestWizard_Developer(t *testing.T) {
	asked := scripted(t,
		"shop",
		true, // a developer
		appsWebsite,
		frameworkChoices["website"][0].label,
		"PostgreSQL",
		true, // set up SDD
		[]string{"Cursor", "Claude Code"},
	)
	cfg, err := promptConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.Frontend != "nextjs" || cfg.Database != "postgres" || cfg.ProjectPath != "shop" {
		t.Errorf("cfg = %+v", cfg)
	}
	if cfg.SDD == nil || cfg.SDD.Mode != "standard" || !slices.Equal(cfg.SDD.Agents, []string{"claude", "cursor"}) {
		t.Errorf("SDD = %+v, want standard with claude, cursor", cfg.SDD)
	}
	want := []string{
		"What is your project name?",
		"Are you a software developer?",
		"Which apps will this project have, besides the API?",
		"Framework for the website:",
		"Choose your database:",
		"Set up spec-driven development?",
		"Which coding agents will work on this project?",
	}
	if !slices.Equal(*asked, want) {
		t.Errorf("asked %q, want %q", *asked, want)
	}
}

func TestWizard_SDDOffSkipsItsQuestions(t *testing.T) {
	asked := scripted(t, "shop", true, appsWebsite, "React + Vite", "SQLite", false)
	cfg, err := promptConfig()
	if err != nil {
		t.Fatal(err)
	}
	if cfg.SDD != nil || cfg.Frontend != "vite" || cfg.Database != "sqlite" {
		t.Errorf("cfg = %+v, SDD %+v", cfg, cfg.SDD)
	}
	for _, q := range *asked {
		if q == "Which coding agents will work on this project?" {
			t.Errorf("asked %q with SDD off", q)
		}
	}
}
