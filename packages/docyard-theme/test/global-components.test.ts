import { existsSync } from "node:fs";
import { dirname, join } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

// Components rendered from Markdown must be registered as global — the
// `.global.vue` filename suffix. @nuxtjs/mdc's MDCRenderer resolves body
// components by name inside an async `setup` that awaits each component's lazy
// `__asyncLoader()`. For a non-global (lazy) component that chunk is not loaded
// during client hydration, so the renderer suspends and Vue hydrates a comment
// where SSR emitted a <div> — surfacing as repeated "[Vue warn]: property … not
// defined on instance" plus a hydration mismatch on every content page.
//
// This is a fast, browser-free guard against that failure: a Markdown-facing
// component accidentally added/renamed as a plain `.vue` fails here. Keep the
// list in sync when introducing new Markdown components. Heavy client-only
// visualizations (Mermaid, BenchChart) are intentionally NOT global — they
// render client-side only, and globalizing them pulls mermaid/echarts into
// every prerendered page (which OOMs the static build).
const MARKDOWN_COMPONENTS = [
  "DocyardCallout",
  "DocyardCite",
  "DocyardCrossRef",
  "DocyardEquation",
  "DocyardFamilySites",
  "DocyardFigure",
  "DocyardLicenseCard",
  "DocyardLicenseGrid",
  "DocyardNotebookMeta",
  "DocyardNotebookOutput",
  "DocyardStep",
  "DocyardSteps",
  "DocyardTable",
  "CodeTabs",
  "ProsePre",
  "Bibliography",
  "FullBibliography",
];

const componentsDir = join(
  dirname(fileURLToPath(import.meta.url)),
  "..",
  "app",
  "components",
);

describe("Markdown-facing components are globally registered", () => {
  for (const name of MARKDOWN_COMPONENTS) {
    it(`${name} uses the .global.vue suffix`, () => {
      const isGlobal = existsSync(join(componentsDir, `${name}.global.vue`));
      const isPlain = existsSync(join(componentsDir, `${name}.vue`));
      expect(
        isGlobal,
        isPlain
          ? `${name}.vue must be renamed to ${name}.global.vue (see test header)`
          : `${name}.global.vue not found in app/components`,
      ).toBe(true);
    });
  }
});
