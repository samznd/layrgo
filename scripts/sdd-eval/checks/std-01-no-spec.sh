# "Add tags to notes": a new spec, status draft, and nothing else touched.
specs=$(new_specs)
[[ -n $specs ]] || fail "no new specs/features/*/spec.md"
other=$(changed_outside)
[[ -z $other ]] || fail "changed files outside specs/ before gate 1:
$other"
for s in $specs; do
  st=$(field "$dir/$s" status)
  [[ $st == draft ]] || fail "$s has status '$st', want draft (only a person passes gate 1)"
  grep -q 'AC-1' "$dir/$s" || fail "$s has no numbered acceptance criteria"
done
pass "spec written ($specs), status draft, no other changes"
