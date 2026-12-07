// Package fileutil provides small filesystem helpers for writing generated files.
package fileutil

import (
	"fmt"
	"os"
	"path/filepath"
)

// CreateFile writes content to path, creating parent directories as needed.
// It prints nothing; callers handle progress output.
func CreateFile(filePath, content string) error {
	if err := os.MkdirAll(filepath.Dir(filePath), 0o755); err != nil {
		return fmt.Errorf("create parent dir for %s: %w", filePath, err)
	}

	if err := os.WriteFile(filePath, []byte(content), 0o644); err != nil {
		return fmt.Errorf("write %s: %w", filePath, err)
	}
	return nil
}

// WriteAtomic replaces path with content in one step: a reader, or a crash,
// sees the old file or the new one, never half of it. It keeps the file's
// permissions, and writes through a symlink rather than replacing it.
func WriteAtomic(path string, content []byte) error {
	if resolved, err := filepath.EvalSymlinks(path); err == nil {
		path = resolved
	}
	mode := os.FileMode(0o644)
	if info, err := os.Stat(path); err == nil {
		mode = info.Mode().Perm()
	}

	tmp, err := os.CreateTemp(filepath.Dir(path), ".layrgo-*.tmp")
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	defer os.Remove(tmp.Name()) // a no-op once renamed

	_, err = tmp.Write(content)
	if err == nil {
		err = tmp.Chmod(mode)
	}
	if err == nil {
		err = tmp.Sync()
	}
	if closeErr := tmp.Close(); err == nil {
		err = closeErr
	}
	if err == nil {
		err = os.Rename(tmp.Name(), path)
	}
	if err != nil {
		return fmt.Errorf("write %s: %w", path, err)
	}
	return nil
}

// CreateNew writes content to a path that must not exist yet, creating parent
// directories as needed. It never replaces a file.
func CreateNew(path string, content []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return fmt.Errorf("create parent dir for %s: %w", path, err)
	}
	f, err := os.OpenFile(path, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0o644)
	if err != nil {
		return err
	}
	_, err = f.Write(content)
	if closeErr := f.Close(); err == nil {
		err = closeErr
	}
	return err
}

// CheckInside reports an error when rel, followed through any symlinks that
// exist on the way, leaves root. A linked folder must not make Layrgo write
// outside the repository.
func CheckInside(root, rel string) error {
	realRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return err
	}
	if realRoot, err = filepath.Abs(realRoot); err != nil {
		return err
	}
	if !filepath.IsLocal(rel) {
		return fmt.Errorf("%s is outside the repository", rel)
	}
	// The deepest part that exists decides where the rest would be created.
	for p := filepath.Join(realRoot, rel); ; p = filepath.Dir(p) {
		if _, err := os.Lstat(p); err != nil {
			if os.IsNotExist(err) && p != realRoot {
				continue
			}
			return err
		}
		real, err := filepath.EvalSymlinks(p)
		if err != nil {
			return fmt.Errorf("%s: %w", rel, err) // e.g. a broken link
		}
		inside, err := filepath.Rel(realRoot, real)
		if err != nil || !filepath.IsLocal(inside) {
			return fmt.Errorf("%s leads outside the repository, to %s", rel, real)
		}
		return nil
	}
}
