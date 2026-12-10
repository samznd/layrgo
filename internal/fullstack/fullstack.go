// Package fullstack generates projects with the modular-monolith backend and
// an OpenAPI contract, with or without the React + Vite frontend. It is built
// from layers that only add files:
//
//   - backend:  backend/ (cmd/server, internal/{api,app,modules,platform,archtest})
//   - contract: api/openapi.yaml and the generator config
//   - frontend: frontend/ (only with the Vite frontend)
//   - root:     Makefile, docker-compose.yml, scripts/, CI, .gitignore
//
// The templates live in files/ and render with [% %] delimiters, so the Go,
// TypeScript, YAML and shell they contain need no escaping. A file named
// x.fw-gin.go.tmpl is the Gin variant of x.go; only the project's framework's
// variant is written.
package fullstack

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"text/template"

	"github.com/samznd/layrgo/internal/project"
)

//go:embed all:files all:sdd
var files embed.FS

// Frameworks lists the web frameworks the generator supports for this shape,
// with the name oapi-codegen uses for its server target. Fiber is missing on
// purpose: oapi-codegen targets Fiber v2, while Layrgo pins Fiber v3.
var Frameworks = map[string]string{
	"stdlib": "std-http",
	"gin":    "gin",
	"echo":   "echo",
	"chi":    "chi",
	"iris":   "iris",
}

var frameworkNames = map[string]string{
	"stdlib": "net/http",
	"gin":    "Gin",
	"echo":   "Echo",
	"chi":    "Chi",
	"iris":   "Iris",
}

// Databases lists the supported databases.
var Databases = []string{"postgres", "mysql", "sqlite"}

var databaseNames = map[string]string{
	"postgres": "PostgreSQL",
	"mysql":    "MySQL",
	"sqlite":   "SQLite",
}

// AgentFileNames are the instruction files for AI coding agents, the ones
// `layrgo update agents` rewrites.
var AgentFileNames = []string{"AGENTS.md", "CLAUDE.md", "GEMINI.md", ".github/copilot-instructions.md"}

// Options are the inputs of a generated project.
type Options struct {
	Name      string // project name; the backend's module is <Name>/backend
	Framework string // lowercase: stdlib, gin, echo, chi, iris
	Database  string // lowercase: postgres, mysql, sqlite
	Frontend  bool   // add the React + Vite frontend
	SDD       bool   // the project uses spec-driven development
	Guided    bool   // SDD guided mode: the person isn't a developer
	Tracked   bool   // "layrgo spec" keeps the work's state (an upgraded project)
}

// File is one generated file.
type File struct {
	Rel     string // slash-separated, relative to the project root
	Content string
	Mode    fs.FileMode
}

// data is what the templates render against.
type data struct {
	Name          string
	Module        string
	Framework     string
	FrameworkName string
	GenServer     string
	Database      string
	DatabaseName  string
	Frontend      bool
	SDD           bool
	Guided        bool
	Tracked       bool
}

var variant = regexp.MustCompile(`\.fw-([a-z]+)\.`)

// Validate reports a framework or database this shape doesn't support.
func (o Options) Validate() error {
	if _, ok := Frameworks[o.Framework]; !ok {
		if o.Framework == "fiber" {
			return fmt.Errorf("framework %q is not available for the modular monolith yet: its code generator targets Fiber v2, and Layrgo uses Fiber v3. Choose gin, echo, chi, iris or stdlib, or use Fiber with --architecture layered", o.Framework)
		}
		return fmt.Errorf("unsupported framework %q for the modular monolith", o.Framework)
	}
	for _, d := range Databases {
		if d == o.Database {
			return nil
		}
	}
	return fmt.Errorf("unsupported database %q", o.Database)
}

// Files renders the project's files, sorted by path. The SDD files under
// specs/ come from SpecFiles, which the SDD layer writes.
func Files(o Options) ([]File, error) {
	return renderDir("files", o)
}

