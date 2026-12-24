import createClient from "openapi-fetch";
import type { components, paths } from "@/api/schema.gen";

/**
 * The typed API client, generated from api/openapi.yaml. Every server call in
 * the app goes through it; components never call fetch directly.
 *
 * fetch is looked up on each call, not captured once, so tests can stub it.
 */
export const api = createClient<paths>({
  // Absolute, so the client also works where relative URLs don't resolve
  // (tests). In the browser this is the page's own origin; the Vite dev
  // server forwards /api to the Go backend.
  baseUrl: new URL("/api/v1", globalThis.location.origin).toString(),
  fetch: (request) => globalThis.fetch(request),
});

export type Note = components["schemas"]["Note"];
export type NewNote = components["schemas"]["NewNote"];
export type ApiError = components["schemas"]["Error"];

/** ApiRequestError carries the contract's safe-to-show error message. */
export class ApiRequestError extends Error {
  constructor(
    message: string,
    readonly status: number,
  ) {
    super(message);
    this.name = "ApiRequestError";
  }
}

/** toError turns an error response into an ApiRequestError. */
export function toError(error: ApiError | undefined, response: Response): ApiRequestError {
  return new ApiRequestError(error?.message ?? "Something went wrong", response.status);
}
