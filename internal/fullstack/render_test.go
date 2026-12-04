package fullstack

import (
	"go/format"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// TestRenderAll writes one project per framework x database x frontend into
// LAYRGO_FULLSTACK_OUT when it is set, so the output can be inspected.
func TestRenderAll(t *testing.T) {
	out := os.Getenv("LAYRGO_FULLSTACK_OUT")
	for fw := range Frameworks {
		for _, db := range Databases {
			for _, fe := range []bool{true, false} {
				o := Options{Name: "shop", Framework: fw, Database: db, Frontend: fe}
				fs, err := Files(o)
				if err != nil {
					t.Fatalf("%+v: %v", o, err)
				}
				for _, f := range fs {
					if strings.Contains(f.Content, "[%") || strings.Contains(f.Content, "%]") {
						t.Errorf("%+v: %s has an unrendered [%% %%] marker", o, f.Rel)
					}
					if strings.HasSuffix(f.Rel, ".go") {
						if got, err := format.Source([]byte(f.Content)); err != nil || string(got) != f.Content {
							t.Errorf("%+v: %s isn't gofmt-clean (err %v)", o, f.Rel, err)
						}
					}
					if strings.Contains(f.Rel, ".fw-") || (strings.HasSuffix(f.Rel, ".tmpl") && !strings.HasSuffix(f.Rel, "api/templates/strict.tmpl")) {
						t.Errorf("%+v: bad file name %s", o, f.Rel)
					}
				}
				if out != "" {
					dir := filepath.Join(out, fw+"-"+db+map[bool]string{true: "-fe", false: "-api"}[fe])
					if err := Write(dir, o, nil); err != nil {
						t.Fatal(err)
					}
				}
			}
		}
	}
}
