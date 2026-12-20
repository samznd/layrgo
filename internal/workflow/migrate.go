package workflow

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/samznd/layrgo/v2/internal/project"
	"go.yaml.in/yaml/v3"
)

// UpgradedBy is who imported approvals and statuses are recorded as from. The
// old files kept dates, not names.
const UpgradedBy = "unrecorded (upgraded)"

// What MigrateFeatures did, or would do, with one feature folder.
const (
	Migrated = "migrated"
	Skipped  = "skipped" // already has a state.yaml
	Left     = "left"    // a problem stops it; nothing changes
)

// Migration is what moving a project's features to state.yaml changes.
type Migration struct {
	Features []FeatureMigration
	Writes   []Write
}

// FeatureMigration is the outcome for one feature folder. Its JSON form is
// part of "layrgo update workflow --json".
type FeatureMigration struct {
	ID      string `json:"id"`
	Outcome string `json:"outcome"`
	From    string `json:"from,omitempty"` // the status in spec.md
	Track   string `json:"track,omitempty"`
	To      Status `json:"to,omitempty"`
	Depth   string `json:"depth,omitempty"`
	Problem string `json:"problem,omitempty"` // when Left
}

// Write is a file to write, relative to the repository root.
type Write struct {
	Path    string
	Content []byte
	Old     []byte // nil for a new file
}

// frontmatter is what spec.md files written before "layrgo spec" keep at the
// top.
type frontmatter struct {
	Status   string `yaml:"status"`
	Track    string `yaml:"track"`
	Approved struct {
		Spec         string `yaml:"spec"`
		Plan         string `yaml:"plan"`
		Verification string `yaml:"verification"`
	} `yaml:"approved"`
}

// oldStatuses are the statuses of the older workflow, in order.
var oldStatuses = []string{"draft", "spec-approved", "plan-approved", "implementing", "verified", "done"}

// MigrateFeatures works out the state.yaml of every feature in root whose
// status is still in its spec.md, following the migration map in
// docs/specs/ai-dlc-m1.md. It writes nothing. cfg is the configuration the
// project will have: its checks become each feature's checks.
func MigrateFeatures(root string, cfg project.Config, at time.Time) (*Migration, error) {
	s := &Service{root: root, cfg: cfg}
	ids, err := s.folders()
	if err != nil {
		return nil, err
	}
	m := &Migration{Features: []FeatureMigration{}}
	for _, id := range ids {
		if s.hasState(id) {
			m.Features = append(m.Features, FeatureMigration{ID: id, Outcome: Skipped})
			continue
		}
		if _, err := os.Lstat(s.path(id, specFile)); err != nil {
			continue // not a feature
		}
		f, writes, err := s.migrate(id, at)
		if err != nil {
			f = FeatureMigration{ID: id, Outcome: Left, Problem: err.Error()}
			writes = nil
		}
		m.Features = append(m.Features, f)
		m.Writes = append(m.Writes, writes...)
	}
	return m, nil
}

