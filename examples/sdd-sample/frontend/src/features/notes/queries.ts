import { useMutation, useQuery, useQueryClient } from "@tanstack/react-query";
import { api, toError, type NewNote } from "@/shared/api";

const notesKey = ["notes"] as const;

/** useNotes loads every note, newest first. */
export function useNotes() {
  return useQuery({
    queryKey: notesKey,
    queryFn: async () => {
      const { data, error, response } = await api.GET("/notes");
      if (!data) throw toError(error, response);
      return data;
    },
  });
}

/** useNote loads one note. */
export function useNote(id: number) {
  return useQuery({
    queryKey: [...notesKey, id],
    queryFn: async () => {
      const { data, error, response } = await api.GET("/notes/{id}", {
        params: { path: { id } },
      });
      if (!data) throw toError(error, response);
      return data;
    },
  });
}

/** useCreateNote creates a note and refreshes the list. */
export function useCreateNote() {
  const queryClient = useQueryClient();
  return useMutation({
    mutationFn: async (note: NewNote) => {
      const { data, error, response } = await api.POST("/notes", { body: note });
      if (!data) throw toError(error, response);
      return data;
    },
    onSuccess: () => queryClient.invalidateQueries({ queryKey: notesKey }),
  });
}
