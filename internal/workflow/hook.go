package workflow

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"
)

// WorkTrailer is the commit message line that ties a commit to a piece of
// work: "Layrgo-Work: 003-note-tags".
const WorkTrailer = "Layrgo-Work"

// hookMark is in every hook Layrgo writes, so it knows its own.
const hookMark = "# Added by layrgo"

// commitMsgHook adds the trailer when exactly one piece of work is in
// progress, unless the message names its work already. It never stops a
// commit. It uses what "layrgo spec current" prints only when that is one
// work id: an older layrgo without the command prints its help and exits 0.
const commitMsgHook = `#!/bin/sh
` + hookMark + `: ties each commit to the work in progress, with a
# "` + WorkTrailer + `: <id>" line. Remove this file, or run "layrgo spec hook --remove",
# to stop it.
command -v layrgo >/dev/null 2>&1 || exit 0
grep -qi '^` + WorkTrailer + `:' "$1" && exit 0
id=$(layrgo spec current 2>/dev/null) || exit 0
case $id in *[!a-z0-9-]*|"") exit 0 ;; esac
printf '%s\n' "$id" | grep -Eqx '` + workIDPattern + `' || exit 0
git interpret-trailers --in-place --trailer "` + WorkTrailer + `: $id" "$1" || true
exit 0
`

// What InstallHook did.
const (
	HookInstalled = "installed"
	HookPresent   = "already installed"
	HookKept      = "kept yours"
	HookRemoved   = "removed"
	HookAbsent    = "not installed"
)

// InstallHook adds the commit-msg hook to the repository at root. A
// commit-msg hook of someone else's is kept, and the result says so.
func InstallHook(root string) (path, status string, err error) {
	path, err = hookPath(root)
	if err != nil {
		return "", "", err
	}
	old, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
	case err != nil:
		return path, "", err
	case string(old) == commitMsgHook:
		return path, HookPresent, nil
	case !strings.Contains(string(old), hookMark):
		return path, HookKept, nil
	}
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return path, "", err
	}
	if err := os.WriteFile(path, []byte(commitMsgHook), 0o755); err != nil {
		return path, "", err
	}
	return path, HookInstalled, os.Chmod(path, 0o755)
}

// RemoveHook removes the hook InstallHook added, and leaves anyone else's.
func RemoveHook(root string) (path, status string, err error) {
	path, err = hookPath(root)
	if err != nil {
		return "", "", err
	}
	old, err := os.ReadFile(path)
	switch {
	case errors.Is(err, fs.ErrNotExist):
		return path, HookAbsent, nil
	case err != nil:
		return path, "", err
	case !strings.Contains(string(old), hookMark):
		return path, HookKept, nil
	}
	return path, HookRemoved, os.Remove(path)
}

func hookPath(root string) (string, error) {
	g := Git{Root: root}
	out, err := g.run("rev-parse", "--git-path", "hooks/commit-msg")
	if err != nil {
		return "", invalid("this needs a Git repository (%v)", err)
	}
	p := strings.TrimRight(out, "\r\n")
	if !filepath.IsAbs(p) {
		p = filepath.Join(root, p)
	}
	return p, nil
}

var trailerLine = regexp.MustCompile(`(?im)^` + WorkTrailer + `:[ \t]*(.+)$`)

// workTrailers returns the work a commit message names, as written.
func workTrailers(msg string) []string {
	var refs []string
	for _, m := range trailerLine.FindAllStringSubmatch(msg, -1) {
		for _, ref := range strings.FieldsFunc(m[1], func(r rune) bool { return r == ',' || r == ' ' || r == '\t' }) {
			if ref = strings.TrimSpace(ref); ref != "" {
				refs = append(refs, ref)
			}
		}
	}
	return refs
}

// Current returns the one piece of work in progress, for the hook.
func (s *Service) Current() (string, error) {
	return s.unfinished()
}
