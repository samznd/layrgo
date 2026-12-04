package project

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func sampleConfig() Config {
	return Config{
		Version:    1,
		Name:       "myapi",
		Frontend:   Frontend{Framework: "none"},
		Repository: "monorepo",
		Backend:    Backend{Architecture: "layered", Framework: "gin", Database: "postgres", ORM: "none"},
		SDD:        SDD{Enabled: true, Mode: "standard"},
		Agents:     []string{"codex", "claude", "cursor"},
	}
}

// Marshal writes a commented file by hand; ParseConfig must read back exactly
// what was written, for every value each choice accepts.
func TestConfigRoundTrip(t *testing.T) {
	variants := []func(*Config){
		func(*Config) {},
		func(c *Config) { c.SDD.Mode = "guided"; c.Agents = []string{"cursor"} },
		func(c *Config) {
			c.Frontend.Framework = "vite"
			c.Repository = "separate"
			c.Backend.Architecture = "microservices"
		},
		func(c *Config) {
			c.Backend.Architecture = "modular-monolith"
			c.Backend.ORM = "gorm"
			c.Backend.Database = "sqlite"
		},
		func(c *Config) { c.Name = "my-api.v2"; c.Agents = []string{} },
		func(c *Config) { c.Name = "yes" }, // a YAML boolean if unquoted
	}
	for i, mutate := range variants {
		want := sampleConfig()
		mutate(&want)
		got, err := ParseConfig([]byte(want.Marshal()))
		if err != nil {
			t.Fatalf("variant %d: %v\n%s", i, err, want.Marshal())
		}
		if len(want.Agents) == 0 {
			want.Agents = nil
		}
		if len(got.Agents) == 0 {
			got.Agents = nil
		}
		if !reflect.DeepEqual(got, want) {
			t.Errorf("variant %d: round trip\n got %+v\nwant %+v\n%s", i, got, want, want.Marshal())
		}
	}
}

func TestConfigMarshalReadsLikeTheSpec(t *testing.T) {
	out := sampleConfig().Marshal()
	for _, want := range []string{
		"version: 1\n",
		"name: myapi\n",
		"  framework: none",
		"# none | vite | nextjs",
		"repository: monorepo",
		"  architecture: layered",
		"# layered | modular-monolith | microservices",
		"  enabled: true\n",
		"  mode: standard",
		"agents: [codex, claude, cursor]",
	} {
		if !strings.Contains(out, want) {
			t.Errorf("layrgo.yaml is missing %q:\n%s", want, out)
		}
	}
}

func TestConfigValidate(t *testing.T) {
	if err := sampleConfig().Validate(); err != nil {
		t.Fatalf("shipped shape: %v", err)
	}

	unknown := sampleConfig()
	unknown.Backend.Architecture = "hexagonal"
	if err := unknown.Validate(); err == nil || errors.Is(err, ErrNotAvailable) {
		t.Errorf("unknown architecture: err = %v, want an unsupported-value error", err)
	}

	badAgent := sampleConfig()
	badAgent.Agents = []string{"claude", "copilot"}
	if err := badAgent.Validate(); err == nil || !strings.Contains(err.Error(), `agent "copilot"`) {
		t.Errorf("unknown agent: err = %v", err)
	}

	for _, tc := range []struct {
		mutate func(*Config)
		phase  string
	}{
		{func(c *Config) { c.Frontend.Framework = "vite" }, "Phase 2"},
		{func(c *Config) { c.Frontend.Framework = "nextjs" }, "Phase 3"},
		{func(c *Config) { c.Repository = "separate" }, "Phase 3"},
		{func(c *Config) { c.Backend.Architecture = "modular-monolith" }, "Phase 2"},
		{func(c *Config) { c.Backend.Architecture = "microservices" }, "Phase 5"},
	} {
		c := sampleConfig()
		tc.mutate(&c)
		err := c.Validate()
		if !errors.Is(err, ErrNotAvailable) || !strings.Contains(err.Error(), tc.phase) {
			t.Errorf("%+v: err = %v, want not-available naming %s", c, err, tc.phase)
		}
	}
}

func TestLoadStackPrefersLayrgoYAML(t *testing.T) {
	root := t.TempDir()
	cfg := sampleConfig()
	cfg.Backend.Framework = "chi"
	if err := os.WriteFile(filepath.Join(root, ConfigFile), []byte(cfg.Marshal()), 0o644); err != nil {
		t.Fatal(err)
	}
	// A stale .layrgo.json must lose to layrgo.yaml.
	if err := os.WriteFile(filepath.Join(root, StackFile), []byte(NewStack("gin", "mysql", "gorm").Marshal()), 0o644); err != nil {
		t.Fatal(err)
	}

	stack, detected, err := LoadStack(root, nil)
	if err != nil {
		t.Fatal(err)
	}
	if detected || stack.Framework != "chi" || stack.Database != "postgres" || stack.ORM != "none" {
		t.Errorf("LoadStack = %+v, detected %v; want chi/postgres/none from layrgo.yaml", stack, detected)
	}
}

func TestLoadConfigMissingIsNotAnError(t *testing.T) {
	if _, ok, err := LoadConfig(t.TempDir()); ok || err != nil {
		t.Errorf("LoadConfig on empty dir = ok %v, err %v", ok, err)
	}
}

// ExampleConfig_Marshal pins the exact layrgo.yaml an API-only project gets.
func ExampleConfig_Marshal() {
	fmt.Print(sampleConfig().Marshal())
	// Output:
	// # How this project was set up. Skills and layrgo commands read this file.
	// version: 1
	// name: myapi
	// frontend:
	//   framework: none                # none | vite | nextjs
	// repository: monorepo             # monorepo | separate
	// backend:
	//   architecture: layered          # layered | modular-monolith | microservices
	//   framework: gin
	//   database: postgres
	//   orm: none
	// sdd:
	//   enabled: true
	//   mode: standard                 # standard | guided
	// agents: [codex, claude, cursor]  # codex | claude | cursor
}
