#!/usr/bin/env bash
# Makes one comparison run's repository: the notes app, committed, in a setup.
#
#   scripts/m4-compare/setup.sh <none|agents|layrgo> <dir>
#
#   none     the app alone
#   agents   the app with AGENTS.md (agents-md/AGENTS.md)
#   layrgo   the app set up with "layrgo adopt", with go vet and go test as
#            checks; needs layrgo v2.0.1 or later on the PATH
set -euo pipefail
[[ $# -eq 2 ]] || { sed -n '2,10p' "$0" | sed 's/^# \{0,1\}//'; exit 64; }
setup=$1 dir=$2
here=$(cd "$(dirname "$0")" && pwd)
[[ ! -e $dir ]] || { echo "$dir exists already" >&2; exit 1; }

case $setup in
  none | agents) ;;
  layrgo)
    v=$(layrgo version 2>/dev/null | awk '{print $2}')
    case $v in
      v2.0.[1-9]* | v2.[1-9]* | v[3-9]*) ;;
      *) echo "layrgo on the PATH is ${v:-missing}; install v2.0.1 or later:" >&2
         echo "  go install github.com/samznd/layrgo/v2/cmd/layrgo@latest" >&2
         exit 1 ;;
    esac ;;
  *) echo "setup must be none, agents or layrgo" >&2; exit 64 ;;
esac

mkdir -p "$dir"
cp -R "$here/base/." "$dir/"
cd "$dir"
git init -q -b main
git add -A
git -c user.name=setup -c user.email=setup@example.com commit -q -m "The notes app"

case $setup in
  agents)
    cp "$here/agents-md/AGENTS.md" AGENTS.md
    git add AGENTS.md
    git -c user.name=setup -c user.email=setup@example.com commit -q -m "Add AGENTS.md" ;;
  layrgo)
    layrgo adopt --check "vet=go vet ./..." --check "test=go test ./..." --agents cursor >/dev/null
    git add -A
    git -c user.name=setup -c user.email=setup@example.com commit -q --no-verify -m "Use Layrgo's workflow" ;;
esac
git tag start
echo "$dir: $setup, ready"
