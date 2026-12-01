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
