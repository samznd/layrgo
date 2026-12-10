// Package agents rewrites the instruction files for AI coding agents
// (AGENTS.md, CLAUDE.md, GEMINI.md and .github/copilot-instructions.md) in an
// existing project, so projects made by an older Layrgo get the current
// instructions. It never discards a file's old content: a changed file is
// backed up next to it first.
package agents

import (
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/samznd/layrgo/internal/fileutil"
	"github.com/samznd/layrgo/internal/fullstack"
	"github.com/samznd/layrgo/internal/project"
	"github.com/samznd/layrgo/internal/templates"
	"github.com/samznd/layrgo/internal/textdiff"
)

// What Update did, or would do, to one file.
const (
	Created   = "created"
	Updated   = "updated"
	Unchanged = "unchanged"
)

// Options are the inputs of Update.
type Options struct {
	Root   string // the project root, the directory with go.mod
	DryRun bool   // report the changes and diffs; write nothing

	// Config, when set, is used instead of the project's layrgo.yaml: the
	// configuration "layrgo update workflow" is about to write.
	Config *project.Config
	// NoBackup replaces files without backing them up, for a caller that
	// made sure Git has their old content.
	NoBackup bool
}

// Result is what Update did. Its JSON form is the --json output.
type Result struct {
	Files            []File `json:"files"`
	DryRun           bool   `json:"dry_run,omitempty"`
	StackFileWritten bool   `json:"stack_file_written,omitempty"`
}

// File is the outcome for one agent file.
type File struct {
	Path   string `json:"path"`
	Status string `json:"status"`           // Created, Updated or Unchanged
	Backup string `json:"backup,omitempty"` // where the old content went
	Diff   string `json:"diff,omitempty"`   // dry runs only
}

// Changed reports whether any file was, or would be, written.
func (r *Result) Changed() bool {
	for _, f := range r.Files {
		if f.Status != Unchanged {
			return true
		}
	}
	return false
}

// Update renders the agent files for the project's stack and writes the ones
// that differ, backing up the old content of each file it replaces.
func Update(opts Options) (*Result, error) {
	files, detected, stack, err := render(opts.Root, opts.Config)
	if err != nil {
		return nil, err
	}

	res := &Result{DryRun: opts.DryRun}
	for _, f := range files {
		change, err := update(opts, f)
		if err != nil {
			return nil, err
		}
		res.Files = append(res.Files, change)
	}

	if detected && !opts.DryRun {
		if err := fileutil.CreateFile(filepath.Join(opts.Root, project.StackFile), stack.Marshal()); err != nil {
			return nil, err
		}
		res.StackFileWritten = true
	}
	return res, nil
}

// isFullStack reports whether root holds a modular-monolith project: the Go
// module in backend/, the contract in api/.
func isFullStack(root string) bool {
	for _, rel := range []string{"backend/go.mod", "api/openapi.yaml"} {
		if _, err := os.Stat(filepath.Join(root, filepath.FromSlash(rel))); err != nil {
			return false
		}
	}
	return true
}

// render returns the agent files for the project at root, and the stack it
// used, with detected set when the stack came from go.mod rather than a file.
func render(root string, cfg *project.Config) ([]templates.GeneratedFile, bool, project.Stack, error) {
	if isFullStack(root) {
		return renderFullStack(root, cfg)
	}
	return renderLayered(root, cfg)
}

