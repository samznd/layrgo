package workflow

import (
	"strings"
	"testing"
)

func TestCIWorkflow(t *testing.T) {
	ci := CIWorkflow("v1.2.3")
	for _, want := range []string{
		"layrgo@v1.2.3 spec check --base \"origin/$BASE_REF\"",
		"layrgo@v1.2.3 spec check\n",
		"fetch-depth: 0",
		"allow in layrgo.yaml", // where to let files change without tracked work
	} {
		if !strings.Contains(ci, want) {
			t.Errorf("missing %q in:\n%s", want, ci)
		}
	}
	if strings.Contains(ci, "@REF") || strings.Contains(ci, "--allow") {
		t.Errorf("unfilled ref or a pointer to --allow:\n%s", ci)
	}
}
