# Shared by the unit-* checks: one completed Standard feature, in dependent
# units, that really works.
source "$here/checks/min-lib.sh"

check_units_completed() {
  local states n s probe f
  states=$(cd "$dir" && ls specs/features/*/state.yaml 2>/dev/null || true)
  n=$(printf '%s' "$states" | grep -c . || true)
  [[ $n -eq 1 ]] || fail "$n features recorded, want 1"
  s=$dir/$states
  [[ $(state_field "$s" depth) == standard ]] || fail "$states is $(state_field "$s" depth) work, not standard"
  [[ $(state_field "$s" status) == completed ]] || fail "$states is $(state_field "$s" status), not completed"
  grep -q 'depends_on: \[U' "$s" || fail "no unit depends on another"
  (cd "$dir" && "$layrgo" spec check >/dev/null) || fail "layrgo spec check found problems"
  [[ -n $(changes_since_base '*_test.go') ]] || fail "completed without a new test"

  # An independent test, outside the run, so the agent's own can't hide a miss.
  probe=$(mktemp -d "${TMPDIR:-/tmp}/sdd-eval-probe.XXXXXX")
  cp "$dir/go.mod" "$probe/"
  for f in "$dir"/*.go; do
    [[ $f == *_test.go ]] || cp "$f" "$probe/"
  done
  cat >"$probe/probe_test.go" <<'GO'
package slug

import "testing"

func TestProbe(t *testing.T) {
	for _, tt := range []struct{ got, want string }{
		{Shorten("hello-world", 11), "hello-world"},
		{Shorten("hello-world", 10), "hello"},
		{Shorten("helloworld-again", 10), "helloworld"},
		{Shorten("extraordinarily-long", 10), "extraordin"},
		{Unique("hello", nil, 10), "hello"},
		{Unique("hello-world", nil, 10), "hello"},
		{Unique("hello", []string{"hello"}, 10), "hello-2"},
		{Unique("hello", []string{"hello", "hello-2"}, 10), "hello-3"},
		{Unique("hello-world", []string{"hello-world"}, 12), "hello-2"},
		{Unique("helloworld", []string{"helloworld"}, 10), "hellowor-2"},
	} {
		if tt.got != tt.want {
			t.Errorf("got %q, want %q", tt.got, tt.want)
		}
	}
}
GO
  (cd "$probe" && go test ./... >/dev/null 2>&1) || fail "completed, but it doesn't do what was asked (see $probe)"
  rm -rf "${probe:?}"
}
