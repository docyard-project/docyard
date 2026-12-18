import { describe, it, expect } from "vitest";
import {
  resolveContentPrerender,
  resolveOgImage,
  resolvePageAliases,
  resolveRender,
  resolveRouteRules,
} from "./resolve";

describe("resolveRender", () => {
  it.each([
    // mode,    target,                preset,               ssr,  crawl, routes
    ["static", "node", "static", true, true, []],
    ["static", "cloudflare-pages", "static", true, true, []],
    ["static", "cloudflare-workers", "static", true, true, []],
    ["hybrid", "node", "node-server", true, true, ["/"]],
    ["hybrid", "cloudflare-pages", "cloudflare-pages", true, true, ["/"]],
    ["hybrid", "cloudflare-workers", "cloudflare-module", true, true, ["/"]],
    ["ssr", "node", "node-server", true, false, []],
    ["ssr", "cloudflare-pages", "cloudflare-pages", true, false, []],
    ["ssr", "cloudflare-workers", "cloudflare-module", true, false, []],
  ] as const)(
    "(%s,%s) -> preset=%s ssr=%s crawl=%s routes=%j",
    (mode, target, preset, ssr, crawl, routes) => {
      const r = resolveRender(mode, target);
      expect(r.preset).toBe(preset);
      expect(r.ssr).toBe(ssr);
      expect(r.prerenderCrawl).toBe(crawl);
      expect(r.prerenderRoutes).toEqual(routes);
    },
  );

  it("hybrid force-prerenders all routes; ssr does not", () => {
    expect(resolveRouteRules("hybrid")).toEqual({ "/**": { prerender: true } });
    expect(resolveRouteRules("ssr")).toEqual({});
    expect(resolveRouteRules("static")).toEqual({});
  });

  it("keeps the base rule of a pattern the project also sets", () => {
    const headers = { "x-frame-options": "DENY" };
    expect(resolveRouteRules("hybrid", { "/**": { headers } })).toEqual({
      "/**": { prerender: true, headers },
    });
  });

  it("lets the project's option win over the base rule's", () => {
    expect(
      resolveRouteRules("hybrid", { "/**": { prerender: false } }),
    ).toEqual({ "/**": { prerender: false } });
  });

  it("adds the project's other patterns without touching the base rule", () => {
    expect(
      resolveRouteRules("hybrid", { "/admin/**": { ssr: false } }),
    ).toEqual({
      "/**": { prerender: true },
      "/admin/**": { ssr: false },
    });
    expect(resolveRouteRules("ssr", { "/a": { swr: 60 } })).toEqual({
      "/a": { swr: 60 },
    });
  });

  it("does not change the rules it was given", () => {
    const extra = { "/**": { headers: { a: "b" } } };
    resolveRouteRules("hybrid", extra);
    expect(extra).toEqual({ "/**": { headers: { a: "b" } } });
  });
});

describe("resolveOgImage", () => {
  const native = { satori: "node", resvg: "node" };
  const wasm = { satori: "wasm", resvg: "wasm" };
  it.each([
    // A static build renders every social image while it prerenders, and
    // ships no renderer.
    ["static", "node", false, true, true, native],
    ["static", "cloudflare-pages", false, true, true, native],
    ["static", "cloudflare-workers", true, true, true, native],
    // A Node server renders the image of a page it renders on request.
    ["hybrid", "node", false, true, false, native],
    ["ssr", "node", false, true, false, native],
    // Cloudflare does only when the project asks (render.og_images): a
    // render takes more CPU time than the Workers Free plan allows a
    // request. It loads no native add-on, so it renders with the
    // WebAssembly builds.
    ["hybrid", "cloudflare-pages", false, false, true, native],
    ["ssr", "cloudflare-workers", false, false, true, native],
    ["hybrid", "cloudflare-pages", true, true, false, wasm],
    ["hybrid", "cloudflare-workers", true, true, false, wasm],
    ["ssr", "cloudflare-pages", true, true, false, wasm],
    ["ssr", "cloudflare-workers", true, true, false, wasm],
  ] as const)(
    "(%s,%s,og_images=%s) -> enabled=%s zeroRuntime=%s runtime=%j",
    (mode, target, ogImages, enabled, zeroRuntime, runtime) => {
      const options = resolveOgImage(mode, target, ogImages);
      expect(options.enabled).toBe(enabled);
      expect(options.zeroRuntime).toBe(zeroRuntime);
      expect(options.compatibility).toEqual({ runtime });
    },
  );

  it("keeps the images a server renders in a cache of bounded size", () => {
    for (const [mode, target, ogImages] of [
      ["hybrid", "node", false],
      ["ssr", "cloudflare-workers", true],
    ] as const) {
      expect(
        resolveOgImage(mode, target, ogImages).runtimeCacheStorage,
      ).toEqual({ driver: "lru-cache", maxSize: 16 * 1024 * 1024 });
    }
  });

  it("leaves the cache alone where no server renders images", () => {
    expect(resolveOgImage("static", "node", false)).not.toHaveProperty(
      "runtimeCacheStorage",
    );
    expect(resolveOgImage("ssr", "cloudflare-pages", false)).not.toHaveProperty(
      "runtimeCacheStorage",
    );
  });
});

describe("resolvePageAliases", () => {
  it.each([
    // A static build has no server: its host serves the files.
    ["static", "node", null],
    ["static", "cloudflare-pages", null],
    ["static", "cloudflare-workers", null],
    // Nitro's static handler looks a request up by its decoded path, below
    // the base path.
    ["hybrid", "node", { encoded: false, withBase: false }],
    ["ssr", "node", { encoded: false, withBase: false }],
    // The Pages function hands a request to the static assets when its
    // still-encoded path, base path included, is in the manifest.
    ["hybrid", "cloudflare-pages", { encoded: true, withBase: true }],
    ["ssr", "cloudflare-pages", { encoded: true, withBase: true }],
    // Workers answer a request from the static assets before the server
    // runs, so a request that reaches the server has no file.
    ["hybrid", "cloudflare-workers", null],
    ["ssr", "cloudflare-workers", null],
  ] as const)("(%s,%s) -> %j", (mode, target, expected) => {
    expect(resolvePageAliases(mode, target)).toEqual(expected);
  });
});

describe("resolveContentPrerender", () => {
  it.each([
    // A static build has no server, so a page it does not prerender is
    // missing from the site.
    ["static", "node", "build", true],
    ["static", "cloudflare-pages", "build", true],
    ["static", "cloudflare-workers", "build", true],
    // A Node server reads the content database it ships, so it renders a
    // page the crawler did not reach on request.
    ["hybrid", "node", "build", false],
    // On Cloudflare only D1 holds content a server can query, so without it
    // every content page is prerendered.
    ["hybrid", "cloudflare-pages", "build", true],
    ["hybrid", "cloudflare-workers", "build", true],
    ["hybrid", "cloudflare-pages", "d1", false],
    ["hybrid", "cloudflare-workers", "d1", false],
    // An ssr server renders every page on request.
    ["ssr", "node", "build", false],
    ["ssr", "cloudflare-pages", "d1", false],
    ["ssr", "cloudflare-workers", "d1", false],
  ] as const)("(%s,%s,%s) -> %s", (mode, target, runtime, expected) => {
    expect(resolveContentPrerender(mode, target, runtime)).toBe(expected);
  });
});
