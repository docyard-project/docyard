import { defineConfig } from "vitest/config";

export default defineConfig({
  test: {
    include: ["src/**/*.test.ts"],
    environment: "node",
    coverage: {
      provider: "v8",
      include: ["src/**/*.ts"],
      // index.ts is a re-export, types.ts is type-only, and ffi.ts is a thin
      // koffi/native-library wrapper exercised by integration rather than unit
      // tests.
      exclude: ["**/*.test.ts", "src/index.ts", "src/types.ts", "src/ffi.ts"],
      reporter: ["text", "json-summary"],
    },
  },
});
