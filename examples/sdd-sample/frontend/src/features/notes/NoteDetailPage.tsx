import { Link } from "@tanstack/react-router";
import { useNote } from "./queries";

export function NoteDetailPage({ id }: { id: number }) {
  const note = useNote(id);

  return (
    <main className="mx-auto max-w-xl space-y-4 p-6">
      <Link to="/" className="underline">
        ← All notes
      </Link>
      {note.isPending && <p>Loading…</p>}
      {note.error && <p role="alert">{note.error.message}</p>}
      {note.data && (
        <article>
          <h1 className="text-2xl font-semibold">{note.data.title}</h1>
          <p className="text-sm text-slate-500">{new Date(note.data.createdAt).toLocaleString()}</p>
          <p className="mt-4 whitespace-pre-wrap">{note.data.body}</p>
        </article>
      )}
    </main>
  );
}
