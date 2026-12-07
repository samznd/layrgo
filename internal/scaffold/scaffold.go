package scaffold

import (
	"fmt"
	"os"
	"path/filepath"
	"runtime"
	"strconv"
	"strings"

	"github.com/samznd/layrgo/internal/fileutil"
	"github.com/samznd/layrgo/internal/project"
	"github.com/samznd/layrgo/internal/sdd"
	"github.com/samznd/layrgo/internal/templates"
)

// One directory per feature.
var projectDirectories = []string{
	"cmd", "config", "internal", "internal/middleware",
	"internal/" + templates.FeaturePackage, "pkg/utils", "scripts",
}

// Scaffold generates a complete project at cfg.ProjectPath and installs its
// dependencies.
func Scaffold(cfg Config) error {
	if err := WriteFiles(cfg); err != nil {
		return err
	}
	if isFullStack(cfg) {
		return installFullStack(cfg)
	}
	return installDependencies(cfg)
}

// WriteFiles generates the files and directories without touching the
// network, so tests can cover every stack without running "go get".
func WriteFiles(cfg Config) error {
	if cfg.ORM == "" {
		cfg.ORM = "none"
	}
	if cfg.Frontend == "" {
		cfg.Frontend = "none"
	}
	if cfg.Repository == "" {
		cfg.Repository = "monorepo"
	}
	if cfg.Architecture == "" {
		cfg.Architecture = "layered"
	}
	if err := validateConfig(cfg); err != nil {
		return err
	}
	var layrgoYAML project.Config
	if cfg.SDD != nil {
		layrgoYAML = projectConfig(cfg)
		if err := layrgoYAML.Validate(); err != nil {
			return err
		}
	}

	if isFullStack(cfg) {
		return writeFullStack(cfg, layrgoYAML)
	}

	for _, dir := range projectDirectories {
		fullPath := filepath.Join(cfg.ProjectPath, dir)
		if err := os.MkdirAll(fullPath, 0o755); err != nil {
			return fmt.Errorf("create directory %s: %w", fullPath, err)
		}
	}

	databaseContent, err := templates.DatabaseFile(cfg.Database, cfg.ORM)
	if err != nil {
		return err
	}

	mainContent, err := templates.MainFile(cfg.ProjectName, cfg.Framework)
	if err != nil {
		return err
	}

	agentFiles, err := templates.AgentFiles(cfg.ProjectName, cfg.Framework, cfg.Database, cfg.ORM, templates.AgentOptions{
		SDD:    cfg.SDD != nil,
		Guided: cfg.SDD != nil && cfg.SDD.Mode == "guided",
	})
	if err != nil {
		return err
	}

	type file struct{ rel, content string }

	// A slice, not a map, so files are always written in the same order.
	files := []file{
		{filepath.Join("cmd", "main.go"), mainContent},
		{filepath.Join("config", "database.go"), databaseContent},
		{filepath.Join("pkg", "utils", "env_utils.go"), utilsFile()},
		{".env", envFile(cfg.Database)},
		{".env.example", envFile(cfg.Database)},
		{".gitignore", gitignoreFile()},
		{"Dockerfile", dockerfile()},
		{"docker-compose.yml", dockerComposeFile(cfg.Database)},
	}
	// An SDD project records its stack in layrgo.yaml instead.
	if cfg.SDD == nil {
		files = append(files, file{project.StackFile, project.NewStack(cfg.Framework, cfg.Database, cfg.ORM).Marshal()})
	}
	for _, f := range agentFiles {
		files = append(files, file{filepath.FromSlash(f.Rel), f.Content})
	}

	for _, f := range files {
		path := filepath.Join(cfg.ProjectPath, f.rel)
		if err := fileutil.CreateFile(path, f.content); err != nil {
			return fmt.Errorf("create %s: %w", f.rel, err)
		}
		logCreated(f.rel)
	}

	if err := templates.WriteFeature(templates.FeatureConfig{
		ProjectPath:   cfg.ProjectPath,
		ProjectName:   cfg.ProjectName,
		Framework:     cfg.Framework,
		ORM:           cfg.ORM,
		OnFileCreated: logCreated,
	}); err != nil {
		return err
	}

	if cfg.SDD == nil {
		return nil
	}
	return sdd.Write(sdd.Options{
		Root:          cfg.ProjectPath,
		Module:        cfg.ProjectName,
		Config:        layrgoYAML,
		OnFileCreated: logCreated,
	})
}

// projectConfig builds layrgo.yaml's content from the scaffold settings.
func projectConfig(cfg Config) project.Config {
	stack := project.NewStack(cfg.Framework, cfg.Database, cfg.ORM)
	mode := strings.ToLower(cfg.SDD.Mode)
	if mode == "" {
		mode = "standard"
	}
	agents := make([]string, 0, len(cfg.SDD.Agents))
	for _, a := range cfg.SDD.Agents {
		agents = append(agents, strings.ToLower(a))
	}
	return project.Config{
		Version:    1,
		Name:       cfg.ProjectName,
		Frontend:   project.Frontend{Framework: strings.ToLower(cfg.Frontend)},
		Repository: strings.ToLower(cfg.Repository),
		Backend: project.Backend{
			Architecture: strings.ToLower(cfg.Architecture),
			Framework:    stack.Framework,
			Database:     stack.Database,
			ORM:          stack.ORM,
		},
		SDD:    project.SDD{Enabled: true, Mode: mode},
		Agents: agents,
	}
}

