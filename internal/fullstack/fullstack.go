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
// TypeScript, YAML and shell they contain need no escaping.
package fullstack

import (
	"bytes"
	"embed"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"
	"text/template"

	"github.com/samznd/layrgo/v2/internal/project"
)

//go:embed all:files all:sdd
var files embed.FS

// Frameworks lists the web frameworks the generator supports, with the name
// oapi-codegen uses for its server target. Only net/http ("stdlib") is left:
// v1.9.0 was the last release with Gin, Echo, Chi and Iris.
var Frameworks = map[string]string{
	"stdlib": "std-http",
}

var frameworkNames = map[string]string{
	"stdlib": "net/http",
}

// Databases lists the supported databases. v1.9.0 was the last release with
// MySQL.
var Databases = []string{"postgres", "sqlite"}

var databaseNames = map[string]string{
	"postgres": "PostgreSQL",
	"sqlite":   "SQLite",
}

// LastRelease is the last Layrgo release with the choices this one dropped.
const LastRelease = project.LastRelease

// AgentFileNames are the instruction files for AI coding agents, the ones
// `layrgo update agents` rewrites.
var AgentFileNames = []string{"AGENTS.md", "CLAUDE.md", "GEMINI.md", ".github/copilot-instructions.md"}

// Options are the inputs of a generated project.
type Options struct {
	Name      string // project name; the backend's module is <Name>/backend
	Framework string // lowercase: stdlib
	Database  string // lowercase: postgres, sqlite
	Frontend  string // FrontendNone, FrontendVite or FrontendNext
	// Dashboard makes the frontend a dashboard, on shadcn/ui components,
	// where the default is a website, on Tailwind CSS alone. "layrgo init"
	// doesn't offer it yet.
	Dashboard bool
	// Apps are the project's apps, when it has two or more. Each is in
	// apps/<name>, in a workspace with the packages they share, and Frontend
	// and Dashboard are empty.
	Apps []project.App
	// SharedFolder is set for a frontend made by v2.2.1 or earlier, whose
	// shared code is in src/shared/; its agent files describe that layout.
	SharedFolder bool
	SDD          bool // the project uses spec-driven development
	Guided       bool // SDD guided mode: the person isn't a developer
	Tracked      bool // "layrgo spec" keeps the work's state (an upgraded project)
}

// The frontends a project can have, as layrgo.yaml names them; none is the
// empty string.
const (
	FrontendNone = ""
	FrontendVite = "vite"
	FrontendNext = "nextjs"
)

// FrontendOf is the frontend for layrgo.yaml's frontend.framework value, in
// which "none" means no frontend.
func FrontendOf(framework string) string {
	if framework == "none" {
		return FrontendNone
	}
	return framework
}

// DetectFrontend says which frontend the project at root has, from its
// files: a Next.js config means Next.js, any other frontend/package.json
// means Vite.
func DetectFrontend(root string) string {
	for _, name := range []string{"next.config.ts", "next.config.mjs", "next.config.js"} {
		if _, err := os.Stat(filepath.Join(root, "frontend", name)); err == nil {
			return FrontendNext
		}
	}
	if _, err := os.Stat(filepath.Join(root, "frontend", "package.json")); err == nil {
		return FrontendVite
	}
	return FrontendNone
}

// frontendPorts are the ports each frontend's dev server uses; the Go server
// is on 3000.
var frontendPorts = map[string]string{FrontendVite: "5173", FrontendNext: "3001"}

// HasSharedFolder reports whether the project at root has a frontend with the
// layout of v2.2.1 and earlier.
func HasSharedFolder(root string) bool {
	_, err := os.Stat(filepath.Join(root, "frontend", "src", "shared", "api"))
	return err == nil
}

// HasFrontend reports whether the project has a frontend.
func (o Options) HasFrontend() bool { return o.Frontend != FrontendNone }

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
	Frontend      bool // any frontend
	Vite          bool // the React + Vite frontend
	Next          bool // the Next.js frontend
	Dashboard     bool // a dashboard, not a website
	FrontendPort  string
	UI            string    // where shadcn/ui's components are imported from
	Monorepo      bool      // several apps, in a workspace; the fields above are then true when any app is
	Apps          []appData // the apps of a monorepo
	NextProjects  string    // the Next.js apps of a monorepo, as Nx's --projects takes them
	AppName       string    // the app a file is for, in a monorepo
	SharedFolder  bool      // the frontend has the layout of v2.2.1 and earlier
	SDD           bool
	Guided        bool
	Tracked       bool
}

