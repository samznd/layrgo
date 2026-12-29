package scaffold

import (
	"path/filepath"
	"strings"

	"github.com/samznd/layrgo/v2/internal/fileutil"
	"github.com/samznd/layrgo/v2/internal/fullstack"
	"github.com/samznd/layrgo/v2/internal/project"
	"github.com/samznd/layrgo/v2/internal/sdd"
)

func fullStackOptions(cfg Config) fullstack.Options {
	return fullstack.Options{
		Name:      cfg.ProjectName,
		Framework: Framework,
		Database:  strings.ToLower(cfg.Database),
		Frontend:  fullstack.FrontendOf(strings.ToLower(cfg.Frontend)),
		Dashboard: cfg.Dashboard,
		Apps:      cfg.Apps,
		SDD:       cfg.SDD != nil,
		Guided:    cfg.SDD != nil && strings.ToLower(cfg.SDD.Mode) == "guided",
		Tracked:   cfg.SDD != nil,
	}
}

// writeFullStack writes a modular-monolith project: the generator's files,
// then either .layrgo.json or the SDD layer.
func writeFullStack(cfg Config, layrgoYAML project.Config) error {
	if err := fullstack.Write(cfg.ProjectPath, fullStackOptions(cfg), logCreated); err != nil {
		return err
	}
	if cfg.SDD == nil {
		stack := project.NewStack(Framework, cfg.Database, "none").Marshal()
		if err := fileutil.CreateFile(filepath.Join(cfg.ProjectPath, project.StackFile), stack); err != nil {
			return err
		}
		logCreated(project.StackFile)
		return nil
	}
	return sdd.Write(sdd.Options{
		LayrgoRef:     cfg.LayrgoRef,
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