// SpecFiles renders the project's specs/ files for spec-driven development:
// the constitution, the architecture overview and its first decision record.
func SpecFiles(o Options) ([]File, error) {
	return renderDir("sdd", o)
}

// AgentFiles renders the instruction files for AI coding agents.
func AgentFiles(o Options) ([]File, error) {
	all, err := Files(o)
	if err != nil {
		return nil, err
	}
	var out []File
	for _, name := range AgentFileNames {
		for _, f := range all {
			if f.Rel == name {
				out = append(out, f)
			}
		}
	}
	return out, nil
}

func renderDir(root string, o Options) ([]File, error) {
	if err := o.Validate(); err != nil {
		return nil, err
	}
	d := data{
		Name:          o.Name,
		Module:        o.Name + "/backend",
		Framework:     o.Framework,
		FrameworkName: frameworkNames[o.Framework],
		GenServer:     Frameworks[o.Framework],
		Database:      o.Database,
		DatabaseName:  databaseNames[o.Database],
		Frontend:      o.Frontend,
		SDD:           o.SDD,
		Guided:        o.SDD && o.Guided,
		Tracked:       o.SDD && o.Tracked,
	}

	var out []File
	err := fs.WalkDir(files, root, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		rel := strings.TrimSuffix(strings.TrimPrefix(p, root+"/"), ".tmpl")
		if m := variant.FindStringSubmatch(rel); m != nil {
			if m[1] != o.Framework {
				return nil
			}
			rel = variant.ReplaceAllString(rel, ".")
		}
		if !o.Frontend && strings.HasPrefix(rel, "frontend/") {
			return nil
		}

		src, err := fs.ReadFile(files, p)
		if err != nil {
			return err
		}
		content, err := render(rel, string(src), d)
		if err != nil {
			return err
		}
		// A template that renders to nothing doesn't apply to this shape
		// (docker-compose.yml for SQLite, the e2e script without a frontend).
		if strings.TrimSpace(content) == "" {
			return nil
		}
		mode := fs.FileMode(0o644)
		if path.Ext(rel) == ".sh" {
			mode = 0o755
		}
		out = append(out, File{Rel: rel, Content: content, Mode: mode})
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Rel < out[j].Rel })
	return out, nil
}

func render(name, src string, d data) (string, error) {
	t, err := template.New(name).Delims("[%", "%]").Option("missingkey=error").Parse(src)
	if err != nil {
		return "", fmt.Errorf("parse template %s: %w", name, err)
	}
	var b bytes.Buffer
	if err := t.Execute(&b, d); err != nil {
		return "", fmt.Errorf("render template %s: %w", name, err)
	}
	return b.String(), nil
}

// Write renders the project (without its SDD files) into root. onCreated, if set, is called with each
// written path.
func Write(root string, o Options, onCreated func(rel string)) error {
	fs, err := Files(o)
	if err != nil {
		return err
	}
	for _, f := range fs {
		dst := filepath.Join(root, filepath.FromSlash(f.Rel))
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(dst, []byte(f.Content), f.Mode); err != nil {
			return fmt.Errorf("create %s: %w", f.Rel, err)
		}
		if onCreated != nil {
			onCreated(f.Rel)
		}
	}
	return nil
}

// IsFullStackShape reports whether a project with this architecture is made
// by this package.
func IsFullStackShape(architecture string) bool {
	return architecture == "modular-monolith"
}

// OptionsFromConfig returns the options for a project described by
// layrgo.yaml.
func OptionsFromConfig(c project.Config) Options {
	return Options{
		Name:      c.Name,
		Framework: c.Backend.Framework,
		Database:  c.Backend.Database,
		Frontend:  c.Frontend.Framework == "vite",
		SDD:       c.SDD.Enabled,
		Guided:    c.SDD.Enabled && c.SDD.Mode == "guided",
		Tracked:   c.SDD.Enabled && c.Tracked(),
	}
}
