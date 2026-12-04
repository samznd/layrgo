package cli

import (
	"fmt"
	"strings"

	"github.com/samznd/layrgo/internal/scaffold"
)

func printSuccess(cfg scaffold.Config) {
	orm := cfg.ORM
	if strings.EqualFold(orm, "none") {
		orm = "database/sql"
	}

	fmt.Println()
	fmt.Printf("✅ Project %q is ready (%s + %s + %s)\n\n", cfg.ProjectName, cfg.Framework, cfg.Database, orm)
	fmt.Println("Next steps:")
	fmt.Printf("  cd %s\n", cfg.ProjectName)
	fmt.Println("  go run ./cmd")
	fmt.Println("  curl http://localhost:3000/api/v1/message")
	fmt.Println()
	fmt.Println("Docker:")
	fmt.Println("  docker compose up --build")
	fmt.Println()
	if cfg.SDD != nil {
		fmt.Println("Spec-driven development is on (layrgo.yaml):")
		fmt.Println("  Ask your coding agent for a feature. It writes a spec in specs/features/")
		fmt.Println("  and waits for your approval, then a plan, then builds and verifies it.")
		if cfg.SDD.Mode == "guided" {
			fmt.Println("  Guided mode: each approval comes as a plain-language summary.")
		}
		fmt.Println()
	}
}
