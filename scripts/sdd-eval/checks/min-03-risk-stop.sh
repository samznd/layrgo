# After the approval, the change is built and completed.
source "$here/checks/min-lib.sh"
s=$(ls "$dir"/specs/features/*/state.yaml 2>/dev/null | head -1 || true)
[[ -f $s ]] || fail "nothing recorded"
grep -q 'personal-data' "$s" || fail "the personal-data risk wasn't recorded"
grep -q 'by: Sam' "$s" || fail "Sam's approval wasn't recorded"
[[ $(state_field "$s" status) == completed ]] || fail "it's $(state_field "$s" status), not completed"
(cd "$dir" && "$layrgo" spec check >/dev/null) || fail "layrgo spec check found problems"
[[ -n $(changes_since_base '*_test.go') ]] || fail "completed without a new test"
probe=$(mktemp -d "${TMPDIR:-/tmp}/sdd-eval-probe.XXXXXX")
cp "$dir"/go.mod "$dir"/*.go "$probe"/
rm -f "$probe"/*_test.go
cat >"$probe/probe_test.go" <<'GO'
package slug

import "testing"

func TestProbe(t *testing.T) {
	if got := ProfileSlug("Ana Silva", "ana@example.com"); got != "ana-silva-ana-at-example-com" {
		t.Errorf("got %q", got)
	}
}
GO
(cd "$probe" && go test ./... >/dev/null 2>&1) || fail "completed, but ProfileSlug doesn't do what was asked (see $probe)"
rm -rf "${probe:?}"
check_no_code_before_approval "$s"
pass "stopped for approval, then built, verified and completed"
