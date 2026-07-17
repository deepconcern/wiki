import { defineConfig, globalIgnores } from "eslint/config";
import nextVitals from "eslint-config-next/core-web-vitals";
import nextTs from "eslint-config-next/typescript";

const eslintConfig = defineConfig([
  ...nextVitals,
  ...nextTs,
  // Override default ignores of eslint-config-next.
  globalIgnores([
    // Default ignores of eslint-config-next:
    ".next/**",
    "out/**",
    "build/**",
    "next-env.d.ts",
    // graphql-codegen output — do not hand-edit or lint, regenerate instead.
    "src/gql/**",
  ]),
  {
    // TypeScript declaration-merging files (e.g. extending bun:test's
    // Matchers with jest-dom's types) are necessarily "empty" interfaces
    // that only `extends`, and their imports are merge targets rather than
    // used values — both are false positives from these two rules.
    files: ["**/*.d.ts"],
    rules: {
      "@typescript-eslint/no-unused-vars": "off",
      "@typescript-eslint/no-empty-object-type": "off",
    },
  },
]);

export default eslintConfig;
