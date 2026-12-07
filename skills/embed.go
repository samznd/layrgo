// Package skills holds the Agent Skills for spec-driven development and
// embeds them, so layrgo init installs exactly the skills in this folder. The
// folder is the one source: projects get copies in .agents/skills, never an
// edited version.
package skills

import (
	"embed"
	"io/fs"
)

//go:embed sdd sdd-specify sdd-plan sdd-implement sdd-verify sdd-minimal sdd-standard layrgo-api layrgo-backend layrgo-frontend
var files embed.FS

// Workflow lists the stack-neutral workflow skills every SDD project gets.
var Workflow = []string{"sdd", "sdd-specify", "sdd-plan", "sdd-implement", "sdd-verify"}

// Adopted lists the skills for work whose state the CLI keeps: small changes,
// and larger work in units. Only repositories set up with layrgo adopt get them.
var Adopted = []string{"sdd-minimal", "sdd-standard"}

// Context skills: one per project shape.
const (
	// APIContext is for API-only projects with the layered layout.
	APIContext = "layrgo-api"
	// BackendContext is for the modular-monolith backend.
	BackendContext = "layrgo-backend"
	// FrontendContext is for the React + Vite frontend.
	FrontendContext = "layrgo-frontend"
)

// FS returns the embedded skill folders, each at its own name
// (sdd/SKILL.md, sdd/references/workflow.md, ...).
func FS() fs.FS { return files }
