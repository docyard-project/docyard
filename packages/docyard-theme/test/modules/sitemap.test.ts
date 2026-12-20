import {
  existsSync,
  mkdtempSync,
  readFileSync,
  rmSync,
  writeFileSync,
} from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { robotsTxt, sitemapIndexXml } from "../../nitro/sitemap";

// The module's calls into Nuxt, recorded.
const kit = vi.hoisted(() => ({
  serverPlugins: [] as string[],
  serverTemplates: [] as { filename: string; getContents: () => string }[],
}));

vi.mock("@nuxt/kit", () => ({
  defineNuxtModule: (definition: unknown) => definition,
  createResolver: () => ({ resolve: (path: string) => path }),
  addServerPlugin: (plugin: string) => kit.serverPlugins.push(plugin),
  addServerTemplate: (template: (typeof kit.serverTemplates)[number]) =>
    kit.serverTemplates.push(template),
}));

const { default: sitemapModule } = await import("../../modules/sitemap");

type Hook = (...args: unknown[]) => unknown;

let publicDir: string;
let hooks: [string, Hook][];

beforeEach(() => {
  publicDir = mkdtempSync(join(tmpdir(), "docyard-sitemap-"));
  hooks = [];
  kit.serverPlugins.length = 0;
  kit.serverTemplates.length = 0;
  for (const name of [
    "DOCYARD_SITEMAP",
    "DOCYARD_UNLISTED",
    "DOCYARD_RENDER_MODE",
    "NUXT_PUBLIC_SITE_URL",
    "DOCYARD_SITEMAP_INDEX",
  ]) {
    vi.stubEnv(name, undefined);
  }
});
afterEach(() => {
  rmSync(publicDir, { recursive: true, force: true });
  vi.unstubAllEnvs();
});

function setup(baseURL: string) {
  const module = sitemapModule as unknown as {
    setup: (options: object, nuxt: object) => void;
  };
  module.setup(
    {},
    {
      options: { app: { baseURL } },
      hook: (name: string, fn: Hook) => hooks.push([name, fn]),
    },
  );
}

async function buildPublicAssets() {
  const nitro = { options: { output: { publicDir } } };
  for (const [name, fn] of hooks) {
    if (name === "nitro:build:public-assets") await fn(nitro);
  }
}

const hookNames = () => hooks.map(([name]) => name);
const robots = () => join(publicDir, "robots.txt");

describe("robots.txt", () => {
  beforeEach(() => {
    vi.stubEnv("DOCYARD_SITEMAP", "1");
    vi.stubEnv("NUXT_PUBLIC_SITE_URL", "https://example.org");
  });

  it("writes robots.txt naming the sitemap for a site at the root", async () => {
    setup("/");
    await buildPublicAssets();
    expect(readFileSync(robots(), "utf8")).toBe(
      robotsTxt("https://example.org"),
    );
  });

  it("keeps the project's own robots.txt", async () => {
    const own = "User-agent: *\nDisallow: /private/\n";
    writeFileSync(robots(), own);
    setup("/");
    await buildPublicAssets();
    expect(readFileSync(robots(), "utf8")).toBe(own);
  });

  // A crawler reads robots.txt only at the root of the host, which a site
  // below a path does not own.
  it("writes no robots.txt below a path", async () => {
    setup("/docs/");
    expect(hookNames()).not.toContain("nitro:build:public-assets");
    await buildPublicAssets();
    expect(existsSync(robots())).toBe(false);
  });
});

