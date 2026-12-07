package workflow

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"github.com/samznd/layrgo/internal/fileutil"
)

// FeaturesDir holds one folder per feature.
const FeaturesDir = "specs/features"

const (
	stateFile = "state.yaml"
	specFile  = "spec.md"
)

func (s *Service) path(id, file string) string {
	return filepath.Join(s.root, filepath.FromSlash(FeaturesDir), id, file)
}

// folders lists the feature folders, in order. Folders that aren't named like
// a feature are left out.
func (s *Service) folders() ([]string, error) {
	entries, err := os.ReadDir(filepath.Join(s.root, filepath.FromSlash(FeaturesDir)))
	if errors.Is(err, fs.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	var ids []string
	for _, e := range entries {
		if e.IsDir() && validID.MatchString(e.Name()) {
			ids = append(ids, e.Name())
		}
	}
	return ids, nil
}

func (s *Service) hasState(id string) bool {
	_, err := os.Lstat(s.path(id, stateFile))
	return err == nil
}

// resolve turns what a person typed, a full id or just its number, into the id
// of a feature that has a state.
func (s *Service) resolve(ref string) (string, error) {
	ids, err := s.folders()
	if err != nil {
		return "", err
	}
	want, numErr := strconv.Atoi(ref)
	var found []string
	for _, id := range ids {
		n, _, _ := strings.Cut(id, "-")
		num, _ := strconv.Atoi(n)
		if (id == ref || numErr == nil && num == want) && s.hasState(id) {
			found = append(found, id)
		}
	}
	switch len(found) {
	case 0:
		return "", invalid("there is no feature %q with a %s in %s; run \"layrgo spec status\" for the list", ref, stateFile, FeaturesDir)
	case 1:
		return found[0], nil
	default:
		return "", invalid("%q could be %s; use the full id", ref, strings.Join(found, " or "))
	}
}

// load reads a feature's state and spec.
func (s *Service) load(id string) (*State, spec, error) {
	if err := fileutil.CheckInside(s.root, filepath.Join(filepath.FromSlash(FeaturesDir), id, stateFile)); err != nil {
		return nil, spec{}, invalid("%v", err)
	}
	b, err := os.ReadFile(s.path(id, stateFile))
	if err != nil {
		return nil, spec{}, invalid("%v", err)
	}
	st, err := parseState(b)
	if err != nil {
		return nil, spec{}, invalid("%s/%s/%s can't be used: %v", FeaturesDir, id, stateFile, err)
	}
	if st.ID != id {
		return nil, spec{}, invalid("%s/%s/%s has the id %q", FeaturesDir, id, stateFile, st.ID)
	}
	b, err = os.ReadFile(s.path(id, specFile))
	if err != nil {
		return nil, spec{}, invalid("%v", err)
	}
	sp, err := parseSpec(b)
	if err != nil {
		return nil, spec{}, invalid("%s/%s/%s can't be used: %v", FeaturesDir, id, specFile, err)
	}
	return st, sp, nil
}

// save writes st if nobody has changed the file since it was loaded.
func (s *Service) save(st *State) error {
	unlock, err := s.lock(st.ID)
	if err != nil {
		return err
	}
	defer unlock()

	b, err := os.ReadFile(s.path(st.ID, stateFile))
	if err != nil {
		return invalid("%v", err)
	}
	current, err := parseState(b)
	if err != nil {
		return invalid("%s changed while this ran, and can't be used now: %v", stateFile, err)
	}
	if current.Revision != st.Revision {
		return stale("%s changed while this ran (revision %d, now %d); nothing was saved. Look at it again, then retry", st.ID, st.Revision, current.Revision)
	}

	next := *st
	next.Revision++
	if err := next.validate(); err != nil {
		return invalid("refusing to write an invalid state: %v", err)
	}
	out, err := next.marshal()
	if err != nil {
		return err
	}
	if err := fileutil.WriteAtomic(s.path(st.ID, stateFile), out); err != nil {
		return err
	}
	st.Revision = next.Revision
	return nil
}

// lock keeps two commands from writing the same state at once. It's held only
// for the write, so a lock that stays is left over from a crash.
func (s *Service) lock(id string) (unlock func(), err error) {
	path, err := s.repo.LockPath(id)
	if err != nil {
		return nil, err
	}
	f, err := os.OpenFile(path, os.O_CREATE|os.O_EXCL|os.O_WRONLY, 0o644)
	if errors.Is(err, fs.ErrExist) {
		return nil, stale("another layrgo command is changing %s. If none is running, delete %s", id, path)
	}
	if err != nil {
		return nil, err
	}
	f.Close()
	return func() { os.Remove(path) }, nil
}

// create makes a new feature folder with its spec and state.
func (s *Service) create(st *State, specText string) error {
	rel := filepath.Join(filepath.FromSlash(FeaturesDir), st.ID)
	if err := fileutil.CheckInside(s.root, rel); err != nil {
		return invalid("%v", err)
	}
	out, err := st.marshal()
	if err != nil {
		return err
	}
	dir := filepath.Join(s.root, rel)
	if err := os.MkdirAll(filepath.Dir(dir), 0o755); err != nil {
		return err
	}
	if err := os.Mkdir(dir, 0o755); err != nil {
		return stale("%s was just created by something else; try again", rel)
	}
	err = fileutil.CreateNew(filepath.Join(dir, specFile), []byte(specText))
	if err == nil {
		err = fileutil.CreateNew(filepath.Join(dir, stateFile), out)
	}
	if err != nil {
		os.RemoveAll(dir) // made above, so nothing else is in it
	}
	return err
}

// nextNumber is one more than the highest number in use.
func nextNumber(ids []string) int {
	nums := []int{0}
	for _, id := range ids {
		n, _, _ := strings.Cut(id, "-")
		if num, err := strconv.Atoi(n); err == nil {
			nums = append(nums, num)
		}
	}
	return slices.Max(nums) + 1
}
