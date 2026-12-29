package project

import (
	"os"
	"path/filepath"
	"reflect"
	"strings"
	"testing"
)

func appsConfig() Config {
	c := sampleConfig()
	c.Version = AppsVersion
	c.Frontend = Frontend{}
	c.Apps = []App{
		{Name: "web", Kind: KindWebsite, Framework: "nextjs"},
		{Name: "admin", Kind: KindDashboard, Framework: "vite"},
	}
	return c
}

func TestConfigApps(t *testing.T) {
	want := appsConfig()
	out := want.Marshal()
	for _, line := range []string{"version: 2\n", "  - name: web\n", "    kind: website", "# website | dashboard", "    framework: nextjs"} {
		if !strings.Contains(out, line) {
			t.Errorf("layrgo.yaml is missing %q:\n%s", line, out)
		}
	}
	if strings.Contains(out, "frontend:") {
		t.Errorf("layrgo.yaml names a frontend and apps:\n%s", out)
	}
	got, err := ParseConfig([]byte(out))
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Errorf("round trip\n got %+v\nwant %+v", got, want)
	}
	if err := want.Validate(); err != nil {
		t.Errorf("Validate: %v", err)
	}
	if !want.HasFrontend() {
		t.Error("a project with apps has no frontend")
	}

	// A project without apps keeps the format every Layrgo v2 reads.
	if one := sampleConfig().Marshal(); !strings.Contains(one, "version: 1\n") || strings.Contains(one, "apps:") {
		t.Errorf("a project without apps:\n%s", one)
	}
}

// LoadConfig checks the apps too, since commands such as "layrgo done" and
// "layrgo update agents" read the file without calling Validate.
func TestLoadConfigChecksApps(t *testing.T) {
	load := func(c Config) error {
		root := t.TempDir()
		if err := os.WriteFile(filepath.Join(root, ConfigFile), []byte(c.Marshal()), 0o644); err != nil {
			t.Fatal(err)
		}
		_, _, err := LoadConfig(root)
		return err
	}
	if err := load(appsConfig()); err != nil {
		t.Error(err)
	}
	old := appsConfig()
	old.Version = ConfigVersion
	if err := load(old); err == nil || !strings.Contains(err.Error(), "version 2") {
		t.Errorf("version 1 with apps: %v", err)
	}
	newer := appsConfig()
	newer.Version = 3
	if err := load(newer); err == nil || !strings.Contains(err.Error(), "upgrade Layrgo") {
		t.Errorf("version 3: %v", err)
	}
}

func TestValidateApps(t *testing.T) {
	web := App{Name: "web", Kind: KindWebsite, Framework: "nextjs"}
	app := func(name, kind, framework string) []App {
		return []App{web, {Name: name, Kind: kind, Framework: framework}}
	}
	for _, c := range []struct {
		name string
		apps []App
		want string // part of the error; empty: no error
	}{
		{"none", nil, ""},
		{"two", app("back-office2", KindDashboard, "vite"), ""},
		{"one", []App{web}, "one app"},
		{"twice", app("web", KindDashboard, "vite"), "listed twice"},
		{"capitals", app("Admin", KindDashboard, "vite"), "lowercase"},
		{"empty", app("", KindDashboard, "vite"), "lowercase"},
		{"path", app("../admin", KindDashboard, "vite"), "lowercase"},
		{"digit first", app("2admin", KindDashboard, "vite"), "start with a letter"},
		{"too long", app(strings.Repeat("a", 51), KindDashboard, "vite"), "longer than"},
		{"package", app("ui", KindDashboard, "vite"), "packages/ui"},
		{"kind", app("admin", "mobile", "vite"), "kind"},
		{"framework", app("admin", KindDashboard, "none"), "framework"},
	} {
		err := ValidateApps(c.apps)
		if c.want == "" && err != nil || c.want != "" && (err == nil || !strings.Contains(err.Error(), c.want)) {
			t.Errorf("%s: %v, want %q", c.name, err, c.want)
		}
	}
}
