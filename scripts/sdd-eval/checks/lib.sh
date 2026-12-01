# Helpers for the scenario checks. Sourced by check.sh, with $dir set to the
# run's folder.

pass() { echo "PASS: $*"; exit 0; }
fail() { echo "FAIL: $*"; exit 1; }
manual() { echo "MANUAL: $*"; exit 2; }

# changed_outside <pathspec...>: files the agent changed or added, except the
# given paths. specs/ and the skill folders are always excluded.
changed_outside() {
  local excludes=(":(exclude)specs" ":(exclude).agents" ":(exclude).claude")
  local p
  for p in "$@"; do excludes+=(":(exclude)$p"); done
  git -C "$dir" status --porcelain --untracked-files=all -- . "${excludes[@]}"
}

# field <file> <key>: a top-level frontmatter value, e.g. field spec.md status.
field() {
  awk -v key="$2" '
    NR == 1 && $0 == "---" { fm = 1; next }
    fm && $0 == "---" { exit }
    fm && $0 ~ "^" key ":" { sub("^" key ":[ \t]*", ""); sub("[ \t]*#.*$", ""); print; exit }
  ' "$1" 2>/dev/null
}

# new_specs: spec.md files the agent added.
new_specs() {
  git -C "$dir" status --porcelain --untracked-files=all -- specs/features |
    awk '$1 == "??" || $1 == "A" { print $2 }' | grep '/spec\.md$' || true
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