// Validate reports a framework, database or frontend this shape doesn't
// support.
func (o Options) Validate() error {
	if len(o.Apps) > 0 && (o.HasFrontend() || o.Dashboard) {
		return fmt.Errorf("a project has a frontend or a list of apps, not both")
	}
	if err := project.ValidateApps(o.Apps); err != nil {
		return err
	}
	if o.Dashboard && !o.HasFrontend() {
		return fmt.Errorf("a dashboard needs a frontend, vite or nextjs")
	}
	switch o.Frontend {
	case FrontendNone, FrontendVite:
	case FrontendNext:
		// Rendered here; "layrgo init" offers it once the rest of the project
		// supports it (see project.Unavailable).
	default:
		return fmt.Errorf("unknown frontend %q (this Layrgo makes vite, nextjs, or none)", o.Frontend)
	}
	if _, ok := Frameworks[o.Framework]; !ok {
		return fmt.Errorf("this Layrgo supports only net/http, and the project uses %q; Layrgo %s was the last release for it", o.Framework, LastRelease)
	}
	for _, d := range Databases {
		if d == o.Database {
			return nil
		}
	}
	return fmt.Errorf("this Layrgo supports PostgreSQL and SQLite, and the project uses %q; Layrgo %s was the last release for it", o.Database, LastRelease)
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
	byRel, err := o.renderTemplates(root)
	if err != nil {
		return nil, err
	}
	if len(o.Apps) > 0 && root == "files" {
		if err := trimWorkspace(byRel); err != nil {
			return nil, err
		}
	}
	out := make([]File, 0, len(byRel))
	for _, f := range byRel {
		out = append(out, f)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Rel < out[j].Rel })
	return out, nil
}

// renderTemplates renders every template under root that the project has.
func (o Options) renderTemplates(root string) (map[string]File, error) {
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
		Frontend:      o.HasFrontend(),
		Vite:          o.Frontend == FrontendVite,
		Next:          o.Frontend == FrontendNext,
		Dashboard:     o.Dashboard,
		FrontendPort:  frontendPorts[o.Frontend],
		UI:            "@/components/ui",
		SharedFolder:  o.SharedFolder,
		SDD:           o.SDD,
		Guided:        o.SDD && o.Guided,
		Tracked:       o.SDD && o.Tracked,
	}
	r := renderer{root: root, layers: map[string]int{}, files: map[string]File{}}
	if len(o.Apps) == 0 {
		return r.files, r.walk(d, o.frontendLayer)
	}
	return r.files, o.renderMonorepo(&r, d)
}

// placement says where a template goes: its path in the project, and its
// layer. A file takes the place of one from a lower layer at the same path.
// ok is false when the project doesn't have it.
type placement func(rel string) (layer int, to string, ok bool)

type renderer struct {
	root   string
	layers map[string]int
	files  map[string]File
}

// frontendLayer places the templates of a project with one frontend or none.
// The frontends' templates are in folders of their own, and become frontend/
// in a project that has them: frontend-* make the website, and dashboard-* hold
// what's different in a dashboard, a layer above.
func (o Options) frontendLayer(rel string) (layer int, to string, ok bool) {
	for _, f := range o.frontendFolders() {
		if rest, found := strings.CutPrefix(rel, f.folder); found {
			return f.layer, "frontend/" + rest, f.has
		}
	}
	return 0, rel, !strings.HasPrefix(rel, "monorepo/")
}

type templateFolder struct {
	folder string
	layer  int
	has    bool
}

func (o Options) frontendFolders() []templateFolder {
	return []templateFolder{
		{"frontend-shared/", 0, o.HasFrontend()},
		{"frontend-vite/", 0, o.Frontend == FrontendVite},
		{"frontend-next/", 0, o.Frontend == FrontendNext},
		{"dashboard-shared/", 1, o.Dashboard},
		{"dashboard-vite/", 1, o.Dashboard && o.Frontend == FrontendVite},
		{"dashboard-next/", 1, o.Dashboard && o.Frontend == FrontendNext},
	}
}

// walk renders the templates that place gives a path.
func (r *renderer) walk(d data, place placement) error {
	return fs.WalkDir(files, r.root, func(p string, e fs.DirEntry, err error) error {
		if err != nil || e.IsDir() {
			return err
		}
		layer, rel, ok := place(strings.TrimSuffix(strings.TrimPrefix(p, r.root+"/"), ".tmpl"))
		if !ok {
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
		if other, taken := r.layers[rel]; taken && other == layer {
			return fmt.Errorf("two templates make %s", rel)
		} else if taken && other > layer {
			return nil
		}
		r.layers[rel] = layer
		r.files[rel] = File{Rel: rel, Content: content, Mode: mode}
		return nil
	})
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

// Checks are the checks a project's layrgo.yaml lists, which "layrgo spec"
// runs before work is complete. They leave out the browser tests, which need
// the app running.
func Checks() []project.Check {
	return []project.Check{
		{Name: "generated", Run: "make check-generated"},
		{Name: "lint", Run: "make lint"},
		{Name: "test", Run: "make test"},
	}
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
		Frontend:  FrontendOf(c.Frontend.Framework),
		Apps:      c.Apps,
		SDD:       c.SDD.Enabled,
		Guided:    c.SDD.Enabled && c.SDD.Mode == "guided",
		Tracked:   c.SDD.Enabled && c.Tracked(),
	}
}
