import { defineConfig } from "cypress";

// End-to-end tests run against the real stack: `make dev` (backend on :8080,
// frontend on :5173) must be running. `make e2e` at the repository root runs them.
export default defineConfig({
  e2e: {
    baseUrl: "http://localhost:5173",
    supportFile: false,
    video: false,
  },
});
