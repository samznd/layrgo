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

	"github.com/samznd/layrgo/v2/internal/fileutil"
	"github.com/samznd/layrgo/v2/internal/fullstack"
	"github.com/samznd/layrgo/v2/internal/project"
	"github.com/samznd/layrgo/v2/internal/textdiff"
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
	Files  []File `json:"files"`
	DryRun bool   `json:"dry_run,omitempty"`
}

// File is the outcome for one agent file.
type File struct {
	Path   string `json:"path"`
	Status string `json:"status"`           // Created, Updated, Unchanged or Kept
	Backup string `json:"backup,omitempty"` // where the old content went
	Diff   string `json:"diff,omitempty"`   // dry runs only
}

// Changed reports whether any file was, or would be, written.
func (r *Result) Changed() bool {
	for _, f := range r.Files {
		if f.Status != Unchanged && f.Status != Kept {
			return true
		}
	}
	return false
}

// Update renders the agent files for the project's stack and writes the ones
// that differ, backing up the old content of each file it replaces.
//
// It also brings the workflow skills up to date. In a repository set up with
// "layrgo adopt", whose AGENTS.md has only Layrgo's section, the skills are
// all it updates.
func Update(opts Options) (*Result, error) {
	res := &Result{DryRun: opts.DryRun}
	cfg, ok, err := loadConfig(opts.Root, opts.Config)
	if err != nil {
		return nil, err
	}
	if !ok || !cfg.Adopted {
		files, err := render(opts.Root, opts.Config)
		if err != nil {
			return nil, err
		}
		for _, f := range files {
			change, err := update(opts, f)
			if err != nil {
				return nil, err
			}
			res.Files = append(res.Files, change)
		}
	}
	skillFiles, err := refreshSkills(opts.Root, opts.DryRun)
	if err != nil {
		return nil, err
	}
	res.Files = append(res.Files, skillFiles...)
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

// render returns the agent files for the project at root.
func render(root string, cfg *project.Config) ([]fullstack.File, error) {
	if isFullStack(root) {
		return renderFullStack(root, cfg)
	}
	if _, err := os.Stat(filepath.Join(root, "go.mod")); err == nil {
		return nil, errLayered
	}
	return nil, errors.New("no Layrgo project here; run this from the root of one (the folder with backend/ and api/)")
}

func renderFullStack(root string, override *project.Config) ([]fullstack.File, error) {
	gomod, err := os.ReadFile(filepath.Join(root, "backend", "go.mod"))
	if err != nil {
		return nil, err
	}
	module := project.ModulePath(gomod)
	name, ok := strings.CutSuffix(module, "/backend")
	if !ok || name == "" {
		return nil, fmt.Errorf("backend/go.mod declares module %q; a Layrgo full-stack project's is <name>/backend", module)
	}
	stack, err := project.LoadStack(root)
	if err != nil {
		return nil, err
	}
	cfg, hasConfig, err := loadConfig(root, override)
	if err != nil {
		return nil, err
	}
	apps := cfg.Apps
	if !hasConfig {
		if apps, err = fullstack.DetectApps(root); err != nil {
			return nil, err
		}
	}
	o := fullstack.Options{
		Name:         name,
		Framework:    stack.Framework,
		Database:     stack.Database,
		Frontend:     fullstack.DetectFrontend(root),
		Dashboard:    fullstack.DetectDashboard(root),
		Apps:         apps,
		SharedFolder: fullstack.HasSharedFolder(root),
		SDD:          hasConfig && cfg.SDD.Enabled,
		Guided:       hasConfig && cfg.SDD.Enabled && cfg.SDD.Mode == "guided",
		Tracked:      hasConfig && cfg.SDD.Enabled && cfg.Tracked(),
	}
	fs, err := fullstack.AgentFiles(o)
	if err != nil {
		return nil, err
	}
	return fs, nil
}

// errLayered refuses a project with the layered layout, which this Layrgo no
// longer makes or updates.
var errLayered = fmt.Errorf("this is a layered project, which %w", project.ErrRetired)

func update(opts Options, f fullstack.File) (File, error) {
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
