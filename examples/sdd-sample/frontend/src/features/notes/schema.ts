import { z } from "zod";

/** The note form's rules; they mirror NewNote in api/openapi.yaml. */
export const noteFormSchema = z.object({
  title: z.string().trim().min(1, "Title is required").max(200, "Title is too long"),
  body: z.string().max(10000, "Body is too long"),
});

export type NoteFormValues = z.infer<typeof noteFormSchema>;
