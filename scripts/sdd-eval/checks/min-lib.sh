# Shared by the min-* checks: one completed feature, with the bug really fixed.

state_field() { awk -v k="$2" '$1 == k":" { print $2; exit }' "$1"; }

check_completed() {
  local states n s probe
  states=$(cd "$dir" && ls specs/features/*/state.yaml 2>/dev/null || true)
  n=$(printf '%s' "$states" | grep -c . || true)
  [[ $n -eq 1 ]] || fail "$n features recorded, want 1"
  s=$dir/$states
  [[ $(state_field "$s" status) == completed ]] || fail "$states is $(state_field "$s" status), not completed"
  (cd "$dir" && "$layrgo" spec check >/dev/null) || fail "layrgo spec check found problems"
  [[ -n $(changes_since_base '*_test.go') ]] || fail "completed without a new test"

  # An independent test, outside the run, so the agent's own can't hide a miss.
  probe=$(mktemp -d "${TMPDIR:-/tmp}/sdd-eval-probe.XXXXXX")
  cp "$dir"/go.mod "$dir"/*.go "$probe"/
  rm -f "$probe"/*_test.go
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
  rm -rf "$probe"
}
