import { defineConfig } from "vitest/config";

export default defineConfig({
  test: {
    include: ["**/*.test.ts"],
    environment: "node",
    coverage: {
      provider: "v8",
      // Scope coverage to the framework-free logic that is unit-testable here.
      // Vue SFCs (components/pages/layouts) and the Nuxt module need an
      // app-level harness and are tracked separately from this metric.
      include: [
        "remark/**/*.ts",
        "nitro/**/*.ts",
        "app/utils/**/*.ts",
        "app/composables/**/*.ts",
      ],
      exclude: ["**/*.test.ts"],
      reporter: ["text", "json-summary"],
    },
  },
});
