// Package skills holds the Agent Skills for spec-driven development. This
// test-only package checks them; nothing in the CLI imports it.
package skills

import (
	"bufio"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// Limits from the Agent Skills format.
const (
	maxNameLen        = 64
	maxDescriptionLen = 1024
	maxSkillLines     = 500
)

var (
	validName = regexp.MustCompile(`^[a-z0-9]+(-[a-z0-9]+)*$`)
	// mdLink matches [text](target); images and autolinks don't occur here.
	mdLink = regexp.MustCompile(`\]\(([^)\s]+)\)`)
	// stackWords must not appear in workflow skills, so they stay generic.
	// "Go" is matched with its capital only, so the verb ("go ahead") passes.
	stackWords = regexp.MustCompile(`\bGo\b|(?i:\b(?:golang|react|layrgo|typescript|vite)\b)`)
)

func skillDirs(t *testing.T) []string {
	t.Helper()
	entries, err := os.ReadDir(".")
	if err != nil {
		t.Fatal(err)
	}
	var dirs []string
	for _, e := range entries {
		if e.IsDir() {
			dirs = append(dirs, e.Name())
		}
	}
	if len(dirs) == 0 {
		t.Fatal("no skills found")
	}
	return dirs
}

func TestEverySkillHasValidFrontmatter(t *testing.T) {
	for _, dir := range skillDirs(t) {
		t.Run(dir, func(t *testing.T) {
			b, err := os.ReadFile(filepath.Join(dir, "SKILL.md"))
			if err != nil {
				t.Fatalf("every folder in skills/ must have a SKILL.md: %v", err)
			}
			fm, body, err := parseFrontmatter(string(b))
			if err != nil {
				t.Fatal(err)
			}

			name := fm["name"]
			switch {
			case name == "":
				t.Error("frontmatter has no name")
			case name != dir:
				t.Errorf("name %q must match the folder %q", name, dir)
			case len(name) > maxNameLen:
				t.Errorf("name is %d characters; the limit is %d", len(name), maxNameLen)
			case !validName.MatchString(name):
				t.Errorf("name %q must be lowercase letters, digits and single hyphens", name)
			}

			desc := fm["description"]
			switch {
			case strings.TrimSpace(desc) == "":
				t.Error("frontmatter has no description")
			case len(desc) > maxDescriptionLen:
				t.Errorf("description is %d characters; the limit is %d", len(desc), maxDescriptionLen)
			}

			if n := strings.Count(string(b), "\n"); n > maxSkillLines {
				t.Errorf("SKILL.md has %d lines; keep it under %d and move templates to references/", n, maxSkillLines)
			}
			if strings.TrimSpace(body) == "" {
				t.Error("SKILL.md has no instructions after the frontmatter")
			}
		})
	}
}

// TestLinksResolve checks every relative Markdown link in skills/, including
// the shared plain-language.md that four skills link to.
func TestLinksResolve(t *testing.T) {
	err := filepath.WalkDir(".", func(path string, d os.DirEntry, err error) error {
		if err != nil || d.IsDir() || filepath.Ext(path) != ".md" {
			return err
		}
		b, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		for _, m := range mdLink.FindAllStringSubmatch(stripFencedCode(string(b)), -1) {
			target := m[1]
			if strings.Contains(target, "://") || strings.HasPrefix(target, "#") || strings.HasPrefix(target, "mailto:") {
				continue
			}
			target, _, _ = strings.Cut(target, "#")
			resolved := filepath.Join(filepath.Dir(path), filepath.FromSlash(target))
			if _, err := os.Stat(resolved); err != nil {
				t.Errorf("%s links to %s, which does not exist", path, m[1])
			}
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
}

// TestWorkflowSkillsAreGeneric keeps stack names out of the sdd* skills, so
// they can be reused outside this project and split into their own repository
// as a folder move. The Adopted skills are the exception: they run layrgo
// commands.
func TestWorkflowSkillsAreGeneric(t *testing.T) {
	for _, dir := range skillDirs(t) {
		if slices.Contains(Adopted, dir) || dir != "sdd" && !strings.HasPrefix(dir, "sdd-") {
			continue
		}
		err := filepath.WalkDir(dir, func(path string, d os.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			f, err := os.Open(path)
			if err != nil {
				return err
			}
			defer f.Close()
			sc := bufio.NewScanner(f)
			for n := 1; sc.Scan(); n++ {
				if w := stackWords.FindString(sc.Text()); w != "" {
					t.Errorf("%s:%d mentions %q; workflow skills must stay stack-neutral (put it in a context skill)", path, n, w)
				}
			}
			return sc.Err()
		})
		if err != nil {
			t.Fatal(err)
		}
	}
}

// parseFrontmatter reads the simple "key: value" YAML frontmatter skills use.
// It avoids a YAML dependency; values on one line are all the format needs.
func parseFrontmatter(s string) (map[string]string, string, error) {
	rest, ok := strings.CutPrefix(s, "---\n")
	if !ok {
		return nil, "", fmt.Errorf("SKILL.md must start with a --- frontmatter block")
	}
	fmText, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return nil, "", fmt.Errorf("frontmatter is not closed with ---")
	}
	fm := map[string]string{}
	for _, line := range strings.Split(fmText, "\n") {
		if strings.TrimSpace(line) == "" {
			continue
		}
		key, value, ok := strings.Cut(line, ":")
		if !ok || strings.HasPrefix(line, " ") {
			return nil, "", fmt.Errorf("frontmatter line %q is not a single-line key: value", line)
		}
		value = strings.TrimSpace(value)
		if strings.HasPrefix(value, `"`) || strings.HasPrefix(value, "'") {
			value = strings.Trim(value, `"'`)
		} else if strings.Contains(value, ": ") {
			return nil, "", fmt.Errorf("frontmatter value for %q contains \": \", which YAML reads as a mapping; quote it", key)
		}
		fm[strings.TrimSpace(key)] = value
	}
	return fm, body, nil
}

func stripFencedCode(s string) string {
	var out strings.Builder
	inFence := false
	for _, line := range strings.Split(s, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "```") {
			inFence = !inFence
			continue
		}
		if !inFence {
			out.WriteString(line)
			out.WriteByte('\n')
		}
	}
	return out.String()
}

// TestEmbedIncludesEverySkill fails when a skill folder exists on disk but is
// missing from the //go:embed line, so layrgo init could never install it.
func TestEmbedIncludesEverySkill(t *testing.T) {
	entries, err := fs.ReadDir(FS(), ".")
	if err != nil {
		t.Fatal(err)
	}
	embedded := map[string]bool{}
	for _, e := range entries {
		embedded[e.Name()] = true
	}
	for _, dir := range skillDirs(t) {
		if !embedded[dir] {
			t.Errorf("skills/%s is not in the //go:embed line in embed.go", dir)
		}
	}
	for _, name := range append(append(append([]string{}, Legacy...), Adopted...), BackendContext, FrontendContext) {
		if _, err := fs.Stat(FS(), name+"/SKILL.md"); err != nil {
			t.Errorf("%s/SKILL.md is not embedded: %v", name, err)
		}
	}
}

// The new workflow skills each carry the guided-mode guide, so each works on
// its own; the copies must not drift apart.
func TestPlainLanguageCopiesMatch(t *testing.T) {
	var first []byte
	for _, dir := range Adopted {
		b, err := os.ReadFile(filepath.Join(dir, "references", "plain-language.md"))
		if err != nil {
			t.Fatal(err)
		}
		if first != nil && string(b) != string(first) {
			t.Errorf("%s/references/plain-language.md differs from %s's; keep them the same", dir, Adopted[0])
		}
		first = b
	}
}
