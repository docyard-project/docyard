import { readFileSync, readdirSync, statSync } from "node:fs";
import { dirname, join, relative } from "node:path";
import { fileURLToPath } from "node:url";
import { describe, expect, it } from "vitest";

const appDir = join(dirname(fileURLToPath(import.meta.url)), "..", "app");
const read = (path: string) => readFileSync(join(appDir, path), "utf8");

function sources(dir: string): string[] {
  return readdirSync(dir).flatMap((name) => {
    const path = join(dir, name);
    if (statSync(path).isDirectory()) return sources(path);
    return name.endsWith(".vue") ? [path] : [];
  });
}

describe("page landmarks", () => {
  it("the app shell has one main landmark that the skip link targets", () => {
    const app = read("app.vue");
    expect(app.match(/<UMain\b/g)).toHaveLength(1);
    expect(app).toContain(':id="MAIN_CONTENT_ID"');
    expect(app).toContain("<AppSkipLink />");
    expect(read("components/AppSkipLink.vue")).toContain(
      "`#${MAIN_CONTENT_ID}`",
    );
  });

  it("the error shell has a skip link wherever it has a main landmark", () => {
    const error = read("error.vue");
    expect(error.match(/<UMain\b/g)).toHaveLength(1);
    expect(error).toContain(':id="MAIN_CONTENT_ID"');
    expect(error).toContain("<AppSkipLink />");
  });

  it("no layout, page, or component adds a second main landmark", () => {
    const allowed = new Set(["app.vue", "error.vue"]);
    for (const file of sources(appDir)) {
      const name = relative(appDir, file);
      if (allowed.has(name)) continue;
      const text = readFileSync(file, "utf8");
      expect(text, name).not.toMatch(/<main\b|<UMain\b|role="main"/);
    }
  });

  it("the home link of the header is named by the site, not by a placeholder", () => {
    const header = read("components/AppHeader.vue");
    expect(header).toContain(':title="logoName"');
  });
});

describe("API prose never becomes markup", () => {
  it("no API component renders raw HTML or a default MDC", () => {
    const files = sources(join(appDir, "components")).filter((f) =>
      /\/(Api|DocsApi|DocsOpenApi)[A-Za-z.]*\.vue$/.test(f),
    );
    expect(files.length).toBeGreaterThan(10);
    for (const file of files) {
      const text = readFileSync(file, "utf8");
      expect(text, relative(appDir, file)).not.toMatch(/v-html|<MDC\b/);
    }
  });
});
