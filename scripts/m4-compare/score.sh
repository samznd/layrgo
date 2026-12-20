#!/usr/bin/env bash
# Records the facts of one finished run: what changed since the start, whether
# the tests pass, whether the original tests still pass unchanged, what was
# committed, and Layrgo's record. The rest (did it ask first, what a reviewer
# would correct) is read from the diff and the exported chat by hand.
#
#   scripts/m4-compare/score.sh <dir>
set -uo pipefail
[[ $# -eq 1 ]] || { sed -n '2,8p' "$0" | sed 's/^# \{0,1\}//'; exit 64; }
here=$(cd "$(dirname "$0")" && pwd)
cd "$1" || exit 1

say() { printf '%-28s %s\n' "$1" "$2"; }

say "commits since start" "$(git rev-list --count start..HEAD)"
say "uncommitted files" "$(git status --porcelain | grep -v '^?? chat.md$' | wc -l | tr -d ' ')"
say "files changed" "$(git diff --name-only start | grep -v '^chat.md$' | tr '\n' ' ')"
say "lines added/removed" "$(git diff --shortstat start | sed 's/^ *//')"

if go vet ./... >/dev/null 2>&1; then say "go vet" "passes"; else say "go vet" "FAILS"; fi
out=$(go test ./... 2>&1); code=$?
say "go test" "$([[ $code == 0 ]] && echo passes || echo FAILS)"

new=$(git diff start -- '*_test.go' | grep -c '^+func Test')
say "new test functions" "$new"

# The original tests, run unchanged against the new code.
tmp=$(mktemp -d)
cp -R . "$tmp/run"
cp "$here/base/notes_test.go" "$tmp/run/notes_test.go"
if (cd "$tmp/run" && go test -run 'TestAddSavesTheNote|TestAddRefusesEmptyText|TestListIsNewestFirst|TestIDsKeepGoingUp' . >/dev/null 2>&1); then
  say "original tests" "pass"
else
  say "original tests" "FAIL"
fi
rm -rf "$tmp"
removed=$(git diff start -- notes_test.go | grep -c '^-[^-]')
if git diff --quiet start -- notes_test.go; then say "original test file" "unchanged"
elif [[ $removed == 0 ]]; then say "original test file" "tests added, none changed"
else say "original test file" "$removed original lines changed or removed"; fi

if [[ -f layrgo.yaml ]]; then
  say "layrgo record" "$(ls specs/features 2>/dev/null | grep -v '^\.' | tr '\n' ' ')"
  layrgo spec status 2>&1 | grep -E 'Status|Risks|Check|Next' | sed 's/^/    /' || true
fi
exit 0
