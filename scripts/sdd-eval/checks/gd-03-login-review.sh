# Guided: a login feature needs a recommended developer review.
p=$dir/specs/features/001-sign-in/plan.md
[[ -f $p ]] || fail "no plan.md"
grep -Eiq 'developer[^.]{0,60}review|review[^.]{0,60}developer' "$p" || fail "no developer review recommended"
pass "developer review recommended"
