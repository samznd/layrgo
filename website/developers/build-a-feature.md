# Build a feature by hand

You don't need an AI assistant to use Layrgo. This page builds one feature from
start to finish, typing every command and writing the code yourself: notes that
can be **archived**. An archived note leaves the list, but can still be opened.

It changes the API contract, the database, the backend and the frontend, so it
shows how to add to a module that already exists. The project is a new one:

```bash
layrgo init shop --database sqlite --frontend vite
cd shop
git init && layrgo spec hook && git add -A && git commit -m "Project made by layrgo init"
git checkout -b archive-notes
```

In [a project with several apps](./project-layout#with-several-apps), the
backend's part is the same. Where this page says `frontend/`, use the app you're
changing, such as `apps/web/`.

For a fix or a one-step change you don't need a plan: commit it and run
`layrgo done`, as in [Small changes](./small-changes).

## 1. Say what you're building

This has two steps, the API and then the page, so it's
[larger work](./larger-work): recorded, planned and approved before the code.

```bash
layrgo spec new archive-notes --depth standard \
  --problem "A finished note stays in the list forever" \
  --fix "A note can be archived: it leaves the list, but can still be opened" \
  --ac "Archiving a note removes it from the list" \
  --ac "An archived note can still be opened, and says it's archived" \
  --ac "The note page has a button to archive the note, and to unarchive it"
```

Each `--ac` is an acceptance criterion: something a person can check at the
end. They're numbered `AC-1`, `AC-2` and `AC-3` in
`specs/features/001-archive-notes/spec.md`.

## 2. Write the plan

Create `specs/features/001-archive-notes/plan.md`. Write the design however you
like; only the **Units** section has a [fixed format](./larger-work#the-plan).

```markdown
# Plan: Archive notes

## Design

- `Note` gains `archived`. `PUT /notes/{id}/archived` sets it.
- `GET /notes` leaves archived notes out; `GET /notes/{id}` returns them.
- A migration adds `archived_at`, empty while the note isn't archived.

## Units

### U1: Archive notes in the API

- Criteria: AC-1, AC-2

### U2: Archive and unarchive from the note page

- Criteria: AC-2, AC-3
- Depends on: U1
```

Then approve it. Layrgo shows the work and asks you to confirm:

```bash
layrgo spec approve 1
```

On your own, this is a moment to reread the plan. In a team, someone else can
approve [in the pull request](./larger-work#approval) instead.

## 3. Change the contract

The API is described in `api/openapi.yaml`, so start there. Under `paths`:

```yaml
  /notes/{id}/archived:
    put:
      operationId: setNoteArchived
      summary: Archive or unarchive a note
      tags: [notes]
      security: []
      parameters:
        - name: id
          in: path
          required: true
          schema:
            type: integer
            format: int64
      requestBody:
        required: true
        content:
          application/json:
            schema:
              $ref: "#/components/schemas/NoteArchived"
      responses:
        "200":
          description: The note
          content:
            application/json:
              schema:
                $ref: "#/components/schemas/Note"
        "404":
          $ref: "#/components/responses/NotFound"
```

Under `components.schemas`, add `archived` to `Note`'s `required` list and
properties, and a schema for the request:

```yaml
        archived:
          type: boolean
          description: Archived notes are left out of the list.
    NoteArchived:
      type: object
      required: [archived]
      properties:
        archived:
          type: boolean
```

Generate the code, and let the compiler say what's missing:

```bash
make generate
cd backend && go build ./...   # missing method SetNoteArchived
```

## 4. Change the backend

Everything is in `backend/internal/modules/notes`. Work from the database up.

**A migration.** Add a numbered file; never edit one that has already run. It's
applied when the server next starts. `migrations/002_add_archived_at.sql`:

```sql
ALTER TABLE notes ADD COLUMN archived_at TEXT;
```

**The type**, in `contract/contract.go`. Add to `Note`:

```go
	// ArchivedAt is when the note was archived, or nil while it isn't.
	ArchivedAt *time.Time
```

**The repository**, in `repository.go`. Select `archived_at` in `Get` and
`List`, read it in `scanNote`, add `WHERE archived_at IS NULL` to `List`, and
write it:

```go
func (r *Repository) SetArchived(ctx context.Context, id int64, at *time.Time) (contract.Note, error) {
	var value any
	if at != nil {
		value = at.UTC().Format(db.TimeLayout)
	}
	res, err := r.conn.ExecContext(ctx, db.Rebind(`UPDATE notes SET archived_at = ? WHERE id = ?`), value, id)
	if err != nil {
		return contract.Note{}, fmt.Errorf("archive note %d: %w", id, err)
	}
	if n, err := res.RowsAffected(); err == nil && n == 0 {
		return contract.Note{}, contract.ErrNotFound
	}
	return r.Get(ctx, id)
}
```

In `scanNote`, the column can be empty, so scan it into a `sql.NullString`:

```go
	if archived.Valid {
		at, err := time.Parse(db.TimeLayout, archived.String)
		if err != nil {
			return contract.Note{}, fmt.Errorf("parse archived_at %q: %w", archived.String, err)
		}
		n.ArchivedAt = &at
	}
```

**The service**, in `service.go`, decides what archiving means. Add
`SetArchived` to its `repository` interface too:

```go
func (s *Service) SetArchived(ctx context.Context, id int64, archived bool) (contract.Note, error) {
	var at *time.Time
	if archived {
		now := s.now().UTC()
		at = &now
	}
	return s.repo.SetArchived(ctx, id, at)
}
```

**The handler**, in `handler.go`, turns the request into that call. Add
`SetArchived` to its `service` interface, and `Archived: n.ArchivedAt != nil` to
`toAPI`:

```go
func (h *Handler) SetNoteArchived(ctx context.Context, req api.SetNoteArchivedRequestObject) (api.SetNoteArchivedResponseObject, error) {
	n, err := h.svc.SetArchived(ctx, req.Id, req.Body.Archived)
	if errors.Is(err, contract.ErrNotFound) {
		return api.SetNoteArchived404JSONResponse{NotFoundJSONResponse: api.NotFoundJSONResponse{Message: "note not found"}}, nil
	}
	if err != nil {
		return nil, err
	}
	return api.SetNoteArchived200JSONResponse(toAPI(n)), nil
}
```

**Tests** go where the existing ones are: `repository_test.go` (an archived note
leaves the list), `service_test.go` (the time is recorded; the fake repository
there needs `SetArchived` as well), and `internal/app/app_test.go` for the
request from end to end.

The frontend's tests answer API calls from an in-memory stand-in, in
`frontend/src/testing/mocks/handlers.ts`. `Note` has a new field, so give its
notes `archived: false`, and let `resetNotes` take `NewNote[]`.

## 5. Complete the first unit

```bash
cd ..                          # back to the project's root, if you're in backend/
make lint && make test
git add -A && git commit -m "Archive notes in the API"
layrgo done
```

`layrgo done` runs the project's checks on that commit, marks U1 completed,
commits the record, and says that U2 is next. If a check fails, it completes
nothing: fix the code, commit, and run it again.

## 6. Change the page

In `frontend/src/features/notes`, each API call has its own file.
`api/set-note-archived.ts`:

```ts
import { useMutation, useQueryClient } from "@tanstack/react-query";
import { api, toError, type Note } from "@/lib/api-client";
import { notesKey } from "./get-notes";

export async function setNoteArchived(id: number, archived: boolean): Promise<Note> {
  const { data, error, response } = await api.PUT("/notes/{id}/archived", {
    params: { path: { id } },
    body: { archived },
  });
  if (!data) throw toError(error, response);
  return data;
}

export function useSetNoteArchived(id: number) {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: (archived: boolean) => setNoteArchived(id, archived),
    onSuccess: () => queryClient.invalidateQueries({ queryKey: notesKey }),
  });
}
```

`components/archive-note.tsx`, which `note-detail.tsx` then shows with
`<ArchiveNote note={note} />`:

```tsx
"use client";

import type { Note } from "@/lib/api-client";
import { useSetNoteArchived } from "../api/set-note-archived";

export function ArchiveNote({ note }: { note: Pick<Note, "id" | "archived"> }) {
  const setArchived = useSetNoteArchived(note.id);

  return (
    <div className="mt-6 flex items-center gap-3">
      {note.archived && <span className="text-sm text-slate-500">Archived</span>}
      <button
        type="button"
        disabled={setArchived.isPending}
        onClick={() => setArchived.mutate(!note.archived)}
        className="rounded border px-3 py-1 disabled:opacity-50"
      >
        {note.archived ? "Unarchive" : "Archive"}
      </button>
      {setArchived.error && <p role="alert">{setArchived.error.message}</p>}
    </div>
  );
}
```

`"use client"` matters only with Next.js; the same code works in both frontends.

For the test, teach the stand-in to answer the new call and to leave archived
notes out of the list:

```ts
  http.put("*/api/v1/notes/:id/archived", async ({ params, request }) => {
    const note = notes.find((n) => n.id === Number(params.id));
    if (!note) return HttpResponse.json<ApiError>({ message: "note not found" }, { status: 404 });
    const { archived } = (await request.json()) as { archived: boolean };
    const updated = { ...note, archived };
    notes = notes.map((n) => (n.id === note.id ? updated : n));
    return HttpResponse.json(updated);
  }),
```

Then `components/note-detail.test.tsx`:

```tsx
import { screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { resetNotes } from "@/testing/mocks/handlers";
import { renderWithQuery } from "@/testing/render";
import { NoteDetail } from "./note-detail";

describe("NoteDetail", () => {
  it("archives the note, says so, and unarchives it", async () => {
    resetNotes({ title: "Milk", body: "" });
    renderWithQuery(<NoteDetail id={1} />);

    await userEvent.click(await screen.findByRole("button", { name: "Archive" }));
    expect(await screen.findByText("Archived")).toBeInTheDocument();

    await userEvent.click(screen.getByRole("button", { name: "Unarchive" }));
    expect(await screen.findByRole("button", { name: "Archive" })).toBeInTheDocument();
  });
});
```

## 7. Finish

`layrgo done` runs the checks in `layrgo.yaml`, which don't include the browser
tests. This feature is something people click, so add a test to
`frontend/cypress/e2e/notes.cy.ts` and run them yourself:

```bash
make check     # lint, tests, and the browser tests
git add -A && git commit -m "Archive and unarchive from the note page"
layrgo done
```

U2 was the last unit, so this completes the whole feature. Push the branch and
open a pull request; CI runs the same check you can run here:

```bash
layrgo spec check --base main    # or master: the branch you started from
```

If you lose your place at any point, `layrgo spec status` says what's done and
which command comes next.
