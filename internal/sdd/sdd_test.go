package sdd

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samznd/layrgo/v2/internal/project"
)

func testConfig(agents ...string) project.Config {
	return project.Config{
		Version:    1,
		Name:       "app",
		Frontend:   project.Frontend{Framework: "none"},
		Repository: "monorepo",
		Backend:    project.Backend{Architecture: "modular-monolith", Framework: "stdlib", Database: "sqlite", ORM: "none"},
		SDD:        project.SDD{Enabled: true, Mode: "standard"},
		Agents:     agents,
	}
}

// Where symlinks aren't dependable (Windows), .claude/skills is a marked copy
// of every installed skill.
func TestClaudeSkillsCopyFallback(t *testing.T) {
	root := t.TempDir()
	cfg := testConfig("claude")
	if err := Write(Options{Root: root, Module: "app", Config: cfg, copySkills: true}); err != nil {
		t.Fatal(err)
	}

	dir := filepath.Join(root, ".claude", "skills")
	info, err := os.Lstat(dir)
	if err != nil || !info.IsDir() {
		t.Fatalf(".claude/skills should be a real folder: info %v, err %v", info, err)
	}
	for _, name := range SkillNames(cfg) {
		orig, err := os.ReadFile(filepath.Join(root, ".agents", "skills", name, "SKILL.md"))
		if err != nil {
			t.Fatal(err)
		}
		copied, err := os.ReadFile(filepath.Join(dir, name, "SKILL.md"))
		if err != nil || string(copied) != string(orig) {
			t.Errorf("%s: copy differs from .agents/skills (err %v)", name, err)
		}
	}
	marker, err := os.ReadFile(filepath.Join(dir, copyMarker))
	if err != nil || !strings.Contains(string(marker), "Edit the skills in `.agents/skills`") {
		t.Errorf("copy is not marked as generated: %v", err)
	}
}

// Re-running into a project that already has the link (init --force) is fine;
// anything else at that path is left alone and reported.
func TestClaudeSkillsExistingPath(t *testing.T) {
	root := t.TempDir()
	cfg := testConfig("claude")
	if err := Write(Options{Root: root, Module: "app", Config: cfg}); err != nil {
		t.Fatal(err)
	}
	if err := Write(Options{Root: root, Module: "app", Config: cfg}); err != nil {
		t.Errorf("second Write over the same link: %v", err)
	}

	other := t.TempDir()
	if err := os.MkdirAll(filepath.Join(other, ".claude", "skills", "mine"), 0o755); err != nil {
		t.Fatal(err)
	}
	err := Write(Options{Root: other, Module: "app", Config: cfg})
	if err == nil || !strings.Contains(err.Error(), ".claude/skills already exists") {
		t.Errorf("existing .claude/skills folder: err = %v", err)
	}
	if _, err := os.Stat(filepath.Join(other, ".claude", "skills", "mine")); err != nil {
		t.Error("the existing .claude/skills content was touched")
	}
}

func TestWriteRefusesWithoutSDD(t *testing.T) {
	cfg := testConfig()
	cfg.SDD.Enabled = false
	if err := Write(Options{Root: t.TempDir(), Module: "app", Config: cfg}); err == nil {
		t.Error("Write should refuse a config with SDD off")
	}
}
