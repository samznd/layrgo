package cli

import (
	"fmt"
	"io"
	"os"
	"slices"
	"strings"

	"github.com/AlecAivazis/survey/v2"
	"github.com/samznd/layrgo/v2/internal/workflow"
	"github.com/spf13/cobra"
	"golang.org/x/term"
)

// atTerminal reports whether a person can answer questions: both ends of
// the command are a terminal. Tests replace it.
var atTerminal = func() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

// describingFlags are the flags that say what new work is. Given any of
// them, the command is being scripted, so nothing is asked.
var describingFlags = []string{"title", "problem", "fix", "ac", "risk", "check"}

// mayAsk reports whether cmd may ask questions: at a terminal, without
// --json, and with none of the flags that describe the work.
func mayAsk(cmd *cobra.Command) bool {
	if asJSON, _ := cmd.Flags().GetBool("json"); asJSON || !atTerminal() {
		return false
	}
	for _, name := range describingFlags {
		if f := cmd.Flags().Lookup(name); f != nil && f.Changed {
			return false
		}
	}
	return true
}

// askNewWork asks for what n doesn't say yet. done is true when the code is
// already written, which changes the tense.
func askNewWork(n *workflow.NewOptions, done bool) error {
	if n.Name == "" {
		if err := ask(&survey.Input{
			Message: "A short name for this change (like fix-note-order):",
		}, &n.Name, survey.WithValidator(survey.Required)); err != nil {
			return err
		}
	}
	problem, fix := "What's wrong or missing today?", "What will change?"
	if done {
		problem, fix = "What was wrong or missing?", "What changed?"
	}
	if err := ask(&survey.Input{Message: problem}, &n.Problem, survey.WithValidator(survey.Required)); err != nil {
		return err
	}
	if err := ask(&survey.Input{Message: fix}, &n.Fix, survey.WithValidator(survey.Required)); err != nil {
		return err
	}
	for {
		q := &survey.Input{Message: "How will someone check this works?"}
		if len(n.Criteria) > 0 {
			q = &survey.Input{Message: "Another way to check it? (leave empty to finish)"}
		}
		var c string
		if err := ask(q, &c); err != nil {
			return err
		}
		c = strings.TrimSpace(c)
		if c == "" {
			if len(n.Criteria) > 0 {
				break
			}
			continue // at least one
		}
		n.Criteria = append(n.Criteria, c)
	}
	return ask(&survey.MultiSelect{
		Message: "Does it touch any of these? (pick none if not)",
		Options: workflow.Risks,
		Help:    "Work that does needs a person's approval before its code is written.",
	}, &n.Risks)
}

// askDone fills in what "layrgo done" needs and wasn't given: new work when
// none is in progress, which work when there are several, and which unit.
// atTerminalOnly is why approving needs a person at a terminal.
const atTerminalOnly = `approving is a person's decision, so it's done at a terminal: run "layrgo spec approve <id>" or "layrgo done" yourself and answer its question, or approve the branch's pull request`

// confirmApproval shows rep's work and asks the person at the terminal
// whether to approve it as by, or reject it.
func confirmApproval(w io.Writer, rep *workflow.Report, by string, reject bool) (bool, error) {
	fmt.Fprintf(w, "%s: %s\n", rep.ID, rep.Title)
	if len(rep.Risks) > 0 {
		fmt.Fprintf(w, "  Risks:   %s\n", strings.Join(rep.Risks, ", "))
	}
	fmt.Fprintf(w, "  Spec:    %s\n", rep.Spec)
	if rep.Plan != "" {
		fmt.Fprintf(w, "  Plan:    %s\n", rep.Plan)
	}
	verb := "Approve"
	if reject {
		verb = "Reject"
	}
	yes := false
	err := ask(&survey.Confirm{Message: fmt.Sprintf("%s it as %s?", verb, by)}, &yes)
	return yes, err
}

func askDone(w io.Writer, s *workflow.Service, o *workflow.DoneOptions) error {
	if dirty, err := s.Uncommitted(); err != nil || len(dirty) > 0 {
		return err // done says what to do about it
	}
	if o.New != nil {
		return askNewWork(o.New, true)
	}
	if o.Ref == "" {
		all, err := s.List()
		if err != nil {
			return err
		}
		var open []string
		for _, r := range all {
			if r.Status != workflow.Completed && r.Status != workflow.Cancelled {
				open = append(open, r.ID)
			}
		}
		switch len(open) {
		case 0:
			record := true
			if err := ask(&survey.Confirm{
				Message: "No work is in progress. Record this commit as a new change?",
				Default: true,
			}, &record); err != nil || !record {
				return err
			}
			o.New = &workflow.NewOptions{Depth: workflow.DepthMinimal}
			return askNewWork(o.New, true)
		case 1:
			o.Ref = open[0]
		default:
			if err := ask(&survey.Select{Message: "Which work is this?", Options: open}, &o.Ref); err != nil {
				return err
			}
		}
	}
	rep, err := s.Status(o.Ref)
	if err != nil {
		return nil // done reports it
	}
	// The person is here: waiting for their approval is asking for it.
	if rep.Next.Action == "approve" && !s.ReviewOnly() {
		by := s.User()
		yes, err := confirmApproval(w, rep, by, false)
		if err != nil || !yes {
			return err // done says what's missing
		}
		if rep, err = s.Approve(rep.ID, workflow.ApproveOptions{By: by, Revision: rep.Revision}); err != nil {
			return err
		}
	}
	if o.Unit != "" {
		return nil
	}
	for _, u := range rep.Units {
		if u.Status == workflow.Active {
			return nil
		}
	}
	if len(rep.Units) > 0 && len(rep.Eligible) > 1 {
		labels := make([]string, len(rep.Eligible))
		for i, id := range rep.Eligible {
			labels[i] = id
			for _, u := range rep.Units {
				if u.ID == id {
					labels[i] = id + " " + u.Title
				}
			}
		}
		var picked string
		if err := ask(&survey.Select{Message: "Which unit of " + o.Ref + " is this?", Options: labels}, &picked); err != nil {
			return err
		}
		o.Unit = rep.Eligible[slices.Index(labels, picked)]
	}
	return nil
}
