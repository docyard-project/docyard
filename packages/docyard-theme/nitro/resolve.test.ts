import { describe, it, expect } from "vitest";
import { resolveOgImage, resolveRender, resolveRouteRules } from "./resolve";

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
});

describe("resolveOgImage", () => {
  const native = { satori: "node", resvg: "node" };
  const wasm = { satori: "wasm", resvg: "wasm" };
  it.each([
    // A static build renders every social image while it prerenders, and
    // ships no renderer.
    ["static", "node", true, native],
    ["static", "cloudflare-pages", true, native],
    ["static", "cloudflare-workers", true, native],
    // A server renders the image of a page it renders on request: with the
    // native renderers on Node, and with their WebAssembly builds on
    // Cloudflare, which loads no native add-on.
    ["hybrid", "node", false, native],
    ["ssr", "node", false, native],
    ["hybrid", "cloudflare-pages", false, wasm],
    ["hybrid", "cloudflare-workers", false, wasm],
    ["ssr", "cloudflare-pages", false, wasm],
    ["ssr", "cloudflare-workers", false, wasm],
  ] as const)(
    "(%s,%s) -> zeroRuntime=%s runtime=%j",
    (mode, target, zeroRuntime, runtime) => {
      const options = resolveOgImage(mode, target);
      expect(options.zeroRuntime).toBe(zeroRuntime);
      expect(options.compatibility).toEqual({ runtime });
    },
  );
});
