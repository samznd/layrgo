package cli

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestConfigFromFlags_RequiresDatabase(t *testing.T) {
	resetInitFlags()
	t.Cleanup(resetInitFlags)

	_, err := configFromFlags("myapp")
	if err == nil || !strings.Contains(err.Error(), "--database is required") {
		t.Fatalf("expected required flag error, got %v", err)
	}
}

func TestConfigFromFlags_Valid(t *testing.T) {
	resetInitFlags()
	t.Cleanup(resetInitFlags)

	flagDatabase = "Postgres"

	cfg, err := configFromFlags("myapi")
	if err != nil {
		t.Fatal(err)
	}
	if cfg.ProjectName != "myapi" || cfg.Database != "postgres" || cfg.Frontend != "none" {
		t.Fatalf("unexpected cfg: %+v", cfg)
	}
}

func TestCanonicalDatabase(t *testing.T) {
	for in, want := range map[string]string{"postgres": "postgres", "PostgreSQL": "postgres", "SQLite": "sqlite"} {
		if got, err := canonicalDatabase(in); err != nil || got != want {
			t.Errorf("canonicalDatabase(%q) = %q, %v; want %q", in, got, err, want)
		}
	}
	if _, err := canonicalDatabase("MySQL"); err == nil || !strings.Contains(err.Error(), "v1.9.0") {
		t.Errorf("mysql: err = %v, want a pointer to v1.9.0", err)
	}
	if _, err := canonicalDatabase("mongodb"); err == nil || !strings.Contains(err.Error(), "invalid database") {
		t.Errorf("mongodb: err = %v", err)
	}
}

// The choices earlier releases offered get a clear answer, and the values
// that name what init makes anyway still work.
func TestRetiredFlags(t *testing.T) {
	for _, tc := range []struct {
		set  func()
		want string // "" means accepted
	}{
		{func() { flagFramework = "gin" }, "v1.9.0"},
		{func() { flagFramework = "stdlib" }, ""},
		{func() { flagORM = "GORM" }, "database/sql"},
		{func() { flagORM = "none"; flagNoORM = true }, ""},
		{func() { flagArchitecture = "layered" }, "v1.9.0"},
		{func() { flagArchitecture = "modular-monolith" }, ""},
		{func() { flagRepo = "separate" }, "not available yet"},
	} {
		resetInitFlags()
		flagDatabase = "sqlite"
		tc.set()
		_, err := resolveConfig([]string{"shop"})
		switch {
		case tc.want == "" && err != nil:
			t.Errorf("err = %v, want accepted", err)
		case tc.want != "" && (err == nil || !strings.Contains(err.Error(), tc.want)):
			t.Errorf("err = %v, want it to say %q", err, tc.want)
		}
	}
	resetInitFlags()
	for _, name := range []string{"framework", "orm", "no-orm", "architecture", "repo"} {
		if f := InitCmd.Flags().Lookup(name); f == nil || !f.Hidden {
			t.Errorf("--%s should be registered and hidden", name)
		}
	}
}

func TestCanonicalChoice_Invalid(t *testing.T) {
	_, err := canonicalChoice("framework", "beego", []string{"Gin", "Echo"})
	if err == nil || !strings.Contains(err.Error(), "invalid framework") {
		t.Fatalf("expected invalid framework error, got %v", err)
	}
}

func TestCanonicalChoice_NormalizesCase(t *testing.T) {
	got, err := canonicalChoice("frontend", "Vite", []string{"none", "vite"})
	if err != nil {
		t.Fatal(err)
	}
	if got != "vite" {
		t.Fatalf("expected canonical %q, got %q", "vite", got)
	}
}

// resetInitFlags restores every init flag to the default a user gets.
func resetInitFlags() {
	flagFramework = ""
	flagDatabase = ""
	flagORM = ""
	flagNoORM = false
	flagSDD = true
	flagSDDMode = "standard"
	flagAgents = []string{"codex", "claude", "cursor"}
	flagFrontend = "none"
	flagApps = nil
	flagRepo = ""
	flagArchitecture = ""
	flagChanged = func(string) bool { return false }
}

func TestValidateProjectName(t *testing.T) {
	valid := []string{"myapi", "my-api", "my_api", "api2", "my.api"}
	for _, name := range valid {
		if err := validateProjectName(name); err != nil {
			t.Errorf("validateProjectName(%q) = %v, want nil", name, err)
		}
	}

	invalid := []string{"", "   ", "my app", "../escaped", "a/b", `a\b`, "..", ".", "/abs", "wat?"}
	for _, name := range invalid {
		if err := validateProjectName(name); err == nil {
			t.Errorf("validateProjectName(%q) = nil, want error", name)
		}
	}
}

func TestConfigFromFlags_RejectsTraversal(t *testing.T) {
	resetInitFlags()
	t.Cleanup(resetInitFlags)

	flagDatabase = "Postgres"

	if _, err := configFromFlags("../escaped"); err == nil {
		t.Fatal("expected error for name containing path separators")
	}
}

func TestEnsureTargetDir(t *testing.T) {
	t.Run("missing dir is fine", func(t *testing.T) {
		if err := ensureTargetDir(filepath.Join(t.TempDir(), "nope"), false); err != nil {
			t.Fatalf("expected nil for missing dir, got %v", err)
		}
	})

	t.Run("empty dir is fine", func(t *testing.T) {
		if err := ensureTargetDir(t.TempDir(), false); err != nil {
			t.Fatalf("expected nil for empty dir, got %v", err)
		}
	})

	t.Run("non-empty dir is refused", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		err := ensureTargetDir(dir, false)
		if err == nil || !strings.Contains(err.Error(), "not empty") {
			t.Fatalf("expected not-empty error, got %v", err)
		}
	})

	t.Run("force overrides", func(t *testing.T) {
		dir := t.TempDir()
		if err := os.WriteFile(filepath.Join(dir, "go.mod"), []byte("module x\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		if err := ensureTargetDir(dir, true); err != nil {
			t.Fatalf("expected --force to override, got %v", err)
		}
	})
}
