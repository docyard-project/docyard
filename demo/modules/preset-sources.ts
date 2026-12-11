/**
 * Gives the demo every design preset's files as plain strings, through
 * the generated module `#build/preset-sources.mjs`:
 * `{ [preset]: { design: <DESIGN.md>, css: <extra.css> } }`.
 *
 * Importing the extra.css files directly (Vite's `?raw`) works in
 * development but breaks the production server build, whose style handling
 * still treats them as stylesheets. During development the module is
 * regenerated whenever a preset file changes.
 */
import { existsSync, readdirSync, readFileSync, watch } from "node:fs";
import { join, resolve } from "node:path";
import {
  addTemplate,
  addTypeTemplate,
  defineNuxtModule,
  updateTemplates,
} from "@nuxt/kit";

const FILENAME = "preset-sources.mjs";

export default defineNuxtModule({
  meta: { name: "demo-preset-sources" },
  setup(_options, nuxt) {
    const designsDir = resolve(
      nuxt.options.rootDir,
      "../packages/docyard-theme/designs",
    );

    const read = () => {
      const sources: Record<string, { design: string; css: string }> = {};
      for (const entry of readdirSync(designsDir, { withFileTypes: true })) {
        const designPath = join(designsDir, entry.name, "DESIGN.md");
        if (!entry.isDirectory() || !existsSync(designPath)) continue;
        const cssPath = join(designsDir, entry.name, "extra.css");
        sources[entry.name] = {
          design: readFileSync(designPath, "utf-8"),
          css: existsSync(cssPath) ? readFileSync(cssPath, "utf-8") : "",
        };
      }
      return sources;
    };

    addTemplate({
      filename: FILENAME,
      getContents: () => `export default ${JSON.stringify(read())};\n`,
      write: true,
    });
    addTypeTemplate({
      filename: "types/preset-sources.d.ts",
      getContents: () =>
        `declare module "#build/${FILENAME}" {\n` +
        "  const sources: Record<string, { design: string; css: string }>;\n" +
        "  export default sources;\n" +
        "}\n",
    });

    if (nuxt.options.dev) {
      const watcher = watch(designsDir, { recursive: true }, () =>
        updateTemplates({ filter: (t) => t.filename === FILENAME }),
      );
      nuxt.hook("close", () => watcher.close());
    }
  },
});
