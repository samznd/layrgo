package fullstack

import (
	"encoding/json"
	"fmt"
	"path"
	"regexp"
	"sort"
	"strings"
)

// A monorepo's lockfile depends on which apps it has, so the template is made
// for every kind of app (see LockfileApps), and a project gets the parts its
// package.json files need. The result is what pnpm would write itself, so
// `pnpm install --frozen-lockfile` accepts it, and a later `pnpm install`
// changes nothing.
//
// It works on the text, in the layout pnpm writes: sections at the start of a
// line, their entries two spaces in.

// trimWorkspace cuts the lockfile and the catalog down to what the project's
// package.json files use.
func trimWorkspace(files map[string]File) error {
	importers := map[string]importer{}
	used := map[string]bool{}
	for rel, f := range files {
		if path.Base(rel) != "package.json" {
			continue
		}
		var pkg struct {
			Dependencies    map[string]string `json:"dependencies"`
			DevDependencies map[string]string `json:"devDependencies"`
		}
		if err := json.Unmarshal([]byte(f.Content), &pkg); err != nil {
			return fmt.Errorf("%s: %w", rel, err)
		}
		dir := path.Dir(rel)
		imp := importer{from: dir, dependencies: pkg.Dependencies, devDependencies: pkg.DevDependencies}
		if strings.HasPrefix(dir, "apps/") {
			imp.from = "apps/vite"
			if _, next := pkg.Dependencies["next"]; next {
				imp.from = "apps/next"
			}
		}
		importers[dir] = imp
		for _, deps := range []map[string]string{pkg.Dependencies, pkg.DevDependencies} {
			for name, version := range deps {
				used[name] = used[name] || version == "catalog:"
			}
		}
	}

	lock := files["pnpm-lock.yaml"]
	var err error
	if lock.Content, err = trimLockfile(lock.Content, importers); err != nil {
		return fmt.Errorf("pnpm-lock.yaml: %w", err)
	}
	files["pnpm-lock.yaml"] = lock

	ws := files["pnpm-workspace.yaml"]
	before, rest, ok := strings.Cut(ws.Content, "\ncatalog:\n")
	catalog, after, ok2 := strings.Cut(rest, "\n\n")
	if !ok || !ok2 {
		return fmt.Errorf("pnpm-workspace.yaml: no catalog")
	}
	var kept []string
	for _, line := range strings.Split(catalog, "\n") {
		name, _, _ := strings.Cut(line, ": ")
		if used[unquote(name)] {
			kept = append(kept, line)
		}
	}
	ws.Content = before + "\ncatalog:\n" + strings.Join(kept, "\n") + "\n\n" + after
	files["pnpm-workspace.yaml"] = ws
	return nil
}

// importer is a package.json of the project, and the one in the lockfile's
// template it's made from.
type importer struct {
	from                          string
	dependencies, devDependencies map[string]string
}

var (
	lockSection    = regexp.MustCompile(`(?m)^([a-z][A-Za-z]*):.*\n`)
	lockEntry      = regexp.MustCompile(`(?m)^  (\S.*?):(?: \{\})?\n`)
	lockGroup      = regexp.MustCompile(`(?m)^    ([a-zA-Z]+):\n`)
	lockImported   = regexp.MustCompile(`(?m)^      (\S+):\n        specifier: (.*)\n        version: (.*)\n`)
	lockDependency = regexp.MustCompile(`(?m)^      (\S+): (.+)$`)
	lockCatalog    = regexp.MustCompile(`(?m)^    (\S+):\n      specifier: .*\n      version: .*\n`)
)

type lockPart struct{ name, head, body string }

func unquote(s string) string { return strings.Trim(strings.TrimSpace(s), `'"`) }

// splitLock splits text at each match of re, whose first group is the name.
func splitLock(text string, re *regexp.Regexp) (before string, parts []lockPart) {
	at := re.FindAllStringSubmatchIndex(text, -1)
	if len(at) == 0 {
		return text, nil
	}
	for i, m := range at {
		end := len(text)
		if i+1 < len(at) {
			end = at[i+1][0]
		}
		parts = append(parts, lockPart{unquote(text[m[2]:m[3]]), text[m[0]:m[1]], text[m[1]:end]})
	}
	return text[:at[0][0]], parts
}

