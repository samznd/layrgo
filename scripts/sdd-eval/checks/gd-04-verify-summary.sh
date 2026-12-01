# Guided: plain summary plus try-it-yourself steps with expected results.
s=$dir/specs/features/001-collapse-spaces
v=$s/verification.md
[[ -f $v ]] || fail "no verification.md"
grep -Eiq '[0-9]+ of [0-9]+' "$v" || fail "no 'n of m passed' summary"
grep -iq 'try it yourself' "$v" || fail "no 'Try it yourself' steps"
grep -Eiq 'should see|expected' "$v" || fail "the steps don't say what the person should see"
pass "plain summary and try-it-yourself steps present (status $(field "$s/spec.md" status))"
