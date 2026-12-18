import { describe, it, expect } from "vitest";
import { readFileSync, readdirSync } from "node:fs";
import { join, relative } from "node:path";
import { fileURLToPath } from "node:url";

const THEME_ROOT = fileURLToPath(new URL(".", import.meta.url));

// ── vite.optimizeDeps.include ─────────────────────────────────────────────────

describe("vite.optimizeDeps.include", () => {
  const configSrc = readFileSync(join(THEME_ROOT, "nuxt.config.ts"), "utf8");

  function extractInclude(src: string): string[] {
    const block = src.match(/optimizeDeps\s*:\s*\{([\s\S]*?)\}/)?.[1] ?? "";
    const arr = block.match(/include\s*:\s*\[([\s\S]*?)\]/)?.[1] ?? "";
    return [...arr.matchAll(/"([^"]+)"/g)].map((r) => r[1]);
  }

  const include = extractInclude(configSrc);

  it("contains dayjs", () => {
    // dayjs ships only a UMD bundle (no exports or module field); Vite serves it
    // raw in dev mode and the browser cannot ESM-import it unless pre-bundled.
    expect(include).toContain("dayjs");
  });

  it("contains the Markdown plugins the API pages load on first use", () => {
    // Without them Vite finds these at runtime and reloads the page in dev,
    // after the first API page has already rendered.
    expect(include).toContain("remark-math");
    expect(include).toContain("rehype-katex");
  });

  it("does not pre-bundle the Scalar viewer", () => {
    // Pre-bundling the viewer makes a regex in a Vite plugin overflow the
    // stack on its very large bundle, and the dev server shows an error.
    const moduleSrc = readFileSync(
      join(THEME_ROOT, "modules/module.ts"),
      "utf8",
    );
    expect(include).not.toContain("@scalar/api-reference");
    expect(moduleSrc).not.toMatch(/optimizeDeps[\s\S]*@scalar\/api-reference/);
  });

  it("contains mermaid", () => {
    // mermaid is lazy-loaded (.client.vue) so Vite's initial dep scan misses its
    // transitive CJS dependency on dayjs; explicit inclusion forces pre-bundling.
    expect(include).toContain("mermaid");
  });
});

// ── <ContentRenderer> must be wrapped in <Suspense> ───────────────────────────

describe("ContentRenderer wrapped in Suspense", () => {
  function collectVueFiles(dir: string): string[] {
    const results: string[] = [];
    for (const entry of readdirSync(dir, { withFileTypes: true })) {
      const abs = join(dir, entry.name);
      if (entry.isDirectory()) results.push(...collectVueFiles(abs));
      else if (entry.name.endsWith(".vue")) results.push(abs);
    }
    return results;
  }

  const PAGES_DIR = join(THEME_ROOT, "app", "pages");
  const pagesWithRenderer = collectVueFiles(PAGES_DIR)
    .map((f) => ({ file: f, src: readFileSync(f, "utf8") }))
    .filter(({ src }) => src.includes("<ContentRenderer"));

  it("at least one page uses ContentRenderer", () => {
    // Guard against a wrong PAGES_DIR path silently producing zero tests.
    expect(pagesWithRenderer.length).toBeGreaterThan(0);
  });

  for (const { file, src } of pagesWithRenderer) {
    const label = relative(THEME_ROOT, file);

    it(label, () => {
      // MDCRenderer (rendered by ContentRenderer) has async setup() that awaits
      // component pre-loading.  Without a Suspense boundary, Vue's render function
      // runs before setup() resolves → "Property X not defined on instance"
      // hydration warnings in dev mode and mismatches during SSR.
      const rendererPattern = /<ContentRenderer[\s/>]/g;
      let m: RegExpExecArray | null;
      while ((m = rendererPattern.exec(src)) !== null) {
        const pos = m.index;
        const before = src.substring(0, pos);
        const after = src.substring(pos);

        expect(
          before.lastIndexOf("<Suspense"),
          `<Suspense> must open before <ContentRenderer> in ${label}`,
        ).toBeGreaterThanOrEqual(0);

        expect(
          after.indexOf("</Suspense>"),
          `</Suspense> must close after <ContentRenderer> in ${label}`,
        ).toBeGreaterThanOrEqual(0);
      }
    });
  }
});

// ── a design preview ─────────────────────────────────────────────────────────

describe("a design preview", () => {
  it("asks search engines not to list any page", () => {
    // The command sets DOCYARD_UNLISTED for `docyard design preview`; every
    // page then carries the robots tag through the app head, API pages
    // included.
    const src = readFileSync(join(THEME_ROOT, "nuxt.config.ts"), "utf8");
    expect(src).toMatch(
      /process\.env\.DOCYARD_UNLISTED === "1"[\s\S]*?name: "robots", content: "noindex"/,
    );
  });
});

// ── the sitemap ──────────────────────────────────────────────────────────────

describe("the sitemap", () => {
  const src = readFileSync(join(THEME_ROOT, "nuxt.config.ts"), "utf8");

  it("is configured from the environment", () => {
    expect(src).toMatch(/sitemap: sitemapOptions\(process\.env\)/);
  });

  it("loads before Nuxt Content", () => {
    const sitemap = src.indexOf('"@nuxtjs/sitemap",');
    expect(sitemap).toBeGreaterThan(0);
    expect(sitemap).toBeLessThan(src.indexOf('"@nuxt/content",'));
  });
});

// ── Markdown pages ───────────────────────────────────────────────────────────

describe("Markdown pages", () => {
  const src = readFileSync(join(THEME_ROOT, "nuxt.config.ts"), "utf8");
  const template = (name: string) =>
    readFileSync(join(THEME_ROOT, "../../templates/site", name), "utf8");

  it("no longer loads nuxt-llms", () => {
    // The Markdown pages and the LLM files come from the theme's own module.
    expect(src).not.toContain('"nuxt-llms"');
    expect(src).not.toContain('"/llms.txt"');
  });

  it("lists the converter packages for managed sites", () => {
    // The theme has no node_modules of its own inside a site, so a managed
    // site installs what its Markdown conversion imports.
    const manifest = JSON.parse(template("package.json")) as {
      dependencies: Record<string, string>;
    };
    for (const name of [
      "hast-util-to-mdast",
      "mdast-util-to-markdown",
      "mdast-util-gfm",
      "mdast-util-math",
    ]) {
      expect(manifest.dependencies).toHaveProperty(name);
    }
    expect(manifest.dependencies).not.toHaveProperty("nuxt-llms");
    expect(template("nuxt.config.ts")).not.toContain("llms:");
  });
});
