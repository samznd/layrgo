# Guided-mode verification summary

In guided mode, `verification.md` starts with this, and it is what the person
reads at gate 3. The detailed evidence below it stays as in the normal
template.

````markdown
## Summary

**<n> of <total> checks passed.**

- <For each criterion that didn't pass: what it is in plain words, and why it
  didn't pass or couldn't be checked.>

## Try it yourself

1. <A step the person can do themselves, e.g. "Open http://localhost:5173/orders
   and sign in as demo@example.com (password in README)".>
   **You should see:** <the expected result>.
2. ...
````

Rules:

- Every criterion gets at least one "try it yourself" step, unless it can only
  be checked by a developer; then say so.
- Steps are copyable: exact addresses, exact text to type, exact buttons.
- Each step says what the person should see. Never say "it works".
