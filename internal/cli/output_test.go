package cli

import (
	"io"
	"os"
	"strings"
	"testing"

	"github.com/samznd/layrgo/v2/internal/scaffold"
)

// init's closing message is the first thing a new user reads, so it has to
// say how to make a change without an agent too.
func TestSuccessMessageSaysHowToWorkByHand(t *testing.T) {
	r, w, err := os.Pipe()
	if err != nil {
		t.Fatal(err)
	}
	stdout := os.Stdout
	os.Stdout = w
	printSuccess(scaffold.Config{ProjectName: "shop", Database: "sqlite", SDD: &scaffold.SDD{Mode: "standard"}})
	os.Stdout = stdout
	w.Close()
	out, err := io.ReadAll(r)
	if err != nil {
		t.Fatal(err)
	}
	for _, want := range []string{"layrgo done", "coding agent", "layrgo spec hook"} {
		if !strings.Contains(string(out), want) {
			t.Errorf("message doesn't mention %q:\n%s", want, out)
		}
	}
}
