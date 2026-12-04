// Package skills holds the Agent Skills for spec-driven development and
// embeds them, so layrgo init installs exactly the skills in this folder. The
// folder is the one source: projects get copies in .agents/skills, never an
// edited version.
package skills

import (
	"embed"
	"io/fs"
)

//go:embed sdd sdd-specify sdd-plan sdd-implement sdd-verify layrgo-api layrgo-backend layrgo-frontend
var files embed.FS

// Workflow lists the stack-neutral workflow skills every SDD project gets.
var Workflow = []string{"sdd", "sdd-specify", "sdd-plan", "sdd-implement", "sdd-verify"}

// APIContext is the context skill for API-only projects with the layered
// layout.
const APIContext = "layrgo-api"

// FS returns the embedded skill folders, each at its own name
// (sdd/SKILL.md, sdd/references/workflow.md, ...).
func FS() fs.FS { return files }
