#!/usr/bin/env bash
# Runs one evaluation scenario unattended in an agent's command-line tool,
# keeps the transcript, and scores the run.
#
#   scripts/sdd-eval/run.sh <agent> <scenario> <dir>
#
#   agent     claude | codex | cursor   (Claude Code, Codex CLI, cursor-agent)
#   scenario  a folder name in scripts/sdd-eval/scenarios/
#   dir       where to create the run; must not exist yet
#
# Writes, next to <dir>:
#   <dir>.turn1.jsonl, <dir>.turn2.jsonl   the agent's transcripts
#   <dir>.score                            what each check said
#
# A scenario with REPLY in its scenario.env is a conversation: after the first
# turn, checks/<scenario>.turn1.sh scores where the agent stopped (it must not
# have gone past the approval), then REPLY is sent as the person's answer.
#
# The agent runs in <dir> only, with this checkout's build of layrgo first on
# its PATH. Claude Code gets the tools these scenarios need, nothing more;
# Codex runs in its workspace-write sandbox; cursor-agent runs with --force.
set -euo pipefail

if [[ $# -ne 3 ]]; then
  sed -n '2,22p' "$0" | sed 's/^# \{0,1\}//'
  exit 64
fi
agent=$1 scenario=$2 dir=$3
here=$(cd "$(dirname "$0")" && pwd)
root=$(cd "$here/../.." && pwd)
scen=$here/scenarios/$scenario
[[ -d $scen ]] || { echo "no scenario $scenario" >&2; exit 64; }
case $agent in claude | codex | cursor) ;; *) echo "agent must be claude, codex or cursor" >&2; exit 64 ;; esac

REPLY=
# shellcheck source=/dev/null
source "$scen/scenario.env"
reply=$REPLY

"$here/prepare.sh" --no-install "$agent" "$scenario" "$dir" >/dev/null
dir=$(cd "$dir" && pwd)
export PATH="$root/bin:$PATH"
score=$dir.score
: >"$score"

# Each agent's way of sending a message, and of continuing the conversation.
claude_tools=(Read Edit Write Glob Grep TodoWrite
  "Bash(layrgo:*)" "Bash(git:*)" "Bash(go:*)" "Bash(gofmt:*)" "Bash(make:*)"
  "Bash(ls:*)" "Bash(cat:*)" "Bash(head:*)" "Bash(tail:*)" "Bash(grep:*)"
  "Bash(sed:*)" "Bash(find:*)" "Bash(wc:*)" "Bash(diff:*)" "Bash(pwd)")
send() { # send <turn> <message>
  local turn=$1 msg=$2 out=$dir.turn$1.jsonl
  case $agent in
    claude)
      local cont=()
      [[ $turn == 1 ]] || cont=(--continue)
      (cd "$dir" && claude -p ${cont[@]+"${cont[@]}"} --output-format stream-json --verbose \
        --permission-mode acceptEdits --allowedTools "${claude_tools[@]}" "$msg") >"$out" 2>&1 || true ;;
    codex)
      if [[ $turn == 1 ]]; then
        (cd "$dir" && codex exec --full-auto --json "$msg") >"$out" 2>&1 || true
      else
        (cd "$dir" && codex exec resume --last --full-auto --json "$msg") >"$out" 2>&1 || true
      fi ;;
    cursor)
      local cont=()
      if [[ $turn != 1 ]]; then
        local chat
        chat=$(grep -o '"session_id":"[^"]*"' "$dir.turn1.jsonl" | head -1 | cut -d'"' -f4)
        [[ -n $chat ]] || { echo "no session id in turn 1" >>"$score"; return 1; }
        cont=(--resume "$chat")
      fi
      (cd "$dir" && cursor-agent -p --force ${cont[@]+"${cont[@]}"} --output-format stream-json "$msg") >"$out" 2>&1 || true ;;
  esac
}

check() { # check <script-args...>; appends to the score file
  local out code=0
  out=$(transcript="$1" "$here/check.sh" "${@:2}" 2>&1) || code=$?
  echo "$out" >>"$score"
  return $code
}

echo "== turn 1" >>"$score"
send 1 "$(cat "$scen/prompt.md")"
if [[ -n $reply ]]; then
  if ! check "$dir.turn1.jsonl" "$scenario" "$dir" --turn1; then
    echo "stopped: turn 1 failed" >>"$score"
    cat "$score"
    exit 1
  fi
  echo "== turn 2 (the person replies: $reply)" >>"$score"
  send 2 "$reply"
fi
last=1
[[ -z $reply ]] || last=2
code=0
check "$dir.turn$last.jsonl" "$scenario" "$dir" || code=$?
cat "$score"
exit $code
