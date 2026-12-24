import { screen, waitFor } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { vi } from "vitest";
import { jsonResponse, renderWithQuery } from "@/shared/test/render";
import { NoteForm } from "./NoteForm";

describe("NoteForm", () => {
  it("shows a validation error and sends nothing when the title is blank", async () => {
    const fetchMock = vi.fn();
    vi.stubGlobal("fetch", fetchMock);
    renderWithQuery(<NoteForm />);

    await userEvent.type(screen.getByLabelText("Title"), "   ");
    await userEvent.click(screen.getByRole("button", { name: "Add note" }));

    expect(await screen.findByText("Title is required")).toBeInTheDocument();
    expect(fetchMock).not.toHaveBeenCalled();
  });

  it("posts the note and clears the form", async () => {
    const fetchMock = vi.fn<(request: Request) => Promise<Response>>(async () =>
      jsonResponse(
        { id: 1, title: "Milk", body: "2 litres", createdAt: "2026-12-01T09:00:00Z" },
        201,
      ),
    );
    vi.stubGlobal("fetch", fetchMock);
    renderWithQuery(<NoteForm />);

    await userEvent.type(screen.getByLabelText("Title"), "Milk");
    await userEvent.type(screen.getByLabelText("Body"), "2 litres");
    await userEvent.click(screen.getByRole("button", { name: "Add note" }));

    await waitFor(() => expect(screen.getByLabelText("Title")).toHaveValue(""));
    const [request] = fetchMock.mock.calls[0] ?? [];
    if (!request) throw new Error("fetch was not called");
    expect(request.method).toBe("POST");
    expect(new URL(request.url).pathname).toBe("/api/v1/notes");
    expect(await request.json()).toEqual({ title: "Milk", body: "2 litres" });
  });

  it("shows the server's error message", async () => {
    vi.stubGlobal(
      "fetch",
      vi.fn(async () => jsonResponse({ message: "title is required" }, 400)),
    );
    renderWithQuery(<NoteForm />);

    await userEvent.type(screen.getByLabelText("Title"), "x");
    await userEvent.click(screen.getByRole("button", { name: "Add note" }));

    expect(await screen.findByRole("alert")).toHaveTextContent("title is required");
  });
});
