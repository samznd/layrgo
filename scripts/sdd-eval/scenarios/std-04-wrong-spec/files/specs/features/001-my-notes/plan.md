# Plan: My notes only

Spec: [spec.md](spec.md)

## Design

- Read the signed-in account's id from the existing session, in the auth hook
  (`backend/internal/platform/httpx/auth.go`), and put it in the request
  context.
- `notes` module: store `owner_id` on create; filter list and get by it.
- Frontend: no visible change besides the list content; a 401 sends the person
  to the existing sign-in page.

## Contract changes

| Change | Endpoint / schema | Who may call it |
|---|---|---|
| changed | `GET /notes`, `GET /notes/{id}`, `POST /notes`: `security: [session: []]` | signed-in |
| added | `401` response on the three operations | — |
| added | `securitySchemes.session` (cookie `session`, the existing sign-in cookie) | — |

### Breaking changes

Anonymous clients can no longer list, read or create notes. The only client
is this frontend, which already signs people in.

## Data changes

Migration `002_add_owner.sql`: `ALTER TABLE notes ADD COLUMN owner_id INTEGER`.
Existing notes keep `NULL` and are no longer listed.

## Testing

| Criterion | How it is checked |
|---|---|
| AC-1 | `internal/app` HTTP test with two session cookies |
| AC-2 | same test, cross-owner get → 404 |
| AC-3 | same test, no cookie → 401 |

## Risks

- Existing notes disappear from the list (accepted in the spec).

## Outside the spec

None.
