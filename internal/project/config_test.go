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
		Backend:    Backend{Architecture: "modular-monolith", Framework: "stdlib", Database: "postgres", ORM: "none"},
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
		func(c *Config) { c.Backend.Database = "sqlite" },
		func(c *Config) { c.Frontend = Frontend{Framework: "vite", Kind: KindDashboard} },
		func(c *Config) { c.Name = "my-api.v2"; c.Agents = []string{} },
		func(c *Config) { c.Name = "yes" },                                           // a YAML boolean if unquoted
		func(c *Config) { c.Allow = []string{"*.md", "docs/**", "[ab]/c d", "yes"} }, // * and yes need quoting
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
		"  architecture: modular-monolith",
		"# modular-monolith | microservices",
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
		status string
	}{
		{func(c *Config) { c.Repository = "separate" }, "deferred"},
		{func(c *Config) { c.Backend.Architecture = "microservices" }, "deferred"},
	} {
		c := sampleConfig()
		tc.mutate(&c)
		err := c.Validate()
		if !errors.Is(err, ErrNotAvailable) || !strings.Contains(err.Error(), tc.status) {
			t.Errorf("%+v: err = %v, want not available, saying %s", c, err, tc.status)
		}
	}

	for _, fe := range []string{"vite", "none"} {
		c := sampleConfig()
		c.Frontend.Framework = fe
		if err := c.Validate(); err != nil {
			t.Errorf("frontend %s: %v", fe, err)
		}
	}
}

// A project made with a choice this Layrgo dropped is refused, pointing to
// the release that still supports it.
func TestConfigValidateRetired(t *testing.T) {
	for name, mutate := range map[string]func(*Config){
		"layered": func(c *Config) { c.Backend.Architecture = "layered" },
		"gin":     func(c *Config) { c.Backend.Framework = "gin" },
		"mysql":   func(c *Config) { c.Backend.Database = "mysql" },
		"gorm":    func(c *Config) { c.Backend.ORM = "gorm" },
	} {
		c := sampleConfig()
		mutate(&c)
		if err := c.Validate(); !errors.Is(err, ErrRetired) || !strings.Contains(err.Error(), LastRelease) {
			t.Errorf("%s: err = %v, want ErrRetired naming %s", name, err, LastRelease)
		}
	}
}

func TestLoadStackPrefersLayrgoYAML(t *testing.T) {
	root := t.TempDir()
	cfg := sampleConfig()
	cfg.Backend.Database = "sqlite"
	if err := os.WriteFile(filepath.Join(root, ConfigFile), []byte(cfg.Marshal()), 0o644); err != nil {
		t.Fatal(err)
	}
	// A stale .layrgo.json must lose to layrgo.yaml.
	if err := os.WriteFile(filepath.Join(root, StackFile), []byte(NewStack("stdlib", "postgres", "none").Marshal()), 0o644); err != nil {
		t.Fatal(err)
	}

	stack, err := LoadStack(root)
	if err != nil {
		t.Fatal(err)
	}
	if stack != NewStack("stdlib", "sqlite", "none") {
		t.Errorf("LoadStack = %+v; want stdlib/sqlite/none from layrgo.yaml", stack)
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
	//   architecture: modular-monolith # modular-monolith | microservices
	//   framework: stdlib
	//   database: postgres
	//   orm: none
	// sdd:
	//   enabled: true
	//   mode: standard                 # standard | guided
	// agents: [codex, claude, cursor]  # codex | claude | cursor
}

func adoptedConfig() Config {
	return Config{
		Version: 1, Name: "app", Adopted: true,
		SDD:    SDD{Enabled: true, Mode: "standard"},
		Agents: []string{"claude"},
		Checks: []Check{{Name: "test", Run: `go test ./... && echo "a: b" # c`}, {Name: "lint", Run: "yes"}},
	}
}

func TestAdoptedConfig(t *testing.T) {
	want := adoptedConfig()
	root := t.TempDir()
	write := func(c Config) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, ConfigFile), []byte(c.Marshal()), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(want)
	if got, ok, err := LoadConfig(root); err != nil || !ok || !reflect.DeepEqual(got, want) {
		t.Errorf("round trip\n got %+v, %v, %v\nwant %+v", got, ok, err, want)
	}
	if _, err := LoadStack(root); !errors.Is(err, ErrAdopted) {
		t.Errorf("LoadStack: err = %v, want ErrAdopted", err)
	}

	for wantErr, mutate := range map[string]func(*Config){
		"checks is empty":                     func(c *Config) { c.Checks = nil },
		"listed twice":                        func(c *Config) { c.Checks[1].Name = "test" },
		"no command":                          func(c *Config) { c.Checks[0].Run = " " },
		"guided":                              func(c *Config) { c.SDD.Mode = "guided" },
		"upgrade Layrgo":                      func(c *Config) { c.Version = 3 },
		"empty entry":                         func(c *Config) { c.Allow = []string{"docs/**", " "} },
		`"/docs/**" is absolute`:              func(c *Config) { c.Allow = []string{"/docs/**"} },
		`":(top)docs" starts with ":"`:        func(c *Config) { c.Allow = []string{":(top)docs"} },
		`"docs/../src/**" has a ".." segment`: func(c *Config) { c.Allow = []string{"docs/../src/**"} },
		`"../x" has a ".." segment`:           func(c *Config) { c.Allow = []string{"../x"} },
	} {
		c := adoptedConfig()
		mutate(&c)
		write(c)
		if _, _, err := LoadConfig(root); err == nil || !strings.Contains(err.Error(), wantErr) {
			t.Errorf("err = %v, want %q", err, wantErr)
		}
	}
}

