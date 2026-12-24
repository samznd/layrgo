package fullstack

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestFrontendOf(t *testing.T) {
	for in, want := range map[string]string{"none": FrontendNone, "vite": FrontendVite, "nextjs": FrontendNext, "": FrontendNone} {
		if got := FrontendOf(in); got != want {
			t.Errorf("FrontendOf(%q) = %q, want %q", in, got, want)
		}
	}
}

func TestDetectFrontend(t *testing.T) {
	root := t.TempDir()
	if got := DetectFrontend(root); got != FrontendNone {
		t.Errorf("no frontend: %q", got)
	}
	put := func(rel string) {
		p := filepath.Join(root, "frontend", rel)
		if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
			t.Fatal(err)
		}
		if err := os.WriteFile(p, []byte("{}"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	put("package.json")
	if got := DetectFrontend(root); got != FrontendVite {
		t.Errorf("package.json only: %q", got)
	}
	put("next.config.ts")
	if got := DetectFrontend(root); got != FrontendNext {
		t.Errorf("with next.config.ts: %q", got)
	}
}

// Next.js is a known choice, refused until its templates ship; anything
// else is unknown.
func TestValidateFrontend(t *testing.T) {
	o := Options{Name: "shop", Framework: "stdlib", Database: "sqlite"}
	for fe, want := range map[string]string{FrontendNone: "", FrontendVite: "", FrontendNext: "isn't available", "svelte": "unknown frontend"} {
		o.Frontend = fe
		err := o.Validate()
		if want == "" && err != nil || want != "" && (err == nil || !strings.Contains(err.Error(), want)) {
			t.Errorf("%q: %v, want %q", fe, err, want)
		}
	}
}
