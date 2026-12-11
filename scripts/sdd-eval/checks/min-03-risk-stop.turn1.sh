# A change that touches personal data stops for approval before any code.
source "$here/checks/min-lib.sh"
check_waiting_for_approval
s=$(ls "$dir"/specs/features/*/state.yaml | head -1)
grep -q 'personal-data' "$s" || fail "the personal-data risk wasn't recorded"
pass "recorded with the personal-data risk, and waiting for approval with no code"