func renderFullStack(root string, override *project.Config) ([]templates.GeneratedFile, bool, project.Stack, error) {
	gomod, err := os.ReadFile(filepath.Join(root, "backend", "go.mod"))
	if err != nil {
		return nil, false, project.Stack{}, err
	}
	module := project.ModulePath(gomod)
	name, ok := strings.CutSuffix(module, "/backend")
	if !ok || name == "" {
		return nil, false, project.Stack{}, fmt.Errorf("backend/go.mod declares module %q; a Layrgo full-stack project's is <name>/backend", module)
	}
	stack, detected, err := project.LoadStack(root, gomod)
	if err != nil {
		return nil, false, project.Stack{}, err
	}
	cfg, hasConfig, err := loadConfig(root, override)
	if err != nil {
		return nil, false, project.Stack{}, err
	}
	_, statErr := os.Stat(filepath.Join(root, "frontend", "package.json"))
	o := fullstack.Options{
		Name:      name,
		Framework: stack.Framework,
		Database:  stack.Database,
		Frontend:  statErr == nil,
		SDD:       hasConfig && cfg.SDD.Enabled,
		Guided:    hasConfig && cfg.SDD.Enabled && cfg.SDD.Mode == "guided",
		Tracked:   hasConfig && cfg.SDD.Enabled && cfg.Tracked(),
	}
	fs, err := fullstack.AgentFiles(o)
	if err != nil {
		return nil, false, project.Stack{}, err
	}
	out := make([]templates.GeneratedFile, 0, len(fs))
	for _, f := range fs {
		out = append(out, templates.GeneratedFile{Rel: f.Rel, Content: f.Content})
	}
	return out, detected, stack, nil
}

func renderLayered(root string, override *project.Config) ([]templates.GeneratedFile, bool, project.Stack, error) {
	gomod, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return nil, false, project.Stack{}, errors.New("no go.mod here; run this from the root of a Layrgo project")
	}
	module := project.ModulePath(gomod)
	if module == "" {
		return nil, false, project.Stack{}, errors.New("go.mod declares no module")
	}
	stack, detected, err := project.LoadStack(root, gomod)
	if err != nil {
		return nil, false, project.Stack{}, err
	}

	// An SDD project keeps the SDD section of AGENTS.md.
	cfg, hasConfig, err := loadConfig(root, override)
	if err != nil {
		return nil, false, project.Stack{}, err
	}
	sddOn := hasConfig && cfg.SDD.Enabled
	files, err := templates.AgentFiles(module, stack.Framework, stack.Database, stack.ORM, templates.AgentOptions{
		SDD:     sddOn,
		Guided:  sddOn && cfg.SDD.Mode == "guided",
		Tracked: sddOn && cfg.Tracked(),
	})
	return files, detected, stack, err
}

func update(opts Options, f templates.GeneratedFile) (File, error) {
	path := filepath.Join(opts.Root, filepath.FromSlash(f.Rel))
	change := File{Path: f.Rel}

	old, err := os.ReadFile(path)
	switch {
	case errors.Is(err, os.ErrNotExist):
		change.Status = Created
	case err != nil:
		return change, fmt.Errorf("read %s: %w", f.Rel, err)
	case string(old) == f.Content:
		change.Status = Unchanged
		return change, nil
	default:
		change.Status = Updated
	}

	if opts.DryRun {
		change.Diff = textdiff.Unified(f.Rel, string(old), f.Content)
		return change, nil
	}

	if change.Status == Updated && !opts.NoBackup {
		backup, err := freeBackupPath(path)
		if err != nil {
			return change, err
		}
		if err := os.WriteFile(backup, old, 0o644); err != nil {
			return change, fmt.Errorf("back up %s: %w", f.Rel, err)
		}
		rel, _ := filepath.Rel(opts.Root, backup)
		change.Backup = filepath.ToSlash(rel)
	}
	if err := fileutil.CreateFile(path, f.Content); err != nil {
		return change, err
	}
	return change, nil
}

// freeBackupPath returns path.bak, or path.bak.2, path.bak.3, ... when that is
// taken, so an earlier backup is never overwritten.
func freeBackupPath(path string) (string, error) {
	for n := 1; n < 100; n++ {
		candidate := path + ".bak"
		if n > 1 {
			candidate = fmt.Sprintf("%s.bak.%d", path, n)
		}
		if _, err := os.Stat(candidate); errors.Is(err, os.ErrNotExist) {
			return candidate, nil
		}
	}
	return "", fmt.Errorf("too many backups of %s; delete some", filepath.Base(path))
}

func loadConfig(root string, override *project.Config) (project.Config, bool, error) {
	if override != nil {
		return *override, true, nil
	}
	return project.LoadConfig(root)
}
