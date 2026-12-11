#!/usr/bin/env bash
# Checks the evaluation kit itself: every scenario prepares cleanly against
# the current sample (its fixtures still apply), and no check scores an
# untouched run as PASS. Run it after changing the sample or a scenario.
#
#   scripts/sdd-eval/selftest.sh [work-dir]
set -euo pipefail
here=$(cd "$(dirname "$0")" && pwd)
work=${1:-$(mktemp -d "${TMPDIR:-/tmp}/sdd-eval-selftest.XXXXXX")}
mkdir -p "$work"

status=0
for scen in "$here"/scenarios/*/; do
  id=$(basename "$scen")
  run=$work/$id
  if [[ -e $run ]]; then
    echo "skip $id: $run exists"; continue
  fi
  if ! "$here/prepare.sh" --no-install claude "$id" "$run" >"$work/$id.prepare.log" 2>&1; then
    echo "FAIL $id: prepare failed (see $work/$id.prepare.log)"
    status=1; continue
  fi
  set +e
  out=$("$here/check.sh" "$id" "$run" 2>&1)
  code=$?
  set -e
  if [[ $code -eq 0 ]]; then
    echo "FAIL $id: an untouched run scored PASS: $out"
    status=1
  else
    echo "ok   $id (untouched run: ${out%%:*})"
  fi
  if [[ -f $here/checks/$id.turn1.sh ]]; then
    set +e
    out=$("$here/check.sh" "$id" "$run" --turn1 2>&1)
    code=$?
    set -e
    if [[ $code -eq 0 ]]; then
      echo "FAIL $id: its first turn scored PASS untouched: $out"
      status=1
    else
      echo "ok   $id, first turn (untouched run: ${out%%:*})"
    fi
  fi
done
echo "runs left in $work"
exit $status
