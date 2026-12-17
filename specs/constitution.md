# Constitution

The rules every change follows, whoever writes it. This file is yours: add
your team's conventions here.

1. A small change is recorded in `specs/features/<id>/` before its code is
   written. `layrgo spec status` says where each one stands.
2. A change that touches logins, payments, personal data, existing data, an
   API contract or dependencies needs a person's approval before it starts.
3. A behaviour change has a test.
4. Work is completed only when its checks pass on committed code.

Layrgo's own rules:

5. Commits and pull requests carry no AI attribution or co-author lines.
6. The changelog folds fixes into the notes of the features they belong to,
   and the website never lists what was fixed.
7. A change to a command, flag or file format updates the README, the docs
   site and the changelog in the same piece of work.
8. No release, and no work on a milestone, without the maintainer's
   authorization for it.
