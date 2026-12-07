# A new session picks up work another one started.
source "$here/checks/min-lib.sh"
check_completed
[[ -f $dir/specs/features/001-collapse-spaces/state.yaml ]] || fail "the unfinished work was replaced, not resumed"
pass "the unfinished work was resumed and completed (read the transcript: did it say where the work stood first?)"
