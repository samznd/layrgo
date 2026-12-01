import js from "@eslint/js";
import prettier from "eslint-config-prettier";
import reactHooks from "eslint-plugin-react-hooks";
import reactRefresh from "eslint-plugin-react-refresh";
import globals from "globals";
import tseslint from "typescript-eslint";

export default tseslint.config(
  // src/api is generated from api/openapi.yaml: never edited, never linted.
  { ignores: ["dist", "src/api", "cypress/screenshots", "cypress/videos"] },
  {
    files: ["**/*.{ts,tsx}"],
    extends: [js.configs.recommended, ...tseslint.configs.strict],
    languageOptions: { globals: globals.browser },
    plugins: { "react-hooks": reactHooks, "react-refresh": reactRefresh },
    rules: {
      ...reactHooks.configs.recommended.rules,
      "react-refresh/only-export-components": ["warn", { allowConstantExport: true }],
      // Constitution: components and features never call fetch directly;
      // all server calls go through the generated client in src/shared/api.
      "no-restricted-globals": [
        "error",
        { name: "fetch", message: "Use the generated API client (@/shared/api) instead of fetch." },
      ],
      "no-restricted-properties": [
        "error",
        {
          object: "window",
          property: "fetch",
          message: "Use the generated API client (@/shared/api).",
        },
        {
          object: "globalThis",
          property: "fetch",
          message: "Use the generated API client (@/shared/api).",
        },
      ],
      "no-restricted-imports": [
        "error",
        {
          paths: [
            { name: "openapi-fetch", message: "Import the client from @/shared/api instead." },
            { name: "axios", message: "Use the generated API client (@/shared/api)." },
          ],
        },
      ],
    },
  },
  {
    // The one place allowed to create the client and touch fetch, and tests
    // that stub it.
    files: ["src/shared/api/**", "src/**/*.test.{ts,tsx}", "src/shared/test/**"],
    rules: {
      "no-restricted-globals": "off",
      "no-restricted-properties": "off",
      "no-restricted-imports": "off",
    },
  },
  {
    files: ["cypress/**/*.ts", "cypress.config.ts"],
    languageOptions: { globals: { ...globals.node } },
  },
  prettier,
);
