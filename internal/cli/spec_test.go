package cli

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

// layrgo runs one command in the current directory, with fresh flags, and
// returns its output and exit code.
func layrgo(t *testing.T, args ...string) (string, int) {
	t.Helper()
	root := &cobra.Command{Use: "layrgo"}
	root.AddCommand(AdoptCmd(), SpecCmd())
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetErr(&bytes.Buffer{})
	root.SetArgs(args)
	err := root.Execute()
	if err == nil {
		return out.String(), 0
	}
	code, ok := ExitCode(err)
	if !ok {
		t.Fatalf("layrgo %v: %v", args, err)
	}
	return out.String(), code
}

// The M1 path through the commands, as an agent uses them: adopt, record a
// fix, do it, verify, complete, and read the result back.
func TestSpecCommandsEndToEnd(t *testing.T) {
	old, err := os.Getwd()
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Chdir(t.TempDir()); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = os.Chdir(old) })

	git := func(args ...string) {
		t.Helper()
		if out, err := exec.Command("git", args...).CombinedOutput(); err != nil {
			t.Fatalf("git %v: %v\n%s", args, err, out)
		}
	}
	commit := func() { t.Helper(); git("add", "-A"); git("commit", "-qm", "change") }
	want := func(code int, args ...string) string {
		t.Helper()
		out, got := layrgo(t, args...)
		if got != code {
			t.Fatalf("layrgo %v: exit %d, want %d\n%s", args, got, code, out)
		}
		return out
	}

	git("init", "-q")
	git("config", "user.name", "Dev")
	git("config", "user.email", "dev@example.invalid")
	git("config", "commit.gpgsign", "false")
	if err := os.WriteFile("code.txt", []byte("bad\n"), 0o644); err != nil {
		t.Fatal(err)
	}

	want(1, "spec", "status")
	want(1, "adopt", "--check", "no-command")
	want(0, "adopt", "--check", "test=grep good code.txt")
	commit()

	want(0, "spec", "new", "fix-it", "--problem", "p", "--fix", "f", "--ac", "good, not bad")
	want(3, "spec", "complete", "1")
	want(2, "spec", "start", "1", "--revision", "9")
	want(0, "spec", "start", "1")
	commit()
	failed := want(4, "spec", "verify", "1", "--json")
	var body struct {
		Kind     string `json:"kind"`
		ExitCode int    `json:"exit_code"`
		Result   struct {
			Checks []struct{ State string } `json:"checks"`
		} `json:"result"`
	}
	if err := json.Unmarshal([]byte(failed), &body); err != nil || body.Kind != "checks" || body.ExitCode != 4 || body.Result.Checks[0].State != "failed" {
		t.Errorf("verify --json: %v\n%s", err, failed)
	}

	if err := os.WriteFile("code.txt", []byte("good\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	commit()
	want(0, "spec", "verify", "1")
	want(0, "spec", "complete", "1")
	commit()

	var list []struct {
		ID, Status string
		Next       struct{ Action string }
	}
	out := want(0, "spec", "status", "--json")
	if err := json.Unmarshal([]byte(out), &list); err != nil || len(list) != 1 || list[0].ID != "001-fix-it" || list[0].Status != "completed" || list[0].Next.Action != "none" {
		t.Errorf("status --json: %v\n%s", err, out)
	}
	if out := want(0, "spec", "check"); !strings.Contains(out, "No problems") {
		t.Errorf("check: %s", out)
	}
}