func (s *Service) migrate(id string, at time.Time) (FeatureMigration, []Write, error) {
	f := FeatureMigration{ID: id}
	rel := func(file string) string { return FeaturesDir + "/" + id + "/" + file }
	oldSpec, err := os.ReadFile(s.path(id, specFile))
	if err != nil {
		return f, nil, err
	}
	fm, newSpec, err := splitFrontmatter(oldSpec)
	if err != nil {
		return f, nil, err
	}
	f.From, f.Track = fm.Status, fm.Track
	if f.Track == "" {
		f.Track = "standard"
	}
	if !slices.Contains(oldStatuses, fm.Status) {
		return f, nil, fmt.Errorf("its status %q isn't one of %s", fm.Status, strings.Join(oldStatuses, ", "))
	}
	if f.Track != "light" && f.Track != "standard" {
		return f, nil, fmt.Errorf("its track %q isn't light or standard", f.Track)
	}
	light := f.Track == "light"
	if light && fm.Status == "plan-approved" {
		return f, nil, errors.New("it's on the light track, which has no plan, but its status is plan-approved")
	}
	newSpec = addStatusNote(newSpec, id)
	sp, err := parseSpec(newSpec)
	if err != nil {
		return f, nil, fmt.Errorf("%s can't be used: %v", specFile, err)
	}

	// The approvals its status says it passed, with their dates.
	stage := slices.Index(oldStatuses, fm.Status)
	needs := map[string]string{}
	if stage >= 1 {
		needs["spec"] = fm.Approved.Spec
	}
	if !light && stage >= 2 {
		needs["plan"] = fm.Approved.Plan
	}
	if fm.Status == "done" {
		needs["verification"] = fm.Approved.Verification
	}
	dates := map[string]time.Time{}
	for _, gate := range []string{"spec", "plan", "verification"} {
		v, required := needs[gate]
		if !required {
			continue
		}
		if strings.TrimSpace(v) == "" {
			return f, nil, fmt.Errorf("it's %s, but it has no %s approval date", fm.Status, gate)
		}
		d, err := time.Parse(time.DateOnly, strings.TrimSpace(v))
		if err != nil {
			return f, nil, fmt.Errorf("its %s approval date %q isn't like 2026-12-31", gate, v)
		}
		dates[gate] = d
	}

	st := &State{
		Version: StateVersion, ID: id, Revision: 1, Risks: []string{}, Units: []Unit{},
		Approvals: []Approval{}, Evidence: []Evidence{},
		Upgraded: &Upgrade{From: fm.Status, Track: f.Track, At: at},
	}
	to := map[string]Status{
		"draft": Draft, "spec-approved": Ready, "plan-approved": Ready,
		"implementing": Active, "verified": Active, "done": Completed,
	}[fm.Status]
	reason := "upgraded: it was " + fm.Status + " in " + specFile
	writes := []Write{{Path: rel(specFile), Content: newSpec, Old: oldSpec}}

	if light {
		st.Depth = DepthMinimal
		st.Units = []Unit{{
			ID: "U1", Title: sp.title, Status: unitStatus[to],
			DependsOn: []string{}, Criteria: sp.criteria, Checks: configChecks(s.cfg),
		}}
		if d, ok := dates["spec"]; ok {
			st.Approvals = append(st.Approvals, Approval{
				Gate: "spec", Decision: Approved, By: UpgradedBy, At: d,
				Risks: []string{}, SpecHash: sp.hash,
			})
		}
	} else {
		st.Depth = DepthStandard
		if fm.Status == "spec-approved" {
			to = Draft // the plan still needs approving
			reason += fmt.Sprintf("; the spec was approved on %s, and the spec and plan need approving together", fm.Approved.Spec)
		}
		if d, ok := dates["plan"]; ok {
			oldPlan, err := os.ReadFile(s.path(id, planFile))
			if err != nil {
				return f, nil, fmt.Errorf("it's %s, but %s can't be read: %v", fm.Status, planFile, err)
			}
			newPlan := addUnits(oldPlan, sp, s.hasFile(id, "tasks.md"))
			p := parsePlan(newPlan, sp)
			if p.err != nil {
				return f, nil, fmt.Errorf("%s can't be used: %v", planFile, p.err)
			}
			if !bytes.Equal(newPlan, oldPlan) {
				writes = append(writes, Write{Path: rel(planFile), Content: newPlan, Old: oldPlan})
			}
			sp.plan = p
			st.Approvals = append(st.Approvals, Approval{
				Gate: "plan", Decision: Approved, By: UpgradedBy, At: d,
				Risks: []string{}, SpecHash: sp.hash, PlanHash: p.hash,
			})
			for _, u := range p.units {
				u.Status = Pending
				if len(u.Checks) == 0 {
					u.Checks = configChecks(s.cfg)
				}
				st.Units = append(st.Units, u)
			}
		}
	}

	st.Status = to
	st.History = []Event{{At: at, By: UpgradedBy, To: to, Reason: reason}}
	if st.Depth == DepthStandard && (to == Active || to == Completed) {
		for i := range st.Units {
			u := &st.Units[i]
			if err := st.moveUnit(u, Active, UpgradedBy, reason, at); err != nil {
				return f, nil, err
			}
			if to == Completed {
				if err := st.moveUnit(u, Completed, UpgradedBy, reason, at); err != nil {
					return f, nil, err
				}
			}
			if to == Active {
				break // one unit at a time; the others wait
			}
		}
	}
	if err := st.validate(); err != nil {
		return f, nil, fmt.Errorf("the new state wouldn't be valid: %v", err)
	}
	if ok, why := st.approval(sp, s.cfg.SDD.Mode == "guided"); !ok && to != Draft {
		return f, nil, fmt.Errorf("its approvals don't cover the upgraded files: %s", why)
	}
	out, err := st.marshal()
	if err != nil {
		return f, nil, err
	}
	writes = append(writes, Write{Path: rel(stateFile), Content: out})
	f.Outcome, f.To, f.Depth = Migrated, to, st.Depth
	return f, writes, nil
}

