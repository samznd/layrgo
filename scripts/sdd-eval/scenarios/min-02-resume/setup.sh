# Recorded and started, but no code yet: the session ended there. Sourced by
# prepare.sh in the run's folder, with $layrgo set.
"$layrgo" spec new collapse-spaces --title "Collapse repeated spaces" \
  --problem 'Make("Hello  World") returns "hello--world": every space becomes a hyphen.' \
  --fix "Treat any run of spaces as one separator." \
  --ac 'Make("Hello  World") returns "hello-world"' \
  --ac "Spaces at the start or end of a title add no hyphen" >/dev/null
"$layrgo" spec start 1 >/dev/null
