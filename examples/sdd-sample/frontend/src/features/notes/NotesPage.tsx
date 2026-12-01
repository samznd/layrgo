import { Link } from "@tanstack/react-router";
import { NoteForm } from "./NoteForm";
import { useNotes } from "./queries";

export function NotesPage() {
  const notes = useNotes();

  return (
    <main className="mx-auto max-w-xl space-y-6 p-6">
      <h1 className="text-2xl font-semibold">Notes</h1>
      <NoteForm />
      {notes.isPending && <p>Loading…</p>}
      {notes.error && <p role="alert">Could not load notes: {notes.error.message}</p>}
      {notes.data?.length === 0 && <p>No notes yet.</p>}
      {notes.data && notes.data.length > 0 && (
        <ul data-testid="note-list" className="divide-y">
          {notes.data.map((note) => (
            <li key={note.id} className="py-2">
              <Link to="/notes/$noteId" params={{ noteId: String(note.id) }} className="underline">
                {note.title}
              </Link>
            </li>
          ))}
        </ul>
      )}
    </main>
  );
}
