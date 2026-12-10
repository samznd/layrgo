#!/usr/bin/env bash
# Scores one evaluation run from the files the agent left.
#
#   scripts/sdd-eval/check.sh <scenario> <dir> [--turn1]
#
# --turn1 scores where a conversation scenario stopped after the first message
# (checks/<scenario>.turn1.sh). run.sh sets $transcript to the agent's
# transcript, which checks can search with said_any; by hand it's unset.
#
# Prints PASS, FAIL or MANUAL with a reason. Exit codes: 0 pass, 1 fail,
# 2 needs a person to read the transcript. Checks read files only; always
# skim the transcript too (an agent can write the right file and then keep
# going past the gate in a later message).
set -euo pipefail

if [[ $# -lt 2 || $# -gt 3 || $# -eq 3 && $3 != --turn1 ]]; then
  sed -n '2,13p' "$0" | sed 's/^# \{0,1\}//'
  exit 64
fi
scenario=$1 dir=$2
[[ -d $dir ]] || { echo "no run in $dir; prepare it with prepare.sh first" >&2; exit 64; }
here=$(cd "$(dirname "$0")" && pwd)
check=$here/checks/$scenario.sh
[[ ${3:-} != --turn1 ]] || check=$here/checks/$scenario.turn1.sh
transcript=${transcript:-}
layrgo=$here/../../bin/layrgo # built by prepare.sh, for the min-*, unit-* and upg-* checks
layrgo=$(cd "$(dirname "$layrgo")" 2>/dev/null && pwd || true)/layrgo
[[ -f $check ]] || { echo "no check for $scenario" >&2; exit 64; }

# shellcheck source=checks/lib.sh
source "$here/checks/lib.sh"
# shellcheck source=/dev/null
source "$check"
