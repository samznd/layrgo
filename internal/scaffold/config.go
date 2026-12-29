package scaffold

import "github.com/samznd/layrgo/v2/internal/project"

// Config holds the inputs for project scaffolding.
type Config struct {
	ProjectName string // Go module name (e.g. "myapp"); the backend's is <name>/backend
	ProjectPath string // filesystem path (e.g. "./myapp")
	Database    string // "postgres" or "sqlite", in any casing
	Frontend    string // "none" or "vite"; empty means "none"
	Dashboard   bool   // the frontend is a dashboard, on shadcn/ui; "layrgo init" doesn't offer it yet

	// Apps are the project's apps, when it has two or more; Frontend and
	// Dashboard are then empty. "layrgo init" doesn't offer them yet.
	Apps []project.App

	// LayrgoRef is the Layrgo version the project's CI runs "layrgo spec
	// check" with; empty means "latest".
	LayrgoRef string

	// SDD adds spec-driven development: layrgo.yaml, specs/, skills and agent
	// files. Nil means off.
	SDD *SDD
}

// SDD holds the spec-driven development settings.
type SDD struct {
	Mode   string   // "standard" or "guided"
	Agents []string // agent targets: "codex", "claude", "cursor"
}

// Framework is the only web framework Layrgo generates: the standard
// library's net/http.
const Framework = "stdlib"

// Architecture is the only backend architecture Layrgo generates.
const Architecture = "modular-monolith"