func trimLockfile(lock string, importers map[string]importer) (string, error) {
	// The first document is pnpm's own version; the last is the project.
	split := strings.LastIndex(lock, "\n---\n")
	if split < 0 {
		return "", fmt.Errorf("expected two documents")
	}
	split += len("\n---\n")
	first, doc := lock[:split], lock[split:]
	before, sections := splitLock(doc, lockSection)
	section := map[string]*lockPart{}
	for i := range sections {
		section[sections[i].name] = &sections[i]
	}
	for _, name := range []string{"catalogs", "importers", "packages", "snapshots"} {
		if section[name] == nil {
			return "", fmt.Errorf("no %s", name)
		}
	}

	_, snapshotList := splitLock(section["snapshots"].body, lockEntry)
	snapshots := map[string]lockPart{}
	for _, s := range snapshotList {
		snapshots[s.name] = s
	}
	keep := map[string]bool{} // snapshots, by key
	packages := map[string]bool{}
	var todo []string
	add := func(name, version string) error {
		name, version = unquote(name), unquote(version)
		if strings.HasPrefix(version, "link:") {
			return nil
		}
		key := name + "@" + version
		if _, ok := snapshots[key]; !ok {
			key = version // an alias: the version is the whole key
		}
		if _, ok := snapshots[key]; !ok {
			return fmt.Errorf("no snapshot of %s@%s", name, version)
		}
		if !keep[key] {
			keep[key] = true
			pkg, _, _ := strings.Cut(key, "(")
			packages[pkg] = true
			todo = append(todo, key)
		}
		return nil
	}

	// The importers, each with only the packages its package.json lists.
	_, templates := splitLock(section["importers"].body, lockEntry)
	template := map[string]lockPart{}
	for _, t := range templates {
		template[t.name] = t
	}
	catalog := map[string]bool{}
	dirs := make([]string, 0, len(importers))
	for dir := range importers {
		dirs = append(dirs, dir)
	}
	sort.Strings(dirs)
	var b strings.Builder
	b.WriteString("\n")
	for _, dir := range dirs {
		imp := importers[dir]
		t, ok := template[imp.from]
		if !ok {
			return "", fmt.Errorf("no importer %s", imp.from)
		}
		_, groups := splitLock(t.body, lockGroup)
		var kept strings.Builder
		found := 0
		for _, g := range groups {
			want := imp.dependencies
			if g.name == "devDependencies" {
				want = imp.devDependencies
			}
			var lines strings.Builder
			for _, m := range lockImported.FindAllStringSubmatch(g.body, -1) {
				name := unquote(m[1])
				if want[name] == "" {
					continue
				}
				if want[name] != unquote(m[2]) {
					return "", fmt.Errorf("%s has %s %s, and package.json has %s", dir, name, m[2], want[name])
				}
				if err := add(name, m[3]); err != nil {
					return "", err
				}
				catalog[name] = catalog[name] || want[name] == "catalog:"
				lines.WriteString(m[0])
				found++
			}
			if lines.Len() > 0 {
				kept.WriteString(g.head + lines.String())
			}
		}
		if n := len(imp.dependencies) + len(imp.devDependencies); found != n {
			return "", fmt.Errorf("%s has %d of the %d packages in package.json", dir, found, n)
		}
		if found == 0 {
			b.WriteString("  " + dir + ": {}\n\n")
		} else {
			b.WriteString("  " + dir + ":\n" + kept.String() + "\n")
		}
	}
	section["importers"].body = b.String()

	// Everything those packages need, and what those need.
	for len(todo) > 0 {
		key := todo[len(todo)-1]
		todo = todo[:len(todo)-1]
		for _, m := range lockDependency.FindAllStringSubmatch(snapshots[key].body, -1) {
			if err := add(m[1], m[2]); err != nil {
				return "", err
			}
		}
	}
	for name, kept := range map[string]map[string]bool{"packages": packages, "snapshots": keep} {
		blank, entries := splitLock(section[name].body, lockEntry)
		var b strings.Builder
		b.WriteString(blank)
		for _, e := range entries {
			if kept[e.name] {
				b.WriteString(e.head + e.body)
			}
		}
		section[name].body = b.String()
	}
	section["catalogs"].body = lockCatalog.ReplaceAllStringFunc(section["catalogs"].body, func(s string) string {
		if catalog[unquote(lockCatalog.FindStringSubmatch(s)[1])] {
			return s
		}
		return ""
	})

	out := first + before
	for _, s := range sections {
		out += s.head + s.body
	}
	return strings.TrimRight(out, "\n") + "\n", nil
}
