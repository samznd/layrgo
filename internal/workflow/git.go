package workflow

import (
	"bytes"
	"errors"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// Repo is what the workflow asks of version control.
type Repo interface {
	// Head returns the current commit.
	Head() (string, error)
	// Dirty lists uncommitted files, without Layrgo's own state files.
	Dirty() ([]string, error)
	// ChangedSince reports whether the files at commit differ from the current
	// commit, without Layrgo's own state files. A commit that no longer exists
	// counts as changed.
	ChangedSince(commit string) (bool, error)
	// User returns the name commits are made with, or "unknown".
	User() string
	// LockPath returns a path for a lock file, out of the working tree.
	LockPath(name string) (string, error)
}

// Git is the Repo of a Git working tree.
type Git struct{ Root string }

// stateFiles excludes state.yaml files: recording evidence changes one, and
// must not put that same evidence out of date.
const stateFiles = ":(exclude,glob)" + FeaturesDir + "/*/" + stateFile

func (g Git) run(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = g.Root
	cmd.Env = append(os.Environ(), "GIT_OPTIONAL_LOCKS=0")
	var stderr bytes.Buffer
	cmd.Stderr = &stderr
	out, err := cmd.Output()
	if err != nil {
		if msg := strings.TrimSpace(stderr.String()); msg != "" {
			return "", fmt.Errorf("git %s: %s: %w", args[0], msg, err)
		}
		return "", fmt.Errorf("git %s: %w", args[0], err)
	}
	return string(out), nil
}

// TopLevel returns the root of the working tree Root is in.
func (g Git) TopLevel() (string, error) {
	out, err := g.run("rev-parse", "--show-toplevel")
	return strings.TrimRight(out, "\r\n"), err
}

func (g Git) Head() (string, error) {
	out, err := g.run("rev-parse", "--verify", "HEAD^{commit}")
	if err != nil {
		return "", errors.New("this needs a Git repository with at least one commit")
	}
	return strings.TrimSpace(out), nil
}

func (g Git) Dirty() ([]string, error) {
	out, err := g.run("status", "--porcelain=v1", "-z", "--no-renames", "--untracked-files=all", "--", ".", stateFiles)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, entry := range strings.Split(out, "\x00") {
		if len(entry) > 3 {
			files = append(files, entry[3:]) // "XY path"
		}
	}
	return files, nil
}

// Uncommitted lists every file that differs from the last commit, untracked
// ones included, state files too.
func (g Git) Uncommitted() ([]string, error) {
	out, err := g.run("status", "--porcelain=v1", "-z", "--no-renames", "--untracked-files=all")
	if err != nil {
		return nil, err
	}
	var files []string
	for _, entry := range strings.Split(out, "\x00") {
		if len(entry) > 3 {
			files = append(files, entry[3:])
		}
	}
	return files, nil
}

func (g Git) ChangedSince(commit string) (bool, error) {
	if _, err := g.run("rev-parse", "--verify", "--quiet", commit+"^{commit}"); err != nil {
		return true, nil
	}
	_, err := g.run("diff", "--quiet", "--no-ext-diff", commit, "HEAD", "--", ".", stateFiles)
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() == 1 {
		return true, nil
	}
	return false, err
}

func (g Git) User() string {
	out, err := g.run("config", "user.name")
	if name := strings.TrimSpace(out); err == nil && name != "" {
		return name
	}
	return "unknown"
}

func (g Git) LockPath(name string) (string, error) {
	out, err := g.run("rev-parse", "--git-path", "layrgo-"+name+".lock")
	if err != nil {
		return "", err
	}
	p := strings.TrimRight(out, "\r\n")
	if !filepath.IsAbs(p) {
		p = filepath.Join(g.Root, p)
	}
	return p, nil
}
