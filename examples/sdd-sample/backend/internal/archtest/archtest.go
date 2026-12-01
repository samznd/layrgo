// Package archtest checks the modular monolith's boundaries. The rules live in
// specs/constitution.md; this package makes them fail the build:
//
//  1. A module imports another module only through its contract package
//     (internal/modules/<other>/contract).
//  2. platform/ imports no module.
//  3. A module never names another module's tables in SQL.
//
// A rule that isn't checked won't hold once agents start writing code.
package archtest

import (
	"fmt"
	"go/ast"
	"go/parser"
	"go/token"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strconv"
	"strings"
)

// Violation is one broken boundary rule.
type Violation struct {
	File string // relative to the backend root
	Rule string
}

func (v Violation) String() string { return v.File + ": " + v.Rule }

// Check returns every boundary violation in the backend at root (the folder
// with go.mod).
func Check(root string) ([]Violation, error) {
	module, err := modulePath(root)
	if err != nil {
		return nil, err
	}
	modulesPrefix := module + "/internal/modules/"

	tables, err := moduleTables(root)
	if err != nil {
		return nil, err
	}

	var out []Violation
	err = filepath.WalkDir(filepath.Join(root, "internal"), func(path string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if d.IsDir() {
			if d.Name() == "testdata" {
				return filepath.SkipDir
			}
			return nil
		}
		rel, _ := filepath.Rel(root, path)
		rel = filepath.ToSlash(rel)
		owner := ownerModule(rel)

		switch filepath.Ext(path) {
		case ".go":
			vs, err := checkGoFile(path, rel, owner, modulesPrefix, tables)
			if err != nil {
				return err
			}
			out = append(out, vs...)
		case ".sql":
			if owner == "" {
				return nil
			}
			b, err := os.ReadFile(path)
			if err != nil {
				return err
			}
			out = append(out, foreignTables(rel, owner, string(b), tables)...)
		}
		return nil
	})
	if err != nil {
		return nil, err
	}
	sort.Slice(out, func(i, j int) bool { return out[i].String() < out[j].String() })
	return out, nil
}

func checkGoFile(path, rel, owner, modulesPrefix string, tables map[string]string) ([]Violation, error) {
	f, err := parser.ParseFile(token.NewFileSet(), path, nil, parser.SkipObjectResolution)
	if err != nil {
		return nil, fmt.Errorf("parse %s: %w", rel, err)
	}

	var out []Violation
	for _, imp := range f.Imports {
		p, _ := strconv.Unquote(imp.Path.Value)
		rest, ok := strings.CutPrefix(p, modulesPrefix)
		if !ok {
			continue
		}
		target, sub, _ := strings.Cut(rest, "/")

		switch {
		case strings.HasPrefix(rel, "internal/platform/"):
			out = append(out, Violation{rel, fmt.Sprintf("platform imports module %q; platform must not depend on any module", target)})
		case owner != "" && target != owner && sub != "contract":
			out = append(out, Violation{rel, fmt.Sprintf("module %q imports %q; import only %s%s/contract", owner, p, modulesPrefix, target)})
		}
	}

	if owner != "" {
		ast.Inspect(f, func(n ast.Node) bool {
			if _, isImport := n.(*ast.ImportSpec); isImport {
				return false
			}
			lit, ok := n.(*ast.BasicLit)
			if !ok || lit.Kind != token.STRING {
				return true
			}
			s, err := strconv.Unquote(lit.Value)
			if err != nil {
				s = lit.Value
			}
			out = append(out, foreignTables(rel, owner, s, tables)...)
			return true
		})
	}
	return out, nil
}

// sqlTableRef finds a table name after the SQL keywords that introduce one.
var sqlTableRef = regexp.MustCompile("(?i)\\b(?:FROM|JOIN|INTO|UPDATE|TABLE(?:\\s+IF\\s+(?:NOT\\s+)?EXISTS)?|REFERENCES)\\s+[\"`]?([A-Za-z_][A-Za-z0-9_]*)")

func foreignTables(rel, owner, sql string, tables map[string]string) []Violation {
	var out []Violation
	for _, m := range sqlTableRef.FindAllStringSubmatch(sql, -1) {
		name := strings.ToLower(m[1])
		if tableOwner, ok := tables[name]; ok && tableOwner != owner {
			out = append(out, Violation{rel, fmt.Sprintf("module %q uses table %q, which belongs to module %q; call its contract instead", owner, name, tableOwner)})
		}
	}
	return out
}

var createTable = regexp.MustCompile(`(?i)\bCREATE\s+TABLE\s+(?:IF\s+NOT\s+EXISTS\s+)?["` + "`" + `]?([A-Za-z_][A-Za-z0-9_]*)`)

// moduleTables maps each table to the module whose migrations create it.
func moduleTables(root string) (map[string]string, error) {
	files, err := filepath.Glob(filepath.Join(root, "internal", "modules", "*", "migrations", "*.sql"))
	if err != nil {
		return nil, err
	}
	tables := map[string]string{}
	for _, f := range files {
		b, err := os.ReadFile(f)
		if err != nil {
			return nil, err
		}
		owner := filepath.Base(filepath.Dir(filepath.Dir(f)))
		for _, m := range createTable.FindAllStringSubmatch(string(b), -1) {
			tables[strings.ToLower(m[1])] = owner
		}
	}
	return tables, nil
}

// ownerModule returns the module a file belongs to, or "" outside modules.
func ownerModule(rel string) string {
	rest, ok := strings.CutPrefix(rel, "internal/modules/")
	if !ok {
		return ""
	}
	name, _, _ := strings.Cut(rest, "/")
	return name
}

func modulePath(root string) (string, error) {
	b, err := os.ReadFile(filepath.Join(root, "go.mod"))
	if err != nil {
		return "", err
	}
	for _, line := range strings.Split(string(b), "\n") {
		if rest, ok := strings.CutPrefix(strings.TrimSpace(line), "module "); ok {
			return strings.Trim(strings.TrimSpace(rest), `"`), nil
		}
	}
	return "", fmt.Errorf("no module line in %s/go.mod", root)
}
