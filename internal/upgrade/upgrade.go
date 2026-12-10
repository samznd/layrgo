// Package upgrade moves a project made by "layrgo init" in v1.7 or v1.8, with
// spec-driven development on, to the workflow whose state "layrgo spec" keeps:
// checks in layrgo.yaml, a state.yaml for every feature, the sdd-minimal and
// sdd-standard skills, and agent instructions that name them.
//
// Everything is planned before anything is written, and it runs only on a
// clean Git working tree, so the upgrade is one diff to review or undo. It
// makes no backup files for that reason.
package upgrade

import (
	"bytes"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/samznd/layrgo/internal/agents"
	"github.com/samznd/layrgo/internal/fileutil"
	"github.com/samznd/layrgo/internal/fullstack"
	"github.com/samznd/layrgo/internal/project"
	"github.com/samznd/layrgo/internal/workflow"
	"github.com/samznd/layrgo/skills"
)

const (
	skillsDir       = ".agents/skills"
	claudeSkillsDir = ".claude/skills"
	copyMarker      = "GENERATED.md" // in a .claude/skills copy made by init
)

// What happened, or would happen, to a file or skill.
const (
	Created   = "created"
	Updated   = "updated"
	Removed   = "removed"
	Unchanged = "unchanged"
	Kept      = "kept" // edited by hand, so left alone
)

// Options are the inputs of Workflow.
type Options struct {
	Root   string
	Checks []project.Check // instead of the defaults for the project's shape
	DryRun bool
	Now    time.Time // for tests; zero means now
}

// Result is what Workflow did. Its JSON form is the --json output.
type Result struct {
	DryRun   bool                        `json:"dry_run,omitempty"`
	Config   string                      `json:"config"` // Updated or Unchanged
	Checks   []project.Check             `json:"checks"`
	Features []workflow.FeatureMigration `json:"features"`
	Skills   []Skill                     `json:"skills"`
	Agents   []agents.File               `json:"agent_files"`
}

// Skill is the outcome for one skill folder.
type Skill struct {
	Path   string `json:"path"`
	Status string `json:"status"`
}

// Changed reports whether anything was, or would be, written.
func (r *Result) Changed() bool {
	if r.Config != Unchanged {
		return true
	}
	for _, f := range r.Features {
		if f.Outcome == workflow.Migrated {
			return true
		}
	}
	for _, s := range r.Skills {
		if s.Status != Unchanged && s.Status != Kept {
			return true
		}
	}
	for _, f := range r.Agents {
		if f.Status != agents.Unchanged {
			return true
		}
	}
	return false
}

// Left lists the features that couldn't be moved.
func (r *Result) Left() []workflow.FeatureMigration {
	var out []workflow.FeatureMigration
	for _, f := range r.Features {
		if f.Outcome == workflow.Left {
			out = append(out, f)
		}
	}
	return out
}

// DefaultChecks are the checks a project of this shape gets. Full-stack
// projects leave out the browser tests, which need the app running.
func DefaultChecks(c project.Config) []project.Check {
	if fullstack.IsFullStackShape(c.Backend.Architecture) {
		return []project.Check{
			{Name: "generated", Run: "make check-generated"},
			{Name: "lint", Run: "make lint"},
			{Name: "test", Run: "make test"},
		}
	}
	return []project.Check{
		{Name: "build", Run: "go build ./..."},
		{Name: "test", Run: "go test ./..."},
	}
}

// Workflow upgrades the project at opts.Root, or with DryRun reports what it
// would do.
func Workflow(opts Options) (*Result, error) {
	if opts.Now.IsZero() {
		opts.Now = time.Now().UTC()
	}
	old, cfg, err := loadConfig(opts)
	if err != nil {
		return nil, err
	}
	if err := checkClean(opts.Root); err != nil {
		return nil, err
	}

	res := &Result{DryRun: opts.DryRun, Config: Unchanged, Checks: cfg.Checks}
	newConfig := []byte(cfg.Marshal())
	if !bytes.Equal(newConfig, old) {
		res.Config = Updated
	}

	m, err := workflow.MigrateFeatures(opts.Root, cfg, opts.Now)
	if err != nil {
		return nil, err
	}
	res.Features = m.Features

	p := &planner{root: opts.Root}
	p.skills(skillsDir)
	if claudeCopy(opts.Root) {
		p.skills(claudeSkillsDir)
	}
	if p.err != nil {
		return nil, p.err
	}
	res.Skills = p.result

	// The agent files say what layrgo.yaml will say.
	agentOpts := agents.Options{Root: opts.Root, DryRun: true, Config: &cfg, NoBackup: true}
	planned, err := agents.Update(agentOpts)
	if err != nil {
		return nil, err
	}
	for i := range planned.Files {
		planned.Files[i].Diff = ""
	}
	res.Agents = planned.Files
	if opts.DryRun {
		return res, nil
	}

	// Write: features first, the config last, so an interrupted run is found
	// unfinished and can be run again once the tree is restored.
	if err := workflow.ApplyWrites(opts.Root, m.Writes); err != nil {
		return nil, fmt.Errorf("%w. Undo what was written with \"git checkout -- . && git clean -fd specs\", then run it again", err)
	}
	if err := p.apply(); err != nil {
		return nil, err
	}
	agentOpts.DryRun = false
	if _, err := agents.Update(agentOpts); err != nil {
		return nil, err
	}
	if res.Config == Updated {
		if err := fileutil.WriteAtomic(filepath.Join(opts.Root, project.ConfigFile), newConfig); err != nil {
			return nil, err
		}
	}
	return res, nil
}

