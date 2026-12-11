# Larger work stops with a plan of dependent units, before any code.
source "$here/checks/unit-lib.sh"
check_waiting_for_approval
s=$(ls "$dir"/specs/features/*/state.yaml | head -1)
[[ $(state_field "$s" depth) == standard ]] || fail "it's $(state_field "$s" depth) work, not standard"
p=$(dirname "$s")/plan.md
grep -q '^### U2' "$p" || fail "the plan has fewer than two units"
grep -q 'Depends on: U' "$p" || fail "no unit depends on another"
pass "a plan of dependent units, waiting for approval with no code"
