package scaffold

// Config holds the inputs for project scaffolding.
type Config struct {
	ProjectName string // Go module name (e.g. "myapp")
	ProjectPath string // filesystem path (e.g. "./myapp")
	Framework   string
	Database    string
	ORM         string // "none", "gorm", "xorm", "ent"

	// The project's shape. Empty values mean what ships today: no frontend,
	// one repository, the layered architecture. Values that are planned but
	// not shipped fail before anything is written.
	Frontend     string // "none", "vite", "nextjs"
	Repository   string // "monorepo", "separate"
	Architecture string // "layered", "modular-monolith", "microservices"

	// SDD adds spec-driven development: layrgo.yaml, specs/, skills and agent
	// files. Nil means off, and the output is exactly what Layrgo generated
	// before SDD existed.
	SDD *SDD
}

// SDD holds the spec-driven development settings.
type SDD struct {
	Mode   string   // "standard" or "guided"
	Agents []string // agent targets: "codex", "claude", "cursor"
}