func TestConfigUntracked(t *testing.T) {
	root := t.TempDir()
	for _, v := range []string{"", UntrackedCheckout, UntrackedIgnore} {
		c := adoptedConfig()
		c.Untracked = v
		if err := os.WriteFile(filepath.Join(root, ConfigFile), []byte(c.Marshal()), 0o644); err != nil {
			t.Fatal(err)
		}
		got, _, err := LoadConfig(root)
		if err != nil || got.Untracked != v {
			t.Errorf("%q: got %q, %v", v, got.Untracked, err)
		}
		if strings.Contains(c.Marshal(), "untracked:") != (v != "") {
			t.Errorf("%q:\n%s", v, c.Marshal())
		}
	}
	c := adoptedConfig()
	c.Untracked = "sometimes"
	if err := os.WriteFile(filepath.Join(root, ConfigFile), []byte(c.Marshal()), 0o644); err != nil {
		t.Fatal(err)
	}
	if _, _, err := LoadConfig(root); err == nil || !strings.Contains(err.Error(), `"sometimes"`) {
		t.Errorf("err = %v", err)
	}
}

func TestConfigApproval(t *testing.T) {
	root := t.TempDir()
	for _, v := range []string{"", ApprovalReview, "sometimes"} {
		c := adoptedConfig()
		c.Approval = v
		if err := os.WriteFile(filepath.Join(root, ConfigFile), []byte(c.Marshal()), 0o644); err != nil {
			t.Fatal(err)
		}
		got, _, err := LoadConfig(root)
		if v == "sometimes" {
			if err == nil || !strings.Contains(err.Error(), `"sometimes"`) {
				t.Errorf("err = %v", err)
			}
			continue
		}
		if err != nil || got.Approval != v {
			t.Errorf("%q: got %q, %v", v, got.Approval, err)
		}
		if strings.Contains(c.Marshal(), "approval:") != (v != "") {
			t.Errorf("%q:\n%s", v, c.Marshal())
		}
	}
}

// The allow list is checked whatever kind of project the file is for, kept
// when the file is written again, and left out when there is none.
func TestConfigAllow(t *testing.T) {
	root := t.TempDir()
	load := func(c Config) (Config, error) {
		t.Helper()
		if err := os.WriteFile(filepath.Join(root, ConfigFile), []byte(c.Marshal()), 0o644); err != nil {
			t.Fatal(err)
		}
		got, _, err := LoadConfig(root)
		return got, err
	}
	tracked := sampleConfig()
	tracked.SDD.Workflow = WorkflowTracked
	tracked.Checks = []Check{{Name: "test", Run: "make test"}}
	for name, c := range map[string]Config{"generated": sampleConfig(), "tracked": tracked, "adopted": adoptedConfig()} {
		if strings.Contains(c.Marshal(), "allow") {
			t.Errorf("%s: no list, but the file mentions allow:\n%s", name, c.Marshal())
		}
		c.Allow = []string{"docs/**", "**/*.md"}
		got, err := load(c)
		if err != nil || !reflect.DeepEqual(got.Allow, c.Allow) {
			t.Errorf("%s: allow = %q, %v", name, got.Allow, err)
		}
		if again := got.Marshal(); again != c.Marshal() {
			t.Errorf("%s: written again differently:\n%s\nwant\n%s", name, again, c.Marshal())
		}
		c.Allow = []string{"/abs"}
		if _, err := load(c); err == nil || !strings.Contains(err.Error(), `"/abs"`) {
			t.Errorf("%s: a bad entry gave %v", name, err)
		}
	}
}

func TestFrontendKind(t *testing.T) {
	if strings.Contains(sampleConfig().Marshal(), "kind") {
		t.Error("a project without a dashboard says a kind")
	}
	for _, tc := range []struct {
		frontend Frontend
		want     string
	}{
		{Frontend{Framework: "vite", Kind: "dashboard"}, ""},
		{Frontend{Framework: "nextjs", Kind: "website"}, ""},
		{Frontend{Framework: "vite", Kind: "shop"}, `unsupported frontend.kind "shop"`},
		{Frontend{Framework: "none", Kind: "dashboard"}, "has no frontend"},
	} {
		c := sampleConfig()
		c.Frontend = tc.frontend
		err := c.Validate()
		if tc.want == "" && err != nil || tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)) {
			t.Errorf("%+v: err = %v, want %q", tc.frontend, err, tc.want)
		}
	}
}
