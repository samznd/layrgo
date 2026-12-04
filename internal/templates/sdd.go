package templates

import (
	"fmt"
	"strings"
)

// ConstitutionFile renders specs/constitution.md for a layered API-only
// project: the rules the spec-driven workflow checks changes against.
func ConstitutionFile() (string, error) {
	return render("sdd/constitution.md.tmpl", Data{})
}

// OverviewFile renders specs/architecture/overview.md for the project's
// stack. An empty orm means "none".
func OverviewFile(module, framework, database, orm string) (string, error) {
	framework = strings.ToLower(framework)
	database = strings.ToLower(database)
	orm = strings.ToLower(orm)
	if orm == "" {
		orm = "none"
	}
	fw, ok := frameworkInfo[framework]
	if !ok {
		return "", fmt.Errorf("unsupported framework %q", framework)
	}
	db, ok := databaseNames[database]
	if !ok {
		return "", fmt.Errorf("unsupported database %q", database)
	}
	ormName, ok := ormNames[orm]
	if !ok {
		return "", fmt.Errorf("unsupported orm %q", orm)
	}
	if orm == "ent" {
		// The AGENTS.md wording ("see below") points at a section this file
		// doesn't have.
		ormName = "database/sql, with Ent installed"
	}
	return render("sdd/overview.md.tmpl", Data{
		Module:        module,
		FrameworkName: fw.name,
		DatabaseName:  db,
		ORMName:       ormName,
	})
}
