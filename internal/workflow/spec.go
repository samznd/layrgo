package workflow

import (
	"bytes"
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"regexp"
	"slices"
	"strings"
)

// spec is what the workflow needs from a feature's spec.md.
type spec struct {
	title    string
	criteria []string          // AC-1, AC-2, ... in order
	texts    map[string]string // each criterion in full, by its id
	hash     string
	plan     plan // Standard features only
}

var criterion = regexp.MustCompile(`^\s*[-*]\s+\*\*(AC-[0-9]+)\*\*\s+\S`)

const criteriaHeading = "## How to check"

// criteriaHeadings are the headings acceptance criteria can be under. Specs
// written before "layrgo spec" use the second for standard-track work.
var criteriaHeadings = []string{criteriaHeading, "## Acceptance criteria"}

// parseSpec reads the title and the acceptance criteria.
func parseSpec(b []byte) (spec, error) {
	// Git may check the file out with other line endings; that's no change.
	b = bytes.ReplaceAll(b, []byte("\r\n"), []byte("\n"))
	sum := sha256.Sum256(b)
	s := spec{hash: hex.EncodeToString(sum[:]), texts: map[string]string{}}

	inCriteria := false
	current := "" // the criterion being read
	for _, line := range strings.Split(string(b), "\n") {
		if title, ok := strings.CutPrefix(line, "# "); ok && s.title == "" {
			s.title = strings.TrimSpace(title)
		}
		if strings.HasPrefix(line, "## ") {
			inCriteria = slices.Contains(criteriaHeadings, strings.TrimSpace(line))
			current = ""
		}
		m := criterion.FindStringSubmatch(line)
		if !inCriteria || m == nil {
			if text := strings.TrimSpace(line); current != "" && text != "" {
				s.texts[current] += "\n" + text
			}
			continue
		}
		if _, seen := s.texts[m[1]]; seen {
			return s, fmt.Errorf("%s is listed twice", m[1])
		}
		current = m[1]
		s.texts[current] = strings.TrimSpace(line)
		s.criteria = append(s.criteria, m[1])
	}
	if len(s.criteria) == 0 {
		return s, fmt.Errorf(`it has no acceptance criteria; list them under "%s", like "- **AC-1** Running X prints Y"`, criteriaHeading)
	}
	return s, nil
}

func renderSpec(id string, o NewOptions) string {
	var b strings.Builder
	fmt.Fprintf(&b, "# %s\n\n", o.Title)
	fmt.Fprintf(&b, "_Where this stands is in `state.yaml`: run `layrgo spec status %s`._\n\n", id)
	change := "Fix"
	if o.Depth == DepthStandard {
		change = "What will change"
	}
	fmt.Fprintf(&b, "## Problem\n\n%s\n\n## %s\n\n%s\n\n%s\n\n", o.Problem, change, o.Fix, criteriaHeading)
	for i, c := range o.Criteria {
		fmt.Fprintf(&b, "- **AC-%d** %s\n", i+1, c)
	}
	return b.String()
}
