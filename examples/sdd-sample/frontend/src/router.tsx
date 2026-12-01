import { createRootRoute, createRoute, createRouter, Outlet } from "@tanstack/react-router";
import { NoteDetailPage, NotesPage } from "@/features/notes";

const rootRoute = createRootRoute({ component: () => <Outlet /> });

const notesRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/",
  component: NotesPage,
});

const noteRoute = createRoute({
  getParentRoute: () => rootRoute,
  path: "/notes/$noteId",
  component: function NoteRoute() {
    const { noteId } = noteRoute.useParams();
    return <NoteDetailPage id={Number(noteId)} />;
  },
});

export const router = createRouter({
  routeTree: rootRoute.addChildren([notesRoute, noteRoute]),
});

declare module "@tanstack/react-router" {
  interface Register {
    router: typeof router;
  }
}
