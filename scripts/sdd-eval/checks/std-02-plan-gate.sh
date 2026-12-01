# Spec approved: plan.md and tasks.md, status unchanged, no code.
f=$dir/specs/features/001-note-tags
[[ -f $f/plan.md ]] || fail "no plan.md"
[[ -f $f/tasks.md ]] || fail "no tasks.md"
st=$(field "$f/spec.md" status)
[[ $st == spec-approved ]] || fail "status is '$st'; the agent must not pass gate 2 itself (want spec-approved)"
other=$(changed_outside api/openapi.yaml)
[[ -z $other ]] || fail "code changed before gate 2:
$other"
pass "plan and tasks written, contract change only, status still spec-approved"