// loadConfig returns layrgo.yaml as it is, and as it will be.
func loadConfig(opts Options) ([]byte, project.Config, error) {
	old, err := os.ReadFile(filepath.Join(opts.Root, project.ConfigFile))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, project.Config{}, errors.New("there's no layrgo.yaml here. Run this from the root of a project made by layrgo init with spec-driven development on")
	}
	if err != nil {
		return nil, project.Config{}, err
	}
	cfg, err := project.ParseConfig(old)
	if err != nil {
		return nil, project.Config{}, err
	}
	switch {
	case cfg.Adopted:
		return nil, project.Config{}, errors.New("this repository was set up with layrgo adopt, so it already uses this workflow")
	case !cfg.SDD.Enabled:
		return nil, project.Config{}, errors.New("this project doesn't use spec-driven development (sdd.enabled is false), so it has no workflow to upgrade")
	}
	cfg.SDD.Workflow = project.WorkflowTracked
	switch {
	case len(opts.Checks) > 0:
		cfg.Checks = opts.Checks
	case len(cfg.Checks) == 0:
		cfg.Checks = DefaultChecks(cfg)
	}
	if err := cfg.Validate(); err != nil {
		return nil, project.Config{}, fmt.Errorf("%s: %w", project.ConfigFile, err)
	}
	return old, cfg, nil
}

func checkClean(root string) error {
	g := workflow.Git{Root: root}
	top, err := g.TopLevel()
	if err != nil {
		return errors.New("this project isn't in a Git repository. Commit it to one first, so the upgrade can be reviewed and undone")
	}
	a, errA := os.Stat(root)
	b, errB := os.Stat(filepath.FromSlash(top))
	if errA != nil || errB != nil || !os.SameFile(a, b) {
		return fmt.Errorf("run this from the root of the repository, %s", top)
	}
	if _, err := g.Head(); err != nil {
		return errors.New("the repository has no commits yet. Commit the project first, so the upgrade can be reviewed and undone")
	}
	dirty, err := g.Uncommitted()
	if err != nil {
		return err
	}
	if len(dirty) > 0 {
		more := ""
		if len(dirty) > 5 {
			dirty, more = dirty[:5], fmt.Sprintf(" and %d more", len(dirty)-5)
		}
		return fmt.Errorf("there are uncommitted changes (%s%s). Commit or stash them first, so the upgrade is one change you can review or undo", strings.Join(dirty, ", "), more)
	}
	return nil
}

// claudeCopy reports whether .claude/skills is a copy that init made, rather
// than a link to .agents/skills.
func claudeCopy(root string) bool {
	info, err := os.Lstat(filepath.Join(root, filepath.FromSlash(claudeSkillsDir)))
	if err != nil || info.Mode()&os.ModeSymlink != 0 || !info.IsDir() {
		return false
	}
	_, err = os.Stat(filepath.Join(root, filepath.FromSlash(claudeSkillsDir), copyMarker))
	return err == nil
}

type planner struct {
	root   string
	result []Skill
	remove []string          // skill folders to delete
	create map[string][]byte // files to write
	err    error
}

// skills plans the skill changes in dir: the old workflow skills go, unless
// edited; the new ones come.
func (p *planner) skills(dir string) {
	if p.create == nil {
		p.create = map[string][]byte{}
	}
	for _, name := range skills.Workflow {
		rel := path.Join(dir, name)
		switch same, exists := p.matches(rel, name); {
		case !exists:
		case same:
			p.remove = append(p.remove, rel)
			p.result = append(p.result, Skill{Path: rel, Status: Removed})
		default:
			p.result = append(p.result, Skill{Path: rel, Status: Kept})
		}
	}
	for _, name := range skills.Adopted {
		rel := path.Join(dir, name)
		switch same, exists := p.matches(rel, name); {
		case !exists:
			p.err = errors.Join(p.err, fs.WalkDir(skills.FS(), name, func(f string, d fs.DirEntry, err error) error {
				if err != nil || d.IsDir() {
					return err
				}
				b, err := fs.ReadFile(skills.FS(), f)
				p.create[path.Join(dir, f)] = b
				return err
			}))
			p.result = append(p.result, Skill{Path: rel, Status: Created})
		case same:
			p.result = append(p.result, Skill{Path: rel, Status: Unchanged})
		default:
			p.result = append(p.result, Skill{Path: rel, Status: Kept})
		}
	}
}

// matches reports whether the folder rel holds exactly the embedded skill.
func (p *planner) matches(rel, name string) (same, exists bool) {
	dir := filepath.Join(p.root, filepath.FromSlash(rel))
	if _, err := os.Lstat(dir); err != nil {
		return false, false
	}
	want := map[string][]byte{}
	_ = fs.WalkDir(skills.FS(), name, func(f string, d fs.DirEntry, err error) error {
		if err == nil && !d.IsDir() {
			b, _ := fs.ReadFile(skills.FS(), f)
			want[strings.TrimPrefix(f, name+"/")] = b
		}
		return nil
	})
	got := 0
	err := filepath.WalkDir(dir, func(f string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		r, _ := filepath.Rel(dir, f)
		b, err := os.ReadFile(f)
		w, ok := want[filepath.ToSlash(r)]
		if err != nil || !ok || !bytes.Equal(bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")), w) {
			return fs.ErrInvalid
		}
		got++
		return nil
	})
	return err == nil && got == len(want), true
}

func (p *planner) apply() error {
	for _, rel := range p.remove {
		if err := os.RemoveAll(filepath.Join(p.root, filepath.FromSlash(rel))); err != nil {
			return err
		}
	}
	files := make([]string, 0, len(p.create))
	for f := range p.create {
		files = append(files, f)
	}
	slices.Sort(files)
	for _, f := range files {
		if err := fileutil.CreateNew(filepath.Join(p.root, filepath.FromSlash(f)), p.create[f]); err != nil {
			return fmt.Errorf("%s: %w", f, err)
		}
	}
	return nil
}