func validateConfig(cfg Config) error {
	if cfg.ProjectName == "" || cfg.ProjectPath == "" {
		return fmt.Errorf("project name and path are required")
	}
	if cfg.Framework == "" || cfg.Database == "" {
		return fmt.Errorf("framework and database are required")
	}
	if err := checkFrameworkToolchain(cfg.Framework, runtime.Version()); err != nil {
		return err
	}
	// Unshipped shapes fail here, with or without SDD, before anything is written.
	for _, o := range []struct{ option, value string }{
		{"frontend", cfg.Frontend},
		{"repository", cfg.Repository},
		{"architecture", cfg.Architecture},
	} {
		if err := project.CheckAvailable(o.option, strings.ToLower(o.value)); err != nil {
			return err
		}
	}
	if err := project.CheckShape(strings.ToLower(cfg.Frontend), strings.ToLower(cfg.Architecture),
		strings.ToLower(cfg.Framework), strings.ToLower(cfg.ORM)); err != nil {
		return err
	}
	if isFullStack(cfg) {
		return fullStackOptions(cfg).Validate()
	}
	return nil
}

// minStdlibRoutingGo is the first Go minor version where http.ServeMux
// understands "GET /path" patterns. Older versions treat the whole string as a
// path, so the project builds and runs but every request 404s.
const minStdlibRoutingGo = 22

// checkFrameworkToolchain rejects a stack the local toolchain cannot run.
// goVersion is runtime.Version() ("go1.23.4", or a devel/custom string).
func checkFrameworkToolchain(framework, goVersion string) error {
	if strings.ToLower(framework) != "stdlib" {
		return nil
	}
	minor, ok := goMinor(goVersion)
	if !ok {
		// Can't parse it (a devel build?), so don't block.
		return nil
	}
	if minor < minStdlibRoutingGo {
		return fmt.Errorf(
			"the stdlib framework needs Go 1.%d or newer for net/http routing, but this toolchain is %s;\nchoose another framework (Fiber, Gin, Echo, Chi, Iris) or upgrade Go",
			minStdlibRoutingGo, goVersion)
	}
	return nil
}

// goMinor extracts the minor version from a "go1.23.4" style string. It reports
// false when the string is not a released "go1.N" version.
func goMinor(goVersion string) (int, bool) {
	rest, ok := strings.CutPrefix(goVersion, "go1.")
	if !ok {
		return 0, false
	}
	if i := strings.IndexFunc(rest, func(r rune) bool { return r < '0' || r > '9' }); i >= 0 {
		rest = rest[:i]
	}
	if rest == "" {
		return 0, false
	}
	minor, err := strconv.Atoi(rest)
	if err != nil {
		return 0, false
	}
	return minor, true
}

func envFile(database string) string {
	switch strings.ToLower(database) {
	case "mysql":
		return `DB_USER=root
DB_PASSWORD=password
DB_HOST=localhost
DB_PORT=3306
DB_NAME=mydb`
	case "sqlite":
		return `DB_NAME=mydb.db`
	default:
		return `DB_USER=postgres
DB_PASSWORD=postgres
DB_HOST=localhost
DB_PORT=5432
DB_NAME=mydb`
	}
}

func utilsFile() string {
	return `package utils

import (
	"errors"
	"fmt"
	"io/fs"

	"github.com/joho/godotenv"
)

// InitialEnv loads .env for local development. A missing file is fine: in
// Docker the config comes from real environment variables.
func InitialEnv() error {
	if err := godotenv.Load(); err != nil {
		if errors.Is(err, fs.ErrNotExist) {
			return nil
		}
		return fmt.Errorf("load .env file: %w", err)
	}
	return nil
}
`
}

func gitignoreFile() string {
	return `# Local environment (contains credentials) - commit .env.example instead
.env

# Build output
/app
/bin/

# SQLite databases
*.db
`
}

func dockerfile() string {
	return `FROM golang:1.23-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN go build -o app ./cmd

FROM alpine:latest

WORKDIR /root/
COPY --from=builder /app/app .

EXPOSE 3000
CMD ["./app"]
`
}

func dockerComposeFile(database string) string {
	var (
		dbService string
		dbPort    string
	)

	switch strings.ToLower(database) {
	case "mysql":
		dbPort = "3306"
		dbService = `
  db:
    image: mysql:latest
    environment:
      MYSQL_ROOT_PASSWORD: password
      MYSQL_DATABASE: mydb
      MYSQL_USER: user
      MYSQL_PASSWORD: password
    ports:
      - "3306:3306"
    volumes:
      - db-data:/var/lib/mysql
`
	case "sqlite":
		dbPort = ""
		dbService = `
  db:
    image: nouchka/sqlite3
    volumes:
      - db-data:/data
`
	default:
		dbPort = "5432"
		dbService = `
  db:
    image: postgres:latest
    environment:
      POSTGRES_USER: user
      POSTGRES_PASSWORD: password
      POSTGRES_DB: mydb
    ports:
      - "5432:5432"
    volumes:
      - db-data:/var/lib/postgresql/data
`
	}

	envBlock := `      - DB_HOST=db
      - DB_USER=user
      - DB_PASSWORD=password
      - DB_NAME=mydb`
	if dbPort != "" {
		envBlock += fmt.Sprintf("\n      - DB_PORT=%s", dbPort)
	}

	return fmt.Sprintf(`version: '3.8'

services:
  app:
    build: .
    ports:
      - "3000:3000"
    depends_on:
      - db
    environment:
%s
%s

volumes:
  db-data:
`, envBlock, dbService)
}
