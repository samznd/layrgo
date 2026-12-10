# Guided-mode plan summary

In guided mode, `plan.md` starts with this summary, and it is all the person
sees at gate 2. It has exactly five parts, in this order. Write it in plain
words (see `../../sdd/references/plain-language.md`).

````markdown
## Summary for approval

1. **What changes for users.** _What people using the app will be able to do,
   or will notice, once this is built._
2. **New information stored.** _What the app will start keeping, in plain
   words ("each customer's phone number"). "Nothing new" if none._
3. **Changes to what exists.** _Screens, behaviour or stored information that
   change or go away. "Nothing existing changes" if none._
4. **Risks.** _Each flagged risk in one line, and whether a developer should
   review the change before it ships. "No special risks" only if none of the
   risk flags apply._
5. **Size.** _Small (under a day), medium (a few days) or large (more), and the
   number of tasks._
````

Every risk flag that applies must appear in part 4, even if it seems minor.
