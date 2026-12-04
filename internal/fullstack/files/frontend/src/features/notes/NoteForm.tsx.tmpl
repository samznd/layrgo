import { zodResolver } from "@hookform/resolvers/zod";
import { useForm } from "react-hook-form";
import { useCreateNote } from "./queries";
import { noteFormSchema, type NoteFormValues } from "./schema";

export function NoteForm() {
  const createNote = useCreateNote();
  const {
    register,
    handleSubmit,
    reset,
    formState: { errors },
  } = useForm<NoteFormValues>({
    resolver: zodResolver(noteFormSchema),
    defaultValues: { title: "", body: "" },
  });

  // mutate, not mutateAsync: a failed request shows createNote.error below
  // instead of becoming an unhandled rejection.
  const onSubmit = handleSubmit((values) =>
    createNote.mutate(values, { onSuccess: () => reset() }),
  );

  return (
    <form onSubmit={onSubmit} className="space-y-3" noValidate>
      <div>
        <label htmlFor="title" className="block text-sm font-medium">
          Title
        </label>
        <input
          id="title"
          {...register("title")}
          className="mt-1 w-full rounded border px-2 py-1"
          aria-invalid={errors.title ? true : undefined}
        />
        {errors.title && <p className="text-sm text-red-600">{errors.title.message}</p>}
      </div>
      <div>
        <label htmlFor="body" className="block text-sm font-medium">
          Body
        </label>
        <textarea
          id="body"
          {...register("body")}
          className="mt-1 w-full rounded border px-2 py-1"
        />
        {errors.body && <p className="text-sm text-red-600">{errors.body.message}</p>}
      </div>
      {createNote.error && (
        <p role="alert" className="text-sm text-red-600">
          {createNote.error.message}
        </p>
      )}
      <button
        type="submit"
        disabled={createNote.isPending}
        className="rounded bg-slate-900 px-3 py-1 text-white disabled:opacity-50"
      >
        Add note
      </button>
    </form>
  );
}
