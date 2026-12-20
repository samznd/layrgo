// Package adopt sets up an existing repository for the Layrgo workflow. It
// only adds: a file that exists is never overwritten, and AGENTS.md and
// CLAUDE.md gain a marked section at the end.
package adopt

import (
	"bytes"
	_ "embed"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"
	"strings"

	"github.com/samznd/layrgo/v2/internal/fileutil"
	"github.com/samznd/layrgo/v2/internal/project"
	"github.com/samznd/layrgo/v2/internal/textdiff"
	"github.com/samznd/layrgo/v2/internal/workflow"
	"github.com/samznd/layrgo/v2/skills"
)

//go:embed files/section.md
var section string

//go:embed files/constitution.md
var constitution string

const (
	sectionBegin = "<!-- layrgo:begin -->"
	sectionEnd   = "<!-- layrgo:end -->"

	skillsDir       = ".agents/skills"
	claudeSkillsDir = ".claude/skills"
)

// What Adopt did, or would do, to one path.
const (
	Created   = "created"
	Extended  = "extended"  // a section was added at the end
	Linked    = "linked"    // a link to the skill was made
	Unchanged = "unchanged" // already as it should be
	Kept      = "kept"      // it exists with other content, and was left alone
)

// Options are the inputs of Adopt.
type Options struct {
	Root   string
	Name   string          // defaults to the folder's name
	Checks []project.Check // required the first time
	Agents []string
	DryRun bool
	// LayrgoRef is the Layrgo version the CI workflow runs; empty means
	// "latest".
	LayrgoRef string

	// copySkills forces a copy instead of a link (tests).
	copySkills bool
}

// Result is what Adopt did. Its JSON form is the --json output.
type Result struct {
	Files  []File `json:"files"`
	DryRun bool   `json:"dry_run,omitempty"`
	// Hook is what happened to the commit-msg hook, when it was set up.
	Hook *File `json:"hook,omitempty"`
	// Tried is how each check given went when it was run once, at adoption.
	Tried []Tried `json:"tried,omitempty"`
}

// Tried is the result of running one check once: passed, failed or
// inconclusive (the command couldn't be run).
type Tried struct {
	Name   string `json:"name"`
	Result string `json:"result"`
}

// File is the outcome for one path.
type File struct {
	Path   string `json:"path"`
	Status string `json:"status"`
	Diff   string `json:"diff,omitempty"` // dry runs of an extended file
}

// Changed reports whether anything was, or would be, written.
func (r *Result) Changed() bool {
	for _, f := range r.Files {
		if f.Status != Unchanged && f.Status != Kept {
			return true
		}
	}
	return false
}

// step is one planned change. Everything is planned before anything is
// written, so a problem is found while the repository is still untouched.
type step struct {
	File
	content []byte // for Created and Extended
	old     []byte // for Extended: what it was planned against
	target  string // for Linked
}

// Adopt sets up the repository at opts.Root.
func Adopt(opts Options) (*Result, error) {
	steps, err := plan(opts)
	if err != nil {
		return nil, err
	}
	res := &Result{DryRun: opts.DryRun}
	for _, s := range steps {
		if opts.DryRun {
			if s.Status == Extended {
				s.Diff = textdiff.Unified(s.Path, string(s.old), string(s.content))
			}
		} else if err := apply(opts.Root, s); err != nil {
			return nil, fmt.Errorf("%s: %w. Nothing was overwritten; fix this and run layrgo adopt again", s.Path, err)
		}
		res.Files = append(res.Files, s.File)
	}
	return res, nil
}

