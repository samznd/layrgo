package scaffold

import (
	"path/filepath"
	"strings"

	"github.com/samznd/layrgo/internal/fileutil"
	"github.com/samznd/layrgo/internal/fullstack"
	"github.com/samznd/layrgo/internal/project"
	"github.com/samznd/layrgo/internal/sdd"
)

// isFullStack reports whether cfg asks for a modular-monolith project, which
// the fullstack generator makes (with or without the frontend).
func isFullStack(cfg Config) bool {
	return fullstack.IsFullStackShape(strings.ToLower(cfg.Architecture))
}

func fullStackOptions(cfg Config) fullstack.Options {
	return fullstack.Options{
		Name:      cfg.ProjectName,
		Framework: strings.ToLower(cfg.Framework),
		Database:  strings.ToLower(cfg.Database),
		Frontend:  strings.ToLower(cfg.Frontend) == "vite",
		SDD:       cfg.SDD != nil,
		Guided:    cfg.SDD != nil && strings.ToLower(cfg.SDD.Mode) == "guided",
	}
}

// writeFullStack writes a modular-monolith project: the generator's files,
// then either .layrgo.json or the SDD layer.
func writeFullStack(cfg Config, layrgoYAML project.Config) error {
	if err := fullstack.Write(cfg.ProjectPath, fullStackOptions(cfg), logCreated); err != nil {
		return err
	}
	if cfg.SDD == nil {
		stack := project.NewStack(cfg.Framework, cfg.Database, "none").Marshal()
		if err := fileutil.CreateFile(filepath.Join(cfg.ProjectPath, project.StackFile), stack); err != nil {
			return err
		}
		logCreated(project.StackFile)
		return nil
	}
	return sdd.Write(sdd.Options{
		Root:          cfg.ProjectPath,
		Module:        cfg.ProjectName,
		Config:        layrgoYAML,
		OnFileCreated: logCreated,
	})
}

// installFullStack sets up the backend module, generates code from the
// contract and installs the frontend packages.
func installFullStack(cfg Config) error {
	logStep("📦 Setting up the backend module and generating code from api/openapi.yaml...")
	note, err := fullstack.Install(cfg.ProjectPath, fullStackOptions(cfg), progressOut)
	if err != nil {
		return err
	}
	if note != "" {
		logStep("⚠️  %s", note)
		return nil
	}
	logStep("✅ Dependencies installed successfully!")
	return nil
}
