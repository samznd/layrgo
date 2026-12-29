package fullstack

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"runtime"
	"strings"
	"testing"
)

// Both frontends pin the same pnpm, in package.json only, and CI reads it
// from there.
func TestFrontendPinsPnpm(t *testing.T) {
	pins := map[string]string{}
	for _, fe := range []string{FrontendVite, FrontendNext} {
		files := renderedFiles(t, fe)
		var pkg struct {
			PackageManager string            `json:"packageManager"`
			Engines        map[string]string `json:"engines"`
		}
		if err := json.Unmarshal([]byte(files["frontend/package.json"]), &pkg); err != nil {
			t.Fatal(err)
		}
		if !regexp.MustCompile(`^pnpm@12\.\d+\.\d+$`).MatchString(pkg.PackageManager) {
			t.Errorf("%s: packageManager = %q", fe, pkg.PackageManager)
		}
		if pkg.Engines["pnpm"] != ">=11" {
			t.Errorf("%s: engines.pnpm = %q", fe, pkg.Engines["pnpm"])
		}
		pins[fe] = pkg.PackageManager
		if lock := files["frontend/pnpm-lock.yaml"]; !strings.Contains(lock, "lockfileVersion: '9.0'") {
			t.Errorf("%s: the lockfile isn't in pnpm 12's format", fe)
		}
		ci := files[".github/workflows/ci.yml"]
		if !strings.Contains(ci, "package_json_file: frontend/package.json") {
			t.Errorf("%s: CI doesn't read pnpm's version from package.json", fe)
		}
		if regexp.MustCompile(`(?m)^\s+version: \d`).MatchString(ci) {
			t.Errorf("%s: CI names a pnpm version of its own", fe)
		}
	}
	if pins[FrontendVite] != pins[FrontendNext] {
		t.Errorf("the frontends pin different versions: %v", pins)
	}
}

// Cypress is the only package that may run an install script, and no package
// adds agent skills.
func TestFrontendPnpmPermissions(t *testing.T) {
	for _, fe := range []string{FrontendVite, FrontendNext} {
		ws, ok := renderedFiles(t, fe)["frontend/pnpm-workspace.yaml"]
		if !ok {
			t.Fatalf("%s: no pnpm-workspace.yaml", fe)
		}
		_, builds, ok := strings.Cut(ws, "allowBuilds:\n")
		if !ok {
			t.Fatalf("%s: no allowBuilds:\n%s", fe, ws)
		}
		builds, _, _ = strings.Cut(builds, "\n\n")
		if strings.TrimSpace(builds) != "cypress: true" {
			t.Errorf("%s: allowBuilds = %q", fe, builds)
		}
		if strings.Contains(ws, "skills: true") {
			t.Errorf("%s: a package may add agent skills:\n%s", fe, ws)
		}
	}
	if ws := renderedFiles(t, FrontendVite)["frontend/pnpm-workspace.yaml"]; !strings.Contains(ws, "\"@tanstack/react-router\":\n    skills: false") {
		t.Errorf("vite: TanStack Router's skills aren't turned down:\n%s", ws)
	}
}

// Without a pnpm that can install the frontend, the note says which one to
// install; with one, there's no note.
func TestPnpmNote(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("the stand-in pnpm is a shell script")
	}
	for _, c := range []struct{ name, script, want string }{
		{"missing", "", "pnpm was not found"},
		{"8", "echo 8.8.0", "pnpm 8.8.0 is too old"},
		{"10", "echo 10.34.10", "pnpm 10.34.10 is too old"},
		{"11", "echo 11.29.1", ""},
		{"12", "echo 12.31.0", ""},
		{"unreadable", "echo hello", "didn't give a version"},
		{"failing", "exit 1", "didn't give a version"},
	} {
		t.Run(c.name, func(t *testing.T) {
			bin := t.TempDir()
			if c.script != "" {
				if err := os.WriteFile(filepath.Join(bin, "pnpm"), []byte("#!/bin/sh\n"+c.script+"\n"), 0o755); err != nil {
					t.Fatal(err)
				}
			}
			t.Setenv("PATH", bin)
			note := pnpmNote()
			if c.want == "" {
				if note != "" {
					t.Errorf("note = %q, want none", note)
				}
				return
			}
			for _, want := range []string{c.want, "Install pnpm 12", "make install"} {
				if !strings.Contains(note, want) {
					t.Errorf("note = %q, want it to contain %q", note, want)
				}
			}
		})
	}
}

func renderedFiles(t *testing.T, frontend string) map[string]string {
	t.Helper()
	fs, err := Files(Options{Name: "shop", Framework: "stdlib", Database: "sqlite", Frontend: frontend})
	if err != nil {
		t.Fatal(err)
	}
	got := map[string]string{}
	for _, f := range fs {
		got[f.Rel] = f.Content
	}
	return got
}