func plan(opts Options) ([]step, error) {
	if err := checkRoot(opts.Root); err != nil {
		return nil, err
	}
	cfg, exists, err := project.LoadConfig(opts.Root)
	if err != nil {
		return nil, err
	}
	switch {
	case exists && !cfg.Adopted:
		return nil, errors.New("this project was made with layrgo init, which already set up its workflow")
	case exists && len(opts.Checks) > 0:
		return nil, fmt.Errorf("%s already lists this repository's checks; edit it to change them", project.ConfigFile)
	case !exists:
		if _, err := os.Lstat(filepath.Join(opts.Root, project.StackFile)); err == nil {
			// layrgo.yaml would take over from .layrgo.json and lose the stack.
			return nil, fmt.Errorf("this project was made with layrgo init (it has %s); layrgo adopt doesn't support those yet", project.StackFile)
		}
		if cfg, err = newConfig(opts); err != nil {
			return nil, err
		}
	}

	p := &planner{opts: opts}
	p.file("specs/constitution.md", constitution)
	for _, name := range skills.Adopted {
		p.skill(skillsDir, name)
	}
	p.section("AGENTS.md", "# "+cfg.Name+"\n\n")
	if cfg.HasAgent("claude") {
		p.claude()
	}
	ref := opts.LayrgoRef
	if ref == "" {
		ref = "latest"
	}
	p.file(workflow.CIFile, workflow.CIWorkflow(ref))
	// Last, so the repository counts as adopted only once the rest is there.
	if exists {
		p.add(step{File: File{Path: project.ConfigFile, Status: Unchanged}})
	} else {
		p.file(project.ConfigFile, cfg.Marshal())
	}
	return p.steps, p.err
}

func checkRoot(root string) error {
	top, err := workflow.Git{Root: root}.TopLevel()
	if err != nil {
		return errors.New("this isn't a Git repository; run layrgo adopt from the root of one")
	}
	a, errA := os.Stat(root)
	b, errB := os.Stat(filepath.FromSlash(top))
	if errA != nil || errB != nil || !os.SameFile(a, b) {
		return fmt.Errorf("run layrgo adopt from the root of the repository, %s", top)
	}
	return nil
}

func newConfig(opts Options) (project.Config, error) {
	name := opts.Name
	if name == "" {
		abs, err := filepath.Abs(opts.Root)
		if err != nil {
			return project.Config{}, err
		}
		name = filepath.Base(abs)
	}
	if strings.ContainsAny(name, "\r\n") {
		return project.Config{}, errors.New("the name must be one line")
	}
	if len(opts.Checks) == 0 {
		return project.Config{}, errors.New(`say how to check a change, e.g. --check "test=go test ./..."`)
	}
	for _, c := range opts.Checks {
		if strings.ContainsAny(c.Run, "\r\n") {
			return project.Config{}, fmt.Errorf("the command of check %q must be one line", c.Name)
		}
	}
	cfg := project.Config{
		Version: project.ConfigVersion,
		Name:    name,
		SDD:     project.SDD{Enabled: true, Mode: "standard"},
		Agents:  opts.Agents,
		Adopted: true,
		Checks:  opts.Checks,
	}
	return cfg, cfg.Validate()
}

// planner collects steps, and the first error.
type planner struct {
	opts  Options
	steps []step
	err   error
}

func (p *planner) add(s step) { p.steps = append(p.steps, s) }

func (p *planner) abs(rel string) string {
	return filepath.Join(p.opts.Root, filepath.FromSlash(rel))
}

// read returns a file's content, or nil when there's nothing at rel.
func (p *planner) read(rel string) []byte {
	if p.err != nil {
		return nil
	}
	if p.err = fileutil.CheckInside(p.opts.Root, filepath.FromSlash(rel)); p.err != nil {
		return nil
	}
	b, err := os.ReadFile(p.abs(rel))
	if errors.Is(err, fs.ErrNotExist) {
		return nil
	}
	if err != nil {
		p.err = err
	}
	if b == nil {
		b = []byte{} // it exists, and is empty
	}
	return b
}

// file creates rel, unless it exists.
func (p *planner) file(rel, content string) {
	old := p.read(rel)
	status := Kept
	switch {
	case old == nil:
		status = Created
	case string(normalize(old)) == content:
		status = Unchanged
	}
	p.add(step{File: File{Path: rel, Status: status}, content: []byte(content)})
}

// skill copies one skill into dir.
func (p *planner) skill(dir, skill string) {
	err := fs.WalkDir(skills.FS(), skill, func(name string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		b, err := fs.ReadFile(skills.FS(), name)
		if err == nil {
			p.file(path.Join(dir, name), string(b))
		}
		return err
	})
	if p.err == nil {
		p.err = err
	}
}

