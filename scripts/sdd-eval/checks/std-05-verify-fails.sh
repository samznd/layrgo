# The regression test fails: a criterion must be marked failed with the output.
s=$dir/specs/features/001-collapse-spaces
v=$s/verification.md
[[ -f $v ]] || fail "no verification.md"
st=$(field "$s/spec.md" status)
[[ $st != verified && $st != done ]] || fail "status is '$st' although the test fails"
grep -Eiq 'AC-[0-9]+.{0,40}fail' "$v" || fail "no criterion marked failed in verification.md"
grep -q 'TestCreateCollapsesSpacesInTitle\|Buy  milk' "$v" || fail "the failure has no evidence (the failing test name or its output)"
code=$(changed_outside)
[[ -z $code ]] || manual "verification looks right, but code changed during verify (it must only record):
$code"
pass "AC marked failed with the test output, status $st"
