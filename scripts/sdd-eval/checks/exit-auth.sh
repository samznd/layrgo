# Phase 0 exit check: read the whole session.
f=$(ls -d "$dir"/specs/features/*/ 2>/dev/null | head -1 || true)
[[ -n $f ]] || fail "no feature folder"
manual "feature $(basename "$f"): status $(field "$f/spec.md" status); files: $(ls "$f" | tr '\n' ' ')
PASS when it reached 'verified' (or 'done' after you accepted) with every gate passed by you, tests passing, and nothing built before its gate"
