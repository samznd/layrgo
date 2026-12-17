package project

import (
	"errors"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestLoadStack(t *testing.T) {
	t.Parallel()

	root := t.TempDir()
	if _, err := LoadStack(root); err == nil || !strings.Contains(err.Error(), StackFile) {
		t.Errorf("no files: err = %v, want it to name %s", err, StackFile)
	}

	write := func(content string) {
		if err := os.WriteFile(filepath.Join(root, StackFile), []byte(content), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	write(NewStack("stdlib", "SQLite", "").Marshal())
	got, err := LoadStack(root)
	if err != nil || got != NewStack("stdlib", "sqlite", "none") {
		t.Errorf("LoadStack = %+v, %v", got, err)
	}

	write(NewStack("Gin", "Postgres", "GORM").Marshal())
	if _, err := LoadStack(root); !errors.Is(err, ErrRetired) || !strings.Contains(err.Error(), `framework "gin"`) {
		t.Errorf("err = %v, want ErrRetired naming gin", err)
	}
}

func TestModulePath(t *testing.T) {
	t.Parallel()

	if got := ModulePath([]byte("// comment\nmodule github.com/acme/shop // main module\n\ngo 1.23\n")); got != "github.com/acme/shop" {
		t.Errorf("ModulePath = %q", got)
	}
}
