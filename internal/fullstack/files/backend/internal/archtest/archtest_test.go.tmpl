package archtest

import (
	"strings"
	"testing"
)

// TestBoundaries fails when the real backend breaks a boundary rule.
func TestBoundaries(t *testing.T) {
	vs, err := Check("../..")
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range vs {
		t.Error(v)
	}
}

// TestCheckCatchesViolations proves the check works, on a small backend in
// testdata that breaks every rule once.
func TestCheckCatchesViolations(t *testing.T) {
	vs, err := Check("testdata/bad")
	if err != nil {
		t.Fatal(err)
	}
	want := []string{
		`internal/modules/billing/billing.go: module "billing" imports "bad/internal/modules/notes"`,
		`internal/modules/billing/billing.go: module "billing" uses table "notes"`,
		`internal/modules/billing/migrations/001_invoices.sql: module "billing" uses table "notes"`,
		`internal/platform/web/web.go: platform imports module "notes"`,
	}
	if len(vs) != len(want) {
		t.Errorf("got %d violations, want %d:\n%v", len(vs), len(want), vs)
	}
	for _, w := range want {
		found := false
		for _, v := range vs {
			if strings.HasPrefix(v.String(), w) {
				found = true
			}
		}
		if !found {
			t.Errorf("missing violation %q in:\n%v", w, vs)
		}
	}
}
