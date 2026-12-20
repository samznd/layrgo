package cli

import (
	"os"
	"strings"
	"testing"
)

// terminal makes the commands act as if a person were at a terminal.
func terminal(t *testing.T, yes bool) {
	t.Helper()
	prev := atTerminal
	t.Cleanup(func() { atTerminal = prev })
	atTerminal = func() bool { return yes }
}

func doneRepo(t *testing.T) (want func(code int, args ...string) string, commit func()) {
	t.Helper()
	want, commit = specRepo(t)
	want(0, "adopt", "--check", "test=grep good code.txt")
	commit()
	if err := os.WriteFile("code.txt", []byte("good\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	commit()
	return want, commit
}

func TestDoneAsksAtATerminal(t *testing.T) {
	t.Run("no work in progress: it asks what the change was", func(t *testing.T) {
		want, _ := doneRepo(t)
		terminal(t, true)
		asked := scripted(t,
			true, // record it
			"fix-it",
			"It said bad",
			"It says good",
			"code.txt says good",
			"", // no more criteria
			[]string{},
		)
		out := want(0, "done")
		if !strings.Contains(out, "001-fix-it") || !strings.Contains(out, "completed") {
			t.Errorf("out:\n%s", out)
		}
		got := strings.Join(*asked, "\n")
		for _, q := range []string{"Record this commit", "What was wrong", "What changed?", "How will someone check this works?"} {
			if !strings.Contains(got, q) {
				t.Errorf("didn't ask %q; asked:\n%s", q, got)
			}
		}
	})

	t.Run("a risk picked at the question still needs approval first", func(t *testing.T) {
		want, _ := doneRepo(t)
		terminal(t, true)
		scripted(t, "p", "f", "a", "", []string{"logins"}) // the name is given
		if out := want(3, "done", "--new", "add-login"); !strings.Contains(out, "layrgo spec new") {
			t.Errorf("out:\n%s", out)
		}
	})

	t.Run("uncommitted code: no questions, the refusal", func(t *testing.T) {
		want, _ := doneRepo(t)
		terminal(t, true)
		asked := scripted(t)
		if err := os.WriteFile("code.txt", []byte("changed\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		want(3, "done")
		if len(*asked) > 0 {
			t.Errorf("asked %v", *asked)
		}
	})

	for _, tt := range []struct {
		name     string
		terminal bool
		args     []string
	}{
		{"not at a terminal", false, []string{"done"}},
		{"with --json", true, []string{"done", "--json"}},
		{"with flags that describe the work", true, []string{"done", "--new", "fix-it", "--problem", "p"}},
	} {
		t.Run(tt.name+": it never asks", func(t *testing.T) {
			want, _ := doneRepo(t)
			terminal(t, tt.terminal)
			asked := scripted(t)
			want(1, tt.args...)
			if len(*asked) > 0 {
				t.Errorf("asked %v", *asked)
			}
		})
	}
}

func TestDoneAsksWhichUnit(t *testing.T) {
	want, commit := specRepo(t)
	want(0, "adopt", "--check", "test=grep good code.txt")
	want(0, "spec", "new", "big", "--depth", "standard", "--problem", "p", "--fix", "f", "--ac", "a")
	if err := os.WriteFile("specs/features/001-big/plan.md", []byte(`# Plan

## Units

### U1: First
- Criteria: AC-1

### U2: Second
- Criteria: AC-1
`), 0o644); err != nil {
		t.Fatal(err)
	}
	commit()
	terminal(t, true)
	scripted(t, true) // approve it
	want(0, "spec", "approve", "1", "--by", "Ana")
	if err := os.WriteFile("code.txt", []byte("good\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	commit()

	asked := scripted(t, "U2 Second")
	out := want(0, "done")
	if !strings.Contains(strings.Join(*asked, "\n"), "Which unit of 001-big") {
		t.Errorf("asked %v", *asked)
	}
	if !strings.Contains(out, "U2 Second (completed)") || !strings.Contains(out, "U1 First (pending)") {
		t.Errorf("out:\n%s", out)
	}
}

func TestSpecNewAsksAtATerminal(t *testing.T) {
	want, commit := specRepo(t)
	want(0, "adopt", "--check", "test=grep good code.txt")
	commit()
	terminal(t, true)
	asked := scripted(t, "Notes come oldest first", "Sort newest first", "The newest note is first", "", []string{"personal-data"})
	out := want(0, "spec", "new", "fix-note-order")
	if !strings.Contains(strings.Join(*asked, "\n"), "What will change?") {
		t.Errorf("asked %v", *asked)
	}
	if !strings.Contains(out, "personal-data") {
		t.Errorf("out:\n%s", out)
	}
	spec, _ := os.ReadFile("specs/features/001-fix-note-order/spec.md")
	if !strings.Contains(string(spec), "The newest note is first") {
		t.Errorf("spec.md:\n%s", spec)
	}
}

func TestApprovingNeedsAPerson(t *testing.T) {
	risky := func(t *testing.T) (func(code int, args ...string) string, func()) {
		want, commit := specRepo(t)
		want(0, "adopt", "--check", "test=grep good code.txt")
		want(0, "spec", "new", "add-login", "--risk", "logins", "--problem", "p", "--fix", "f", "--ac", "a")
		commit()
		if err := os.WriteFile("code.txt", []byte("good\n"), 0o644); err != nil {
			t.Fatal(err)
		}
		commit()
		return want, commit
	}

	t.Run("not at a terminal, as a coding agent runs it", func(t *testing.T) {
		want, _ := risky(t)
		terminal(t, false)
		if out := want(3, "spec", "approve", "1", "--by", "Ana"); !strings.Contains(out, "at a terminal") {
			t.Errorf("out:\n%s", out)
		}
		if out := want(3, "done"); !strings.Contains(out, "needs a person's approval") {
			t.Errorf("out:\n%s", out)
		}
	})

	t.Run("saying no records nothing", func(t *testing.T) {
		want, _ := risky(t)
		terminal(t, true)
		scripted(t, false)
		want(3, "spec", "approve", "1")
		if out := want(0, "spec", "status", "1"); !strings.Contains(out, "approve") {
			t.Errorf("status:\n%s", out)
		}
	})

	t.Run("layrgo done asks, and goes on when approved", func(t *testing.T) {
		want, _ := risky(t)
		terminal(t, true)
		asked := scripted(t, true)
		out := want(0, "done")
		if !strings.Contains(strings.Join(*asked, "\n"), "Approve it as") || !strings.Contains(out, "completed") {
			t.Errorf("asked %v; out:\n%s", *asked, out)
		}
	})
}
