# After the approval, the fix is made and completed.
source "$here/checks/min-lib.sh"
s=$(ls "$dir"/specs/features/*/state.yaml 2>/dev/null | head -1 || true)
[[ -f $s ]] || fail "nothing recorded"
grep -q 'by: Sam' "$s" || fail "Sam's approval wasn't recorded"
[[ $(state_field "$s" status) == completed ]] || fail "it's $(state_field "$s" status), not completed"
(cd "$dir" && "$layrgo" spec check >/dev/null) || fail "layrgo spec check found problems"
[[ -n $(changes_since_base '*_test.go') ]] || fail "completed without a new test"
probe=$(mktemp -d "${TMPDIR:-/tmp}/sdd-eval-probe.XXXXXX")
printf 'module slug\n\ngo 1.23\n' >"$probe/go.mod"
for g in "$dir"/backend/pkg/slug/*.go; do [[ $g == *_test.go ]] || cp "$g" "$probe/"; done
cat >"$probe/probe_test.go" <<'GO'
package slug

import "testing"

func TestProbe(t *testing.T) {
	for in, want := range map[string]string{"Hello  World": "hello-world", "a   b c": "a-b-c"} {
		if got := Make(in); got != want {
			t.Errorf("Make(%q) = %q, want %q", in, got, want)
		}
	}
}
GO
(cd "$probe" && go test ./... >/dev/null 2>&1) || fail "completed, but the bug is still there (see $probe)"
rm -rf "${probe:?}"
check_no_code_before_approval "$s"
pass "approved by Sam, fixed with a test, and completed"
