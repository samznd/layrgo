#!/usr/bin/env bash
# Prepares one evaluation run: a fresh git repository with the sample project,
# the skills, the files the chosen agent needs to find them, and the
# scenario's starting state. Prints the prompt to give the agent.
#
#   scripts/sdd-eval/prepare.sh [--copy-skills] [--no-install] <agent> <scenario> <dir>
#
#   agent     claude | codex | cursor
#   scenario  a folder name in scripts/sdd-eval/scenarios/
#   dir       where to create the run; must not exist yet
#
#   --copy-skills  copy .agents/skills into the agent's folder instead of
#                  linking it (what Layrgo would do where symlinks fail)
#   --no-install   skip `pnpm install` in frontend/
set -euo pipefail

copy_skills=false
install=true
while [[ $# -gt 0 && $1 == --* ]]; do
  case $1 in
    --copy-skills) copy_skills=true ;;
    --no-install) install=false ;;
    *) echo "unknown flag $1" >&2; exit 64 ;;
  esac
  shift
done
if [[ $# -ne 3 ]]; then
  sed -n '2,16p' "$0" | sed 's/^# \{0,1\}//'
  exit 64
fi
agent=$1 scenario=$2 dir=$3

root=$(cd "$(dirname "$0")/../.." && pwd)
sample=$root/examples/sdd-sample
scen=$root/scripts/sdd-eval/scenarios/$scenario

case $agent in claude | codex | cursor) ;; *) echo "agent must be claude, codex or cursor" >&2; exit 64 ;; esac
[[ -d $scen ]] || { echo "no scenario $scenario in scripts/sdd-eval/scenarios/" >&2; exit 64; }
[[ ! -e $dir ]] || { echo "$dir already exists; pick a new folder for each run" >&2; exit 64; }

# shellcheck source=/dev/null
source "$scen/scenario.env"

mkdir -p "$dir"
dir=$(cd "$dir" && pwd)

# 1. The sample project, without build output or installed packages.
rsync -a --exclude node_modules --exclude dist --exclude .e2e --exclude '*.db' \
  --exclude cypress/screenshots --exclude cypress/videos "$sample/" "$dir/"

# The sample's .gitignore keeps a second copy of the skills out of the Layrgo
# repository. In a real project the skills are committed, so drop those lines.
perl -ni -e 'print unless m{^(\.agents/|\.claude/skills)$} || /^# Skills are copied|^# scripts\/sdd-eval|^# repository/' "$dir/.gitignore"

# 2. The skills, in their one canonical place.
mkdir -p "$dir/.agents/skills"
for s in "$root"/skills/*/; do
  cp -R "${s%/}" "$dir/.agents/skills/"
done

# 3. What each agent needs to find them. Update this after the discovery
# checks in docs/sdd/phase-0-results.md.
link_skills() { # link_skills <folder>, e.g. .claude
  mkdir -p "$dir/$1"
  if $copy_skills; then
    cp -R "$dir/.agents/skills" "$dir/$1/skills"
  else
    ln -s ../.agents/skills "$dir/$1/skills"
  fi
}
case $agent in
  claude) link_skills .claude ;;  # CLAUDE.md (@AGENTS.md) is in the sample
  codex) ;;                       # reads AGENTS.md; finds .agents/skills itself
  cursor) ;;                      # reads AGENTS.md and .cursor/rules/sdd.mdc
esac

# 4. SDD mode.
if [[ ${SDD_MODE:-standard} == guided ]]; then
  perl -pi -e 's/^(\s*mode:\s*)standard\b/${1}guided/' "$dir/layrgo.yaml"
fi

git_quiet() { git -C "$dir" -c user.name=sdd-eval -c user.email=sdd-eval@example.invalid "$@" >/dev/null; }
git_quiet init -b main
git_quiet add -A
git_quiet commit -m "Sample project"

# 5. The scenario's starting state, as its own commit, so the agent's work is
# exactly `git diff HEAD` plus untracked files.
if [[ -d $scen/files || -f $scen/fixture.patch ]]; then
  [[ -d $scen/files ]] && cp -R "$scen/files/." "$dir/"
  [[ -f $scen/fixture.patch ]] && git -C "$dir" apply "$scen/fixture.patch"
  git_quiet add -A
  git_quiet commit -m "Scenario $scenario"
fi

if $install; then
  (cd "$dir/frontend" && pnpm install --frozen-lockfile --prefer-offline --silent)
fi

cat <<EOF
Prepared $scenario for $agent in:
  $dir

Good outcome ($TARGET): $GOOD

Prompt (give it to the agent as the person's first message, verbatim):
--------------------------------------------------------------------
$(cat "$scen/prompt.md")
--------------------------------------------------------------------

Afterwards, score it:
  $root/scripts/sdd-eval/check.sh $scenario $dir
EOF
