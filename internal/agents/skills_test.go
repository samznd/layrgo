package agents

import (
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/samznd/layrgo/v2/skills"
)

// An adopted repository: layrgo.yaml says so, and it has the skills an older
// Layrgo wrote, one of them edited, one file missing.
func adoptedRepo(t *testing.T) string {
	t.Helper()
	root := t.TempDir()
	put := func(rel, content string) {
		p := filepath.Join(root, filepath.FromSlash(rel))
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("layrgo.yaml", "version: 1\nname: site\nadopted: true\nsdd:\n  enabled: true\n  mode: standard\nagents: [claude]\nchecks:\n  - name: test\n    run: npm test\n")
	put(".agents/skills/sdd-minimal/SKILL.md", "an older release's skill\n")
	put(".agents/skills/sdd-standard/SKILL.md", "edited by hand\n")
	for _, rel := range []string{"sdd-standard/references/plan.md", "sdd-standard/references/plain-language.md"} {
		b, err := fs.ReadFile(skills.FS(), rel)
		if err != nil {
			t.Fatal(err)
		}
		put(".agents/skills/"+rel, string(b))
	}
	// sdd-minimal/references/plain-language.md is missing.

	prev := isShipped
	t.Cleanup(func() { isShipped = prev })
	isShipped = func(rel string, b []byte) bool { return string(b) == "an older release's skill\n" }
	return root
}

func statuses(res *Result) map[string]string {
	m := map[string]string{}
	for _, f := range res.Files {
		m[f.Path] = f.Status
	}
	return m
}

func TestUpdateRefreshesSkillsInAnAdoptedRepository(t *testing.T) {
	root := adoptedRepo(t)

	dry, err := Update(Options{Root: root, DryRun: true})
	if err != nil {
		t.Fatal(err)
	}
	if b, _ := os.ReadFile(filepath.Join(root, ".agents/skills/sdd-minimal/SKILL.md")); string(b) != "an older release's skill\n" {
		t.Error("a dry run wrote")
	}

	res, err := Update(Options{Root: root})
	if err != nil {
		t.Fatal(err)
	}
	got := statuses(res)
	for path, want := range map[string]string{
		".agents/skills/sdd-minimal/SKILL.md":                      Updated,
		".agents/skills/sdd-minimal/references/plain-language.md":  Created,
		".agents/skills/sdd-standard/SKILL.md":                     Kept,
		".agents/skills/sdd-standard/references/plan.md":           Unchanged,
		".agents/skills/sdd-standard/references/plain-language.md": Unchanged,
	} {
		if got[path] != want {
			t.Errorf("%s: %q, want %q", path, got[path], want)
		}
	}
	if len(got) != 5 || len(statuses(dry)) != 5 {
		t.Errorf("files: %v", got)
	}
	for p := range got {
		if !strings.HasPrefix(p, ".agents/skills/") {
			t.Errorf("an adopted repository got %s", p)
		}
	}

	current, _ := fs.ReadFile(skills.FS(), "sdd-minimal/SKILL.md")
	if b, _ := os.ReadFile(filepath.Join(root, ".agents/skills/sdd-minimal/SKILL.md")); string(b) != string(current) {
		t.Error("the older skill wasn't replaced")
	}
	if b, _ := os.ReadFile(filepath.Join(root, ".agents/skills/sdd-standard/SKILL.md")); string(b) != "edited by hand\n" {
		t.Error("the edited skill was replaced")
	}
	if matches, _ := filepath.Glob(filepath.Join(root, ".agents/skills/*/*.bak*")); len(matches) > 0 {
		t.Errorf("backups: %v", matches)
	}

	// Run again: nothing left to do but the edited file.
	again, err := Update(Options{Root: root})
	if err != nil || again.Changed() {
		t.Errorf("second run: %+v, %v", again, err)
	}
}
