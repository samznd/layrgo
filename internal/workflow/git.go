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
	// Dirty lists uncommitted changes to the code: changed tracked files, and
	// untracked files of the record under specs/features. It leaves out
	// Layrgo's own state files.
	Dirty() ([]string, error)
	// Untracked lists the other untracked files, which aren't ignored: files
	// on someone's machine that aren't part of the code, or new code nobody
	// added yet.
	Untracked() ([]string, error)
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

// recordFiles excludes the records under specs/features from what counts as
// code. Recording evidence changes them and must not put that evidence out of
// date, and evidence and approvals already hold the hash of the spec they were
// for, so a changed spec puts them out of date by itself.
const recordFiles = ":(exclude)" + FeaturesDir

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
	dirty, _, err := g.status()
	return dirty, err
}

func (g Git) Untracked() ([]string, error) {
	_, untracked, err := g.status()
	return untracked, err
}

// status splits what git status reports about the code, without the records
// under specs/features, into changes and untracked files.
func (g Git) status() (dirty, untracked []string, err error) {
	out, err := g.run("status", "--porcelain=v1", "-z", "--no-renames", "--untracked-files=all", "--", ".", recordFiles)
	if err != nil {
		return nil, nil, err
	}
	for _, entry := range strings.Split(out, "\x00") {
		if len(entry) <= 3 {
			continue
		}
		file := entry[3:] // "XY path"
		if entry[:2] == "??" {
			untracked = append(untracked, file)
		} else {
			dirty = append(dirty, file)
		}
	}
	return dirty, untracked, nil
}

// checkout makes a clean, temporary working tree of commit, and returns the
// folder that matches Root in it, and how to remove it.
func (g Git) checkout(commit string) (dir string, remove func(), err error) {
	top, err := g.TopLevel()
	if err != nil {
		return "", nil, err
	}
	// Both absolute and resolved: git reports the real path, and Root may be
	// relative or go through a link (as /var does on macOS).
	root, err := filepath.Abs(g.Root)
	if err == nil {
		root, err = filepath.EvalSymlinks(root)
	}
	if err != nil {
		return "", nil, err
	}
	if top, err = filepath.EvalSymlinks(top); err != nil {
		return "", nil, err
	}
	rel, err := filepath.Rel(top, root)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return "", nil, fmt.Errorf("%s isn't inside the repository at %s", g.Root, top)
	}
	tmp, err := os.MkdirTemp("", "layrgo-check-")
	if err != nil {
		return "", nil, err
	}
	remove = func() {
		if _, err := g.run("worktree", "remove", "--force", tmp); err != nil {
			_ = os.RemoveAll(tmp)
			_, _ = g.run("worktree", "prune")
		}
	}
	if _, err := g.run("worktree", "add", "--detach", "--quiet", tmp, commit); err != nil {
		_ = os.RemoveAll(tmp)
		return "", nil, err
	}
	return filepath.Join(tmp, rel), remove, nil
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
	_, err := g.run("diff", "--quiet", "--no-ext-diff", commit, "HEAD", "--", ".", recordFiles)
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