describe("a family root's sitemap index", () => {
  const sitemaps = [
    "https://example.org/sitemap.xml",
    "https://example.org/a/sitemap.xml",
  ];
  const index = () => join(publicDir, "sitemap_index.xml");

  beforeEach(() => {
    vi.stubEnv("DOCYARD_SITEMAP", "1");
    vi.stubEnv("NUXT_PUBLIC_SITE_URL", "https://example.org");
    vi.stubEnv("DOCYARD_SITEMAP_INDEX", JSON.stringify(sitemaps));
  });

  it("writes the family's index and names it in robots.txt", async () => {
    setup("/");
    await buildPublicAssets();
    expect(readFileSync(index(), "utf8")).toBe(sitemapIndexXml(sitemaps));
    expect(readFileSync(robots(), "utf8")).toBe(
      robotsTxt("https://example.org", "/sitemap_index.xml"),
    );
  });

  // A crawler reads robots.txt only at the root of the host, but the index is
  // a file of the site like its sitemap.
  it("writes the index below a path", async () => {
    setup("/docs/");
    expect(hookNames()).toContain("nitro:build:public-assets");
    await buildPublicAssets();
    expect(readFileSync(index(), "utf8")).toBe(sitemapIndexXml(sitemaps));
    expect(existsSync(robots())).toBe(false);
  });

  it("keeps the project's own robots.txt next to the index", async () => {
    const own = "User-agent: *\nDisallow: /private/\n";
    writeFileSync(robots(), own);
    setup("/");
    await buildPublicAssets();
    expect(readFileSync(robots(), "utf8")).toBe(own);
    expect(readFileSync(index(), "utf8")).toBe(sitemapIndexXml(sitemaps));
  });

  it("writes the index of a site without an origin, and no robots.txt", async () => {
    vi.stubEnv("NUXT_PUBLIC_SITE_URL", undefined);
    setup("/");
    await buildPublicAssets();
    expect(existsSync(index())).toBe(true);
    expect(existsSync(robots())).toBe(false);
  });

  it("writes no index for a malformed list", async () => {
    vi.stubEnv("DOCYARD_SITEMAP_INDEX", "not json");
    setup("/");
    await buildPublicAssets();
    expect(existsSync(index())).toBe(false);
    expect(readFileSync(robots(), "utf8")).toBe(
      robotsTxt("https://example.org"),
    );
  });

  it("writes no index for a design preview", async () => {
    vi.stubEnv("DOCYARD_UNLISTED", "1");
    setup("/");
    await buildPublicAssets();
    expect(existsSync(index())).toBe(false);
  });

  it("writes no index for a site without a sitemap", async () => {
    vi.stubEnv("DOCYARD_SITEMAP", undefined);
    setup("/");
    await buildPublicAssets();
    expect(existsSync(index())).toBe(false);
  });
});

describe("directory index addresses", () => {
  it("fixes directory addresses at the root and below a path", () => {
    vi.stubEnv("DOCYARD_SITEMAP", "1");
    for (const base of ["/", "/docs/"]) {
      kit.serverPlugins.length = 0;
      setup(base);
      expect(kit.serverPlugins).toHaveLength(1);
      expect(kit.serverPlugins[0]).toMatch(/runtime\/server\/sitemap-slashes$/);
    }
  });
});

describe("pages a server renders on request", () => {
  const pagesPlugin = () =>
    kit.serverPlugins.filter((p) => /runtime\/server\/sitemap-pages$/.test(p));

  it("adds the content and API pages of a site that renders on request", () => {
    vi.stubEnv("DOCYARD_SITEMAP", "1");
    for (const mode of ["ssr", "hybrid"]) {
      kit.serverPlugins.length = 0;
      vi.stubEnv("DOCYARD_RENDER_MODE", mode);
      setup("/");
      expect(pagesPlugin()).toHaveLength(1);
    }

    kit.serverPlugins.length = 0;
    vi.stubEnv("DOCYARD_RENDER_MODE", "static");
    setup("/");
    expect(pagesPlugin()).toEqual([]);
  });

  // A static build prerenders the app's page routes without a parameter
  // (the blog and papers listings among them) even when they have no
  // entries, so the on-request sitemap gets the same list.
  it("hands the app's page routes to the server", async () => {
    vi.stubEnv("DOCYARD_SITEMAP", "1");
    vi.stubEnv("DOCYARD_RENDER_MODE", "ssr");
    setup("/");
    for (const [name, fn] of hooks) {
      if (name === "pages:resolved") {
        await fn([
          { path: "/" },
          { path: "/:slug(.*)*" },
          { path: "/api/:slug(.*)*" },
          { path: "/blog" },
          { path: "/papers" },
        ]);
      }
    }
    const template = kit.serverTemplates.find(
      (t) => t.filename === "#docyard/sitemap-app-routes.mjs",
    );
    expect(template?.getContents()).toBe(
      'export default ["/","/blog","/papers"];\n',
    );
  });
});

describe("a site without a sitemap", () => {
  beforeEach(() => {
    vi.stubEnv("NUXT_PUBLIC_SITE_URL", "https://example.org");
  });

  it("does nothing without a sitemap", () => {
    vi.stubEnv("DOCYARD_SITEMAP", undefined);
    setup("/");
    expect(hooks).toEqual([]);
    expect(kit.serverPlugins).toEqual([]);
  });

  it("does nothing for a design preview", () => {
    vi.stubEnv("DOCYARD_SITEMAP", "1");
    vi.stubEnv("DOCYARD_UNLISTED", "1");
    setup("/");
    expect(hooks).toEqual([]);
    expect(kit.serverPlugins).toEqual([]);
  });
});
