import { readdirSync, readFileSync } from "node:fs";
import { join, relative } from "node:path";
import { describe, expect, it } from "vitest";

const theme = join(import.meta.dirname, "../..");

function sources(dir: string): string[] {
  return readdirSync(dir, { withFileTypes: true }).flatMap((entry) => {
    const path = join(dir, entry.name);
    if (entry.isDirectory()) return sources(path);
    return /\.ts$/.test(entry.name) && !/\.(test|d)\.ts$/.test(entry.name)
      ? [path]
      : [];
  });
}

// Nitro's own useAppConfig holds only the inline app config of nuxt.config,
// so a server handler that reads it never sees the site's app.config.ts
// (docyard.name, docyard.csl, ...). Nuxt's, from #imports, merges both.
describe("server code", () => {
  it("reads the app config through Nuxt", () => {
    const files = [
      ...sources(join(theme, "server")),
      ...sources(join(theme, "modules/runtime/server")),
      ...sources(join(theme, "nitro")),
    ];
    const wrong = files.filter((file) =>
      /import\s*\{[^}]*\buseAppConfig\b[^}]*\}\s*from\s*["']nitropack\/runtime["']/.test(
        readFileSync(file, "utf8"),
      ),
    );
    expect(wrong.map((file) => relative(theme, file))).toEqual([]);
  });
});
