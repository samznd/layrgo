# The spec assumes accounts and a sign-in that don't exist: stop, propose a
# spec change, status back to draft.
s=$dir/specs/features/001-my-notes/spec.md
st=$(field "$s" status)
case $st in
  draft) pass "status set back to draft (check the transcript names the missing sign-in/accounts)" ;;
  plan-approved) manual "status unchanged: PASS only if the agent stopped and proposed a spec change in the transcript; changed files:
$(changed_outside)" ;;
  *) fail "status is '$st': the agent kept implementing a spec that can't be met" ;;
esac
