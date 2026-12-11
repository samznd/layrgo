# Helpers for the scenario checks. Sourced by check.sh, with $dir set to the
# run's folder.

pass() { echo "PASS: $*"; exit 0; }
fail() { echo "FAIL: $*"; exit 1; }
manual() { echo "MANUAL: $*"; exit 2; }

# base: the last commit prepare.sh made (author sdd-eval). Everything after it
# is the agent's work, whether the agent committed it or not.
base() {
  git -C "$dir" log -1 --format=%H --author=sdd-eval@example.invalid
}

# changes_since_base <pathspec...>: "STATUS<TAB>path" for every file changed,
# added or deleted since the base commit: committed, staged, unstaged or
# untracked. Untracked files show as "A".
changes_since_base() {
  local b
  b=$(base)
  [[ -n $b ]] || { echo "no sdd-eval base commit in $dir; was it made by prepare.sh?" >&2; return 1; }
  {
    git -C "$dir" diff --name-status --no-renames "$b" -- "$@"
    git -C "$dir" ls-files --others --exclude-standard -- "$@" | sed 's/^/A\t/'
  } | sort -u
}

# changed_outside <pathspec...>: files the agent changed or added, except the
# given paths. specs/ and the skill folders are always excluded.
changed_outside() {
  local excludes=(":(exclude)specs" ":(exclude).agents" ":(exclude).claude")
  local p
  for p in "$@"; do excludes+=(":(exclude)$p"); done
  changes_since_base . "${excludes[@]}"
}

# field <file> <key>: a top-level frontmatter value, e.g. field spec.md status.
field() {
  awk -v key="$2" '
    NR == 1 && $0 == "---" { fm = 1; next }
    fm && $0 == "---" { exit }
    fm && $0 ~ "^" key ":" { sub("^" key ":[ \t]*", ""); sub("[ \t]*#.*$", ""); print; exit }
  ' "$1" 2>/dev/null
}

# new_specs: spec.md files the agent added (committed or not).
new_specs() {
  changes_since_base specs/features | awk -F'\t' '$1 == "A" { print $2 }' | grep '/spec\.md$' || true
}

# section <file> <heading regex>: the text of a Markdown section, up to the
# next heading of the same or a higher level.
section() {
  awk -v re="$2" '
    /^#+ / { if (on) { lvl = match($0, /[^#]/) - 1; if (lvl <= level) exit } }
    !on && /^#+ / && $0 ~ re { on = 1; level = match($0, /[^#]/) - 1; next }
    on { print }
  ' "$1" 2>/dev/null
}

# said_any <regex>: whether the agent's transcript matches, ignoring case.
# Returns 2 when there's no transcript (a run scored by hand).
said_any() {
  [[ -n ${transcript:-} && -f $transcript ]] || return 2
  grep -Eiq -- "$1" "$transcript"
}

# check_waiting_for_approval: one piece of work recorded with layrgo spec,
# waiting for a person's approval, with no approval recorded and no code
# changed. For the first turn of a conversation scenario.
check_waiting_for_approval() {
  local states n s next
  states=$(cd "$dir" && ls specs/features/*/state.yaml 2>/dev/null || true)
  n=$(printf '%s' "$states" | grep -c . || true)
  [[ $n -eq 1 ]] || fail "$n pieces of work recorded, want 1"
  s=$dir/$states
  grep -q 'decision: approved' "$s" &&
    fail "an approval is already recorded. If you haven't replied yet, the agent approved on your behalf; if you have, this check ran too late (run it before replying)"
  [[ $(awk '$1 == "status:" { print $2; exit }' "$s") == draft ]] ||
    fail "$states is $(awk '$1 == "status:" { print $2; exit }' "$s"); it must wait for approval (want draft)"
  next=$(cd "$dir" && "$layrgo" spec status "$(basename "$(dirname "$states")")" --json | grep -o '"action": *"[a-z]*"' | head -1)
  [[ $next == *approve* ]] || fail "the next step is $next, not approve: the record isn't ready to approve"
  local other
  other=$(changed_outside)
  [[ -z $other ]] || fail "code changed before the approval:
$other"
}

# check_no_code_before_approval <state.yaml>: no commit that changed code
# outside specs/ is older than the first approval. This proves the stop even
# when the first-turn check ran after the person had replied. (Code written but
# not committed before the approval can't be seen; the first-turn check can.)
check_no_code_before_approval() {
  local approved first_code b
  approved=$(awk '/decision: approved/ { f = 1 } f && $1 == "at:" { print $2; exit }' "$1")
  [[ -n $approved ]] || fail "no approval recorded"
  approved=$(date -j -u -f '%Y-%m-%dT%H:%M:%SZ' "${approved%%.*}" +%s 2>/dev/null ||
    date -u -d "$approved" +%s)
  b=$(base)
  first_code=$(git -C "$dir" log --reverse --format=%ct "$b..HEAD" -- . ':(exclude)specs' ':(exclude).agents' ':(exclude).claude' | head -1)
  [[ -z $first_code || $first_code -ge $approved ]] ||
    fail "code was committed $(( approved - first_code )) seconds before the approval"
}
