package cli

import (
	"os"
	"strings"
	"testing"
)

func TestHookCommands(t *testing.T) {
	want, commit := specRepo(t)
	if out := want(0, "adopt", "--check", "test=grep good code.txt"); !strings.Contains(out, "commit-msg: installed") {
		t.Errorf("adopt:\n%s", out)
	}
	commit()
	want(1, "spec", "current") // nothing in progress
	want(0, "spec", "new", "fix-it", "--problem", "p", "--fix", "f", "--ac", "a")
	if out := want(0, "spec", "current"); strings.TrimSpace(out) != "001-fix-it" {
		t.Errorf("current = %q", out)
	}
	if out := want(0, "spec", "hook"); !strings.Contains(out, "already installed") {
		t.Errorf("hook:\n%s", out)
	}
	if out := want(0, "spec", "hook", "--remove"); !strings.Contains(out, "removed") {
		t.Errorf("remove:\n%s", out)
	}
	if _, err := os.Stat(".git/hooks/commit-msg"); !os.IsNotExist(err) {
		t.Errorf("hook still there: %v", err)
	}
}

func TestAdoptNoHook(t *testing.T) {
	want, _ := specRepo(t)
	if out := want(0, "adopt", "--check", "test=grep good code.txt", "--no-hook"); strings.Contains(out, "commit-msg") {
		t.Errorf("adopt:\n%s", out)
	}
	if _, err := os.Stat(".git/hooks/commit-msg"); !os.IsNotExist(err) {
		t.Errorf("hook added: %v", err)
	}
}
