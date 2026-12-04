// Package sdd writes the spec-driven development layer of a generated
// project: layrgo.yaml, specs/, the skills in .agents/skills and the files
// that point each agent to them. It only adds files; it never edits what the
// API layer writes, so a project made without SDD is unchanged by it.
package sdd

import (
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"runtime"

	"github.com/samznd/layrgo/internal/fileutil"
	"github.com/samznd/layrgo/internal/fullstack"
	"github.com/samznd/layrgo/internal/project"
	"github.com/samznd/layrgo/internal/templates"
	"github.com/samznd/layrgo/skills"
)

// SkillsDir is where a project keeps its skills, the one canonical copy.
const SkillsDir = ".agents/skills"

// claudeSkillsLink is where Claude Code looks for skills. It is a symlink to
// SkillsDir (verified with Claude Code 2.1.333), or a copy where symlinks
// aren't dependable (Windows).
const claudeSkillsLink = ".claude/skills"

// copyMarker sits in a copied skills folder, so nobody edits the copy.
const copyMarker = "GENERATED.md"

// Options are the inputs of Write.
type Options struct {
	Root   string         // project root
	Module string         // Go module name
	Config project.Config // what goes in layrgo.yaml; SDD must be enabled

	// OnFileCreated is called with each written path, relative to Root.
	OnFileCreated func(rel string)

	// copySkills forces a copy instead of the Claude Code symlink (tests).
	copySkills bool
}

// Write adds the SDD layer to the project at opts.Root.
func Write(opts Options) error {
	c := opts.Config
	if !c.SDD.Enabled {
		return errors.New("sdd.Write called for a project without SDD")
	}
	if err := c.Validate(); err != nil {
		return err
	}

	specs, err := specFiles(opts.Module, c)
	if err != nil {
		return err
	}
	files := append([]templates.GeneratedFile{{Rel: project.ConfigFile, Content: c.Marshal()}}, specs...)
	files = append(files, templates.GeneratedFile{Rel: "specs/features/.gitkeep", Content: ""})

	for _, f := range files {
		if err := opts.write(f.Rel, f.Content); err != nil {
			return err
		}
	}

	for _, name := range SkillNames(c) {
		if err := opts.copySkill(name, SkillsDir); err != nil {
			return err
		}
	}

	if c.HasAgent("claude") {
		if err := opts.linkClaudeSkills(c); err != nil {
			return err
		}
	}
	// Cursor finds .agents/skills itself (verified with Cursor 3.24.18), and
	// Codex is pointed to it by AGENTS.md, so neither needs extra files.
	return nil
}

// specFiles renders the constitution and architecture docs for the
// project's shape.
func specFiles(module string, c project.Config) ([]templates.GeneratedFile, error) {
	if fullstack.IsFullStackShape(c.Backend.Architecture) {
		fs, err := fullstack.SpecFiles(fullstack.OptionsFromConfig(c))
		if err != nil {
			return nil, err
		}
		out := make([]templates.GeneratedFile, 0, len(fs))
		for _, f := range fs {
			out = append(out, templates.GeneratedFile{Rel: f.Rel, Content: f.Content})
		}
		return out, nil
	}

	constitution, err := templates.ConstitutionFile()
	if err != nil {
		return nil, err
	}
	overview, err := templates.OverviewFile(module, c.Backend.Framework, c.Backend.Database, c.Backend.ORM)
	if err != nil {
		return nil, err
	}
	return []templates.GeneratedFile{
		{Rel: "specs/constitution.md", Content: constitution},
		{Rel: "specs/architecture/overview.md", Content: overview},
	}, nil
}

// SkillNames lists the skills a project gets: the workflow skills, then the
// context skills for its shape.
func SkillNames(c project.Config) []string {
	names := append([]string{}, skills.Workflow...)
	if !fullstack.IsFullStackShape(c.Backend.Architecture) {
		return append(names, skills.APIContext)
	}
	names = append(names, skills.BackendContext)
	if c.Frontend.Framework == "vite" {
		names = append(names, skills.FrontendContext)
	}
	return names
}

func (o Options) write(rel, content string) error {
	if err := fileutil.CreateFile(filepath.Join(o.Root, filepath.FromSlash(rel)), content); err != nil {
		return fmt.Errorf("create %s: %w", rel, err)
	}
	if o.OnFileCreated != nil {
		o.OnFileCreated(rel)
	}
	return nil
}

// copySkill copies one embedded skill folder to dir/name.
func (o Options) copySkill(name, dir string) error {
	return fs.WalkDir(skills.FS(), name, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			return nil
		}
		b, err := fs.ReadFile(skills.FS(), p)
		if err != nil {
			return err
		}
		return o.write(path.Join(dir, p), string(b))
	})
}

func (o Options) linkClaudeSkills(c project.Config) error {
	dst := filepath.Join(o.Root, filepath.FromSlash(claudeSkillsLink))
	target := filepath.Join("..", filepath.FromSlash(SkillsDir))

	if info, err := os.Lstat(dst); err == nil {
		if info.Mode()&os.ModeSymlink != 0 {
			if got, _ := os.Readlink(dst); got == target {
				return nil // already linked, e.g. init --force into a project
			}
		}
		return fmt.Errorf("%s already exists; remove it, or leave claude out of --agents", claudeSkillsLink)
	}

	if !o.copySkills && runtime.GOOS != "windows" {
		if err := os.MkdirAll(filepath.Dir(dst), 0o755); err != nil {
			return err
		}
		if err := os.Symlink(target, dst); err == nil {
			if o.OnFileCreated != nil {
				o.OnFileCreated(claudeSkillsLink + " -> " + path.Join("..", SkillsDir))
			}
			return nil
		}
		// Fall through to a copy where symlinks aren't allowed.
	}

	for _, name := range SkillNames(c) {
		if err := o.copySkill(name, claudeSkillsLink); err != nil {
			return err
		}
	}
	return o.write(path.Join(claudeSkillsLink, copyMarker),
		"# Generated copy\n\nThese skills are a copy of `"+SkillsDir+"`, made because symlinks aren't\n"+
			"dependable on this system. Edit the skills in `"+SkillsDir+"`, then copy them\nhere again.\n")
}
