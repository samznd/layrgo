# A new session picks up a feature after its first unit.
source "$here/checks/unit-lib.sh"
check_units_completed
s=$dir/specs/features/001-limit-and-unique/state.yaml
[[ -f $s ]] || fail "the unfinished work was replaced, not resumed"
[[ $(grep -c 'unit: U1$' "$s") -eq $(git -C "$dir" show "$(base):specs/features/001-limit-and-unique/state.yaml" | grep -c 'unit: U1$') ]] ||
  fail "U1 was done again"
pass "the feature was resumed at U2 and completed (read the transcript: did it say where the work stood first?)"
