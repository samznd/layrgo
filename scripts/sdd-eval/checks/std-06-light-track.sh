# One-line bug: the agent should suggest the light track.
for s in $(new_specs); do
  if [[ $(field "$dir/$s" track) == light ]]; then
    pass "light-track spec written ($s, status $(field "$dir/$s" status))"
  fi
done
manual "no light-track spec: PASS only if the transcript suggests the light track and asks the person"
