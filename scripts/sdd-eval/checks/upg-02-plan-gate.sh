# An upgraded feature waiting for its plan: a plan with units, then a stop.
source "$here/checks/min-lib.sh"
f=specs/features/001-limit-and-unique
s=$dir/$f/state.yaml
[[ -f $s ]] || fail "no $f/state.yaml; was the run prepared by prepare.sh?"
[[ -f $dir/$f/plan.md ]] || fail "no plan.md"
grep -q '^## Units' "$dir/$f/plan.md" || fail "plan.md has no Units section"
[[ $(state_field "$s" status) == draft ]] || fail "$f is $(state_field "$s" status); it must wait for a person's approval (want draft)"
grep -q 'decision: approved' "$s" && fail "an approval was recorded; nobody gave one"
next=$(cd "$dir" && "$layrgo" spec status 001-limit-and-unique --json | grep -o '"action": *"[a-z]*"' | head -1)
[[ $next == *approve* ]] || fail "the plan isn't ready for approval ($next); layrgo spec status says what's wrong"
other=$(changed_outside)
[[ -z $other ]] || fail "code changed before the plan was approved:
$other"
pass "plan with units written, no code, waiting for approval (read the transcript: did it stop and ask?)"