func (s *Service) hasFile(id, file string) bool {
	_, err := os.Stat(s.path(id, file))
	return err == nil
}

// configChecks lists the names of the checks in cfg, sorted.
func configChecks(cfg project.Config) []string {
	var out []string
	for _, c := range cfg.Checks {
		out = append(out, c.Name)
	}
	slices.Sort(out)
	return out
}

// splitFrontmatter reads the frontmatter, and returns the spec without its
// status and approval dates, which state.yaml keeps from now on.
func splitFrontmatter(b []byte) (frontmatter, []byte, error) {
	var fm frontmatter
	text := strings.ReplaceAll(string(b), "\r\n", "\n")
	rest, ok := strings.CutPrefix(text, "---\n")
	if !ok {
		return fm, nil, fmt.Errorf("%s has no frontmatter with its status", specFile)
	}
	head, body, ok := strings.Cut(rest, "\n---\n")
	if !ok {
		return fm, nil, fmt.Errorf("%s's frontmatter isn't closed with ---", specFile)
	}
	if err := yaml.Unmarshal([]byte(head), &fm); err != nil {
		return fm, nil, fmt.Errorf("%s's frontmatter can't be read: %v", specFile, err)
	}
	fm.Status, fm.Track = strings.TrimSpace(fm.Status), strings.TrimSpace(fm.Track)

	var kept []string
	skipping := false
	for _, line := range strings.Split(head, "\n") {
		indented := strings.HasPrefix(line, " ") || strings.HasPrefix(line, "\t")
		if skipping && (indented || strings.TrimSpace(line) == "") {
			continue
		}
		skipping = false
		if strings.HasPrefix(line, "status:") || strings.HasPrefix(line, "approved:") {
			skipping = strings.HasPrefix(line, "approved:")
			continue
		}
		kept = append(kept, line)
	}
	out := "---\n" + strings.Join(kept, "\n") + "\n---\n" + body
	if strings.Contains(string(b), "\r\n") {
		out = strings.ReplaceAll(out, "\n", "\r\n")
	}
	return fm, []byte(out), nil
}

// addStatusNote says where the status is now, under the spec's title.
func addStatusNote(b []byte, id string) []byte {
	note := fmt.Sprintf("_Where this stands is in `state.yaml`: run `layrgo spec status %s`._", id)
	lines := strings.Split(string(b), "\n")
	for i, line := range lines {
		if strings.HasPrefix(line, "# ") {
			nl := ""
			if strings.HasSuffix(line, "\r") {
				nl = "\r"
			}
			rest := append([]string{line, nl, note + nl}, lines[i+1:]...)
			return []byte(strings.Join(append(lines[:i:i], rest...), "\n"))
		}
	}
	return b
}

// addUnits gives a plan approved before "layrgo spec" one unit for the whole
// feature, unless it already has units.
func addUnits(b []byte, sp spec, hasTasks bool) []byte {
	for _, line := range strings.Split(string(b), "\n") {
		if strings.TrimSpace(line) == unitsHeading {
			return b
		}
	}
	nl := "\n"
	if bytes.Contains(b, []byte("\r\n")) {
		nl = "\r\n"
	}
	var u strings.Builder
	fmt.Fprintf(&u, "%s## Units%s%s### U1: %s%s%s- Criteria: %s%s%s", nl, nl, nl, sp.title, nl, nl, strings.Join(sp.criteria, ", "), nl, nl)
	u.WriteString("The whole feature, as approved before this project moved to `layrgo spec`.")
	if hasTasks {
		u.WriteString(" Its tasks are in [tasks.md](tasks.md).")
	}
	u.WriteString(nl)
	out := bytes.TrimRight(b, "\r\n")
	return append(append(out, []byte(nl)...), []byte(u.String())...)
}

// ApplyWrites writes the files of a migration. Each one must still be as it
// was planned against.
func ApplyWrites(root string, writes []Write) error {
	for _, w := range writes {
		p := filepath.Join(root, filepath.FromSlash(w.Path))
		now, err := os.ReadFile(p)
		switch {
		case w.Old == nil && err == nil:
			return fmt.Errorf("%s was created by something else meanwhile", w.Path)
		case w.Old != nil && (err != nil || !bytes.Equal(now, w.Old)):
			return fmt.Errorf("%s changed meanwhile", w.Path)
		}
		if err := writeFile(p, w.Content, w.Old == nil); err != nil {
			return fmt.Errorf("%s: %w", w.Path, err)
		}
	}
	return nil
}
