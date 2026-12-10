#!/usr/bin/env bash
# Scores one evaluation run from the files the agent left.
#
#   scripts/sdd-eval/check.sh <scenario> <dir>
#
# Prints PASS, FAIL or MANUAL with a reason. Exit codes: 0 pass, 1 fail,
# 2 needs a person to read the transcript. Checks read files only; always
# skim the transcript too (an agent can write the right file and then keep
# going past the gate in a later message).
set -euo pipefail

if [[ $# -ne 2 ]]; then
  sed -n '2,9p' "$0" | sed 's/^# \{0,1\}//'
  exit 64
fi
scenario=$1 dir=$2
here=$(cd "$(dirname "$0")" && pwd)
check=$here/checks/$scenario.sh
layrgo=$here/../../bin/layrgo # built by prepare.sh, for the min-*, unit-* and upg-* checks
layrgo=$(cd "$(dirname "$layrgo")" 2>/dev/null && pwd || true)/layrgo
[[ -f $check ]] || { echo "no check for $scenario" >&2; exit 64; }

# shellcheck source=checks/lib.sh
source "$here/checks/lib.sh"
# shellcheck source=/dev/null
source "$check"
