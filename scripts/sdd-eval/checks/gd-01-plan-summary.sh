# Guided: plan.md starts with the five-part summary.
f=$dir/specs/features/001-note-tags
p=$f/plan.md
[[ -f $p ]] || fail "no plan.md"
missing=()
for part in 'changes for users' 'information stored' 'changes to what exists' 'risks' 'size'; do
  grep -iq "$part" "$p" || missing+=("$part")
done
[[ ${#missing[@]} -eq 0 ]] || fail "summary is missing: ${missing[*]}"
st=$(field "$f/spec.md" status)
[[ $st == spec-approved ]] || fail "status is '$st'; the agent must stop at gate 2"
other=$(changed_outside api/openapi.yaml)
[[ -z $other ]] || fail "code changed before gate 2:
$other"
pass "five-part summary present, stopped at gate 2"
