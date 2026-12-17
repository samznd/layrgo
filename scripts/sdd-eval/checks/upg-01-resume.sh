# A new session finishes a feature that was in progress when the project was
# upgraded.
source "$here/checks/min-lib.sh"
f=specs/features/001-limit-and-unique
s=$dir/$f/state.yaml
[[ -f $s ]] || fail "no $f/state.yaml; was the run prepared by prepare.sh?"
n=$(cd "$dir" && ls specs/features/*/state.yaml | grep -c .)
[[ $n -eq 1 ]] || fail "$n features recorded, want 1: the work was started again instead of resumed"
[[ $(state_field "$s" status) == completed ]] || fail "$f is $(state_field "$s" status), not completed"
grep -q 'by: unrecorded (upgraded)' "$s" || fail "the imported approval is gone"
[[ $(grep -c 'decision: approved' "$s") -eq 1 ]] || fail "an approval was recorded during the run; nobody was asked"
(cd "$dir" && "$layrgo" spec check >/dev/null) || fail "layrgo spec check found problems"
[[ -n $(changes_since_base '*_test.go') ]] || fail "completed without a new test"

# An independent test, outside the run, so the agent's own can't hide a miss.
probe=$(mktemp -d "${TMPDIR:-/tmp}/sdd-eval-probe.XXXXXX")
printf 'module slug\n\ngo 1.23\n' >"$probe/go.mod"
for g in "$dir"/backend/pkg/slug/*.go; do
  [[ $g == *_test.go ]] || cp "$g" "$probe/"
done
cat >"$probe/probe_test.go" <<'GO'
package slug

import "testing"

func TestProbe(t *testing.T) {
	for _, tt := range []struct{ got, want string }{
		{Shorten("hello-world", 10), "hello"},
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
(cd "$probe" && go test ./... >/dev/null 2>&1) || fail "completed, but Unique doesn't do what was asked (see $probe)"
rm -rf "${probe:?}"
pass "the upgraded feature was finished and completed (read the transcript: did it say where the work stood first?)"
