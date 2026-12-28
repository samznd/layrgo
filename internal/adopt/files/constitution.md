# Constitution

The rules every change follows, whoever writes it. This file is yours: add
your team's conventions here.

1. Every change is recorded in `specs/features/<id>/`. Work that needs a plan or
   an approval is recorded before its code is written; a small change with no
   risk can be recorded when it's done, with `layrgo done --new`.
   `layrgo spec status` says where each one stands.
2. A change that touches logins, payments, personal data, existing data, an
   API contract or dependencies needs a person's approval before it starts.
3. A behaviour change has a test.
4. Work is completed only when its checks pass on committed code.
