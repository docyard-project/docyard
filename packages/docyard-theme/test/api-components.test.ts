import { existsSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

// The Markdown renderer of API prose resolves these components by name (see
// ApiMarkdown.vue), so they must be globally registered; see
// global-components.test.ts for why a lazy component breaks hydration there.
const MARKDOWN_COMPONENTS = ["ApiMdLink", "ApiMdTable", "ProsePre"];

const componentsDir = join(
  dirname(fileURLToPath(import.meta.url)),
  "..",
  "app",
  "components",
);

describe("API prose components are globally registered", () => {
  for (const name of MARKDOWN_COMPONENTS) {
    it(`${name} uses the .global.vue suffix`, () => {
      expect(existsSync(join(componentsDir, `${name}.global.vue`))).toBe(true);
    });
  }
});
