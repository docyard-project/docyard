import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { createMemoryHistory, createRouter } from "vue-router";
import { planApis } from "../../app/utils/apiFile";
import { readApiDir } from "../../modules/lib/apiDir";
import { pythonLikeFile } from "../fixtures/apiFiles";

// The module's calls into Nuxt, recorded.
const kit = vi.hoisted(() => ({
  prerender: [] as string[],
  routeRules: [] as [string, unknown][],
  pages: [] as { name?: string; path: string; file?: string }[],
  serverTemplates: [] as { filename: string; getContents: () => string }[],
}));

vi.mock("@nuxt/kit", () => ({
  defineNuxtModule: (definition: unknown) => definition,
  createResolver: () => ({ resolve: (path: string) => path }),
  addPrerenderRoutes: (routes: string[]) => kit.prerender.push(...routes),
  extendRouteRules: (path: string, rule: unknown) =>
    kit.routeRules.push([path, rule]),
  extendPages: (fn: (pages: typeof kit.pages) => void) => fn(kit.pages),
  addTemplate: () => {},
  addServerTemplate: (template: (typeof kit.serverTemplates)[number]) =>
    kit.serverTemplates.push(template),
}));

const { default: apiModule } = await import("../../modules/module");

let dir: string;

beforeEach(() => {
  dir = mkdtempSync(join(tmpdir(), "docyard-module-"));
  kit.prerender.length = 0;
  kit.routeRules.length = 0;
  kit.pages.length = 0;
  kit.serverTemplates.length = 0;
  vi.spyOn(console, "warn").mockImplementation(() => {});
});
afterEach(() => {
  rmSync(dir, { recursive: true, force: true });
  vi.restoreAllMocks();
});

function write(path: string, value: unknown) {
  const full = join(dir, "public/docyard", path);
  mkdirSync(join(full, ".."), { recursive: true });
  writeFileSync(full, JSON.stringify(value));
}

const docs = (name: string) => ({ ...pythonLikeFile(), name });

function setup(baseURL: string) {
  write("pkg.versions.json", {
    name: "pkg",
    latest: "v2.0",
    versions: [
      { slug: "v2.0", version: "v2.0.3", unreleased: false },
      { slug: "v1.4", version: "1.4.9", unreleased: false },
    ],
  });
  write("pkg/v2.0/pkg.docs.json", docs("pkg"));
  write("pkg/v1.4/pkg.docs.json", docs("pkg"));
  write("@v1.0/pkg.docs.json", docs("pkg"));
  const module = apiModule as unknown as {
    setup: (options: object, nuxt: object) => void;
  };
  module.setup({}, { options: { rootDir: dir, app: { baseURL } } });
}

describe("the API module under a base path", () => {
  // Nuxt's client-side route-rule middleware reuses a redirect rule's target
  // as a router path, and the router puts the base before it again. The API
  // page's own middleware redirects the API's path instead.
  it("registers no route rule, and prerenders the API's own path", () => {
    setup("/docs/");
    expect(kit.routeRules).toEqual([]);
    expect(kit.prerender).toContain("/api/pkg");
    expect(kit.prerender).toContain("/api/pkg/");
    expect(kit.prerender.some((r) => r.startsWith("/docs/"))).toBe(false);
  });
});

describe("the API pages of past site versions", () => {
  function router() {
    const routes = [
      ...kit.pages.map((page) => ({
        name: page.name,
        path: page.path,
        component: {},
        meta: { api: true },
      })),
      { name: "content", path: "/:slug(.*)*", component: {} },
    ];
    return createRouter({ history: createMemoryHistory(), routes });
  }
  const isApiPage = (r: ReturnType<typeof router>, path: string) =>
    r.resolve(path).meta.api === true;

  it("take only the paths of that site version's APIs", () => {
    setup("/");
    const r = router();
    expect(isApiPage(r, "/v1.0/api/pkg")).toBe(true);
    expect(isApiPage(r, "/v1.0/api/pkg/Queue/put")).toBe(true);
    expect(isApiPage(r, "/v1.0/api/pkg/Queue.put")).toBe(true);
    // A hand-written page below the site version's `api` folder.
    expect(isApiPage(r, "/v1.0/api/guide/a.b")).toBe(false);
    expect(isApiPage(r, "/v1.0/api")).toBe(false);
    expect(isApiPage(r, "/v1.0/api/")).toBe(false);
  });
});

describe("the API module and the sitemap", () => {
  // The sitemap module writes a version's index without its slash, which
  // the server plugin gives back.
  it("hands the directory indexes to the server", () => {
    setup("/");
    const template = kit.serverTemplates.find(
      (t) => t.filename === "#docyard/sitemap-directories.mjs",
    );
    expect(template?.getContents()).toBe(
      'export default ["/api/pkg/v2.0/","/api/pkg/v1.4/"];\n',
    );
  });

  // The Markdown middleware parses API routes and finds archived pages
  // with the manifest.
  it("hands the manifest to the server", () => {
    setup("/");
    const template = kit.serverTemplates.find(
      (t) => t.filename === "#docyard/api-manifest.mjs",
    );
    const read = readApiDir(join(dir, "public/docyard"));
    const { manifest } = planApis(read.files, read.versionLists);
    expect(manifest.apis.map((a) => a.name)).toEqual(["pkg"]);
    expect(template?.getContents()).toBe(
      `export default ${JSON.stringify(manifest)};\n`,
    );
  });

  // A server renders the API pages on request; the sitemap lists them.
  it("hands the API pages to the server", () => {
    setup("/");
    const template = kit.serverTemplates.find(
      (t) => t.filename === "#docyard/sitemap-api-pages.mjs",
    );
    const read = readApiDir(join(dir, "public/docyard"));
    const pages = planApis(read.files, read.versionLists).pages;
    expect(pages).toContain("/api/pkg/v2.0/Queue/put");
    expect(template?.getContents()).toBe(
      `export default ${JSON.stringify(pages)};\n`,
    );
  });
});
