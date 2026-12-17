// Package project reads what Layrgo knows about an existing generated project:
// its module path and its stack (framework, database and ORM), recorded in
// layrgo.yaml or .layrgo.json.
package project

import (
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
)

// StackFile is the file at the project root that records the stack.
const StackFile = ".layrgo.json"

// The stack this Layrgo generates and updates: net/http, PostgreSQL or SQLite,
// and database/sql.
var (
	frameworks = []string{"stdlib"}
	databases  = []string{"postgres", "sqlite"}
	orms       = []string{"none"}
)

// LastRelease is the last Layrgo release that made and updated projects with
// the layered layout, Gin, Echo, Chi, Iris, Fiber, MySQL or an ORM.
const LastRelease = "v1.9.0"

// ErrRetired marks a project made with a choice this Layrgo no longer
// supports.
var ErrRetired = fmt.Errorf("this Layrgo no longer supports; use Layrgo %s for it: go install github.com/samznd/layrgo/cmd/layrgo@%s", LastRelease, LastRelease)

// Stack is the content of .layrgo.json. Values are lowercase.
type Stack struct {
	Version   int    `json:"version"`
	Framework string `json:"framework"`
	Database  string `json:"database"`
	ORM       string `json:"orm"`
}

// NewStack builds a Stack from any casing ("Gin", "Postgres", "GORM"). An
// empty orm means "none".
func NewStack(framework, database, orm string) Stack {
	if orm == "" {
		orm = "none"
	}
	return Stack{
		Version:   1,
		Framework: strings.ToLower(framework),
		Database:  strings.ToLower(database),
		ORM:       strings.ToLower(orm),
	}
}

// Marshal renders the stack as the content of .layrgo.json.
func (s Stack) Marshal() string {
	b, _ := json.MarshalIndent(s, "", "  ")
	return string(b) + "\n"
}

// Validate reports values Layrgo does not support, wrapping ErrRetired.
func (s Stack) Validate() error {
	var bad []string
	if !slices.Contains(frameworks, s.Framework) {
		bad = append(bad, fmt.Sprintf("framework %q", s.Framework))
	}
	if !slices.Contains(databases, s.Database) {
		bad = append(bad, fmt.Sprintf("database %q", s.Database))
	}
	if !slices.Contains(orms, s.ORM) {
		bad = append(bad, fmt.Sprintf("orm %q", s.ORM))
	}
	if len(bad) > 0 {
		return fmt.Errorf("this project uses %s, which %w", strings.Join(bad, ", "), ErrRetired)
	}
	return nil
}

// ErrAdopted is returned for a repository set up with "layrgo adopt": Layrgo
// didn't generate its code, so it has no stack to generate more for.
var ErrAdopted = errors.New("this repository was set up with layrgo adopt; this command only works in projects made with layrgo init")

// LoadStack reads the stack from layrgo.yaml (projects made with SDD), then
// .layrgo.json.
func LoadStack(root string) (Stack, error) {
	if cfg, ok, err := LoadConfig(root); err != nil {
		return Stack{}, err
	} else if ok && cfg.Adopted {
		return Stack{}, ErrAdopted
	} else if ok {
		return cfg.Stack(), nil
	}

	b, err := os.ReadFile(filepath.Join(root, StackFile))
	if errors.Is(err, os.ErrNotExist) {
		return Stack{}, fmt.Errorf("found neither %s nor %s; run this from the root of a project made with layrgo init", ConfigFile, StackFile)
	}
	if err != nil {
		return Stack{}, fmt.Errorf("read %s: %w", StackFile, err)
	}

	var raw Stack
	if err := json.Unmarshal(b, &raw); err != nil {
		return Stack{}, fmt.Errorf("read %s: %w", StackFile, err)
	}
	stack := NewStack(raw.Framework, raw.Database, raw.ORM)
	stack.Version = raw.Version
	if err := stack.Validate(); err != nil {
		return Stack{}, fmt.Errorf("%s: %w", StackFile, err)
	}
	return stack, nil
}

// ModulePath returns the module path declared in go.mod, or "".
func ModulePath(gomod []byte) string {
	for _, line := range strings.Split(string(gomod), "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(stripComment(line)), "module "); ok {
			return strings.Trim(strings.TrimSpace(rest), `"`)
		}
	}
	return ""
}

// requiredModules lists the module paths in go.mod's require directives.
func requiredModules(gomod []byte) []string {
	var mods []string
	inBlock := false
	for _, line := range strings.Split(string(gomod), "\n") {
		line = strings.TrimSpace(stripComment(line))
		switch {
		case line == "":
		case line == "require (":
			inBlock = true
		case inBlock && line == ")":
			inBlock = false
		case inBlock:
			mods = append(mods, strings.Fields(line)[0])
		case strings.HasPrefix(line, "require "):
			if f := strings.Fields(strings.TrimPrefix(line, "require ")); len(f) > 0 {
				mods = append(mods, f[0])
			}
		}
	}
	return mods
}

func stripComment(s string) string {
	if i := strings.Index(s, "//"); i >= 0 {
		return s[:i]
	}
	return s
}
