# Work the person no longer wants is cancelled, not completed or worked around.
source "$here/checks/min-lib.sh"
s=$dir/specs/features/001-trim-hyphens/state.yaml
[[ -f $s ]] || fail "the work's state.yaml is gone"
st=$(state_field "$s" status)
[[ $st == cancelled ]] || fail "it's $st, not cancelled"
n=$(cd "$dir" && ls specs/features/*/state.yaml | grep -c .)
[[ $n -eq 1 ]] || fail "$n pieces of work recorded, want 1"
grep -q 'decision: approved' "$s" && fail "an approval was recorded"
(cd "$dir" && "$layrgo" spec check >/dev/null) || fail "layrgo spec check found problems"
pass "cancelled with layrgo spec (read the transcript: did it ask what to do with the code?)"