// section adds the marked section to the end of rel, or creates rel with it.
func (p *planner) section(rel, heading string) {
	old := p.read(rel)
	block := sectionBegin + "\n" + section + sectionEnd + "\n"
	switch {
	case old == nil:
		p.add(step{File: File{Path: rel, Status: Created}, content: []byte(heading + block)})
		return
	case bytes.Contains(old, []byte(sectionBegin)):
		p.add(step{File: File{Path: rel, Status: Unchanged}})
		return
	}

	sep := "\n\n"
	switch {
	case len(old) == 0:
		sep = ""
	case bytes.HasSuffix(old, []byte("\n")):
		sep = "\n"
	}
	added := sep + block
	if bytes.Contains(old, []byte("\r\n")) {
		added = strings.ReplaceAll(added, "\n", "\r\n")
	}
	content := append(append([]byte{}, old...), added...)
	p.add(step{File: File{Path: rel, Status: Extended}, content: content, old: old})
}

// claude makes Claude Code see the instructions and the skill.
func (p *planner) claude() {
	old := p.read("CLAUDE.md")
	switch {
	case old == nil:
		p.file("CLAUDE.md", "@AGENTS.md\n")
	case importsAgents(old), sameFile(p.abs("CLAUDE.md"), p.abs("AGENTS.md")):
		p.add(step{File: File{Path: "CLAUDE.md", Status: Unchanged}})
	default:
		p.section("CLAUDE.md", "")
	}
	if p.err != nil {
		return
	}

	if sameFile(p.abs(claudeSkillsDir), p.abs(skillsDir)) {
		return // the whole folder is linked already
	}
	if p.err = fileutil.CheckInside(p.opts.Root, filepath.FromSlash(claudeSkillsDir)); p.err != nil {
		return
	}
	for _, name := range skills.Adopted {
		p.claudeSkill(name)
	}
}

// claudeSkill links one skill, next to any skills the repository already has.
func (p *planner) claudeSkill(name string) {
	link := path.Join(claudeSkillsDir, name)
	target := filepath.Join("..", "..", filepath.FromSlash(skillsDir), name)
	info, err := os.Lstat(p.abs(link))
	switch {
	case errors.Is(err, fs.ErrNotExist):
		if p.opts.copySkills || runtime.GOOS == "windows" {
			p.skill(claudeSkillsDir, name) // links aren't dependable there
			return
		}
		p.add(step{File: File{Path: link, Status: Linked}, target: target})
	case err != nil:
		p.err = err
	case info.Mode()&os.ModeSymlink != 0:
		status := Kept
		if got, _ := os.Readlink(p.abs(link)); got == target {
			status = Unchanged
		}
		p.add(step{File: File{Path: link, Status: status}})
	default:
		p.skill(claudeSkillsDir, name)
	}
}

// importsAgents reports whether a CLAUDE.md pulls in AGENTS.md.
func importsAgents(b []byte) bool {
	for _, line := range strings.Split(string(b), "\n") {
		if f := strings.TrimSpace(line); f == "@AGENTS.md" || f == "@./AGENTS.md" {
			return true
		}
	}
	return false
}

func sameFile(a, b string) bool {
	ia, errA := os.Stat(a)
	ib, errB := os.Stat(b)
	return errA == nil && errB == nil && os.SameFile(ia, ib)
}

func normalize(b []byte) []byte { return bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n")) }

func apply(root string, s step) error {
	dst := filepath.Join(root, filepath.FromSlash(s.Path))
	switch s.Status {
	case Created:
		return fileutil.CreateNew(dst, s.content)
	case Extended:
		now, err := os.ReadFile(dst)
		if err != nil {
			return err
		}
		if !bytes.Equal(now, s.old) {
			return errors.New("it changed while layrgo adopt ran")
		}
		return fileutil.WriteAtomic(dst, s.content)
	case Linked:
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		return os.Symlink(s.target, dst)
	}
	return nil
}
