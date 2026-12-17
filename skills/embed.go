// Package skills holds the Agent Skills for spec-driven development and
// embeds them, so layrgo init installs exactly the skills in this folder. The
// folder is the one source: projects get copies in .agents/skills, never an
// edited version.
package skills

import (
	"embed"
	"io/fs"
)

//go:embed sdd sdd-specify sdd-plan sdd-implement sdd-verify sdd-minimal sdd-standard layrgo-backend layrgo-frontend
var files embed.FS

// Legacy lists the workflow skills that layrgo init installed up to v1.9.0,
// where each feature's state was in its spec.md. No command installs them
// any more; "layrgo update workflow" replaces them in older projects, and
// compares against these copies to leave edited ones in place.
var Legacy = []string{"sdd", "sdd-specify", "sdd-plan", "sdd-implement", "sdd-verify"}

// Adopted lists the workflow skills every project gets, made with layrgo init
// or set up with layrgo adopt: small changes, and larger work in units, with
// the state kept by "layrgo spec".
var Adopted = []string{"sdd-minimal", "sdd-standard"}

// Context skills: one per project shape.
const (
	// BackendContext is for the modular-monolith backend.
	BackendContext = "layrgo-backend"
	// FrontendContext is for the React + Vite frontend.
	FrontendContext = "layrgo-frontend"
)

// FS returns the embedded skill folders, each at its own name
// (sdd/SKILL.md, sdd/references/workflow.md, ...).
func FS() fs.FS { return files }
