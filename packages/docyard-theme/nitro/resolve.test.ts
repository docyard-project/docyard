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
  it.each([
    // A static build renders every social image while it prerenders, and
    // ships no renderer.
    ["static", "node", true, true],
    ["static", "cloudflare-pages", true, true],
    ["static", "cloudflare-workers", true, true],
    // A Node server renders the image of a page it renders on request.
    ["hybrid", "node", true, false],
    ["ssr", "node", true, false],
    // Cloudflare targets in hybrid and ssr have no social images.
    ["hybrid", "cloudflare-pages", false, true],
    ["hybrid", "cloudflare-workers", false, true],
    ["ssr", "cloudflare-pages", false, true],
    ["ssr", "cloudflare-workers", false, true],
  ] as const)(
    "(%s,%s) -> enabled=%s zeroRuntime=%s",
    (mode, target, enabled, zeroRuntime) => {
      const options = resolveOgImage(mode, target);
      expect(options.enabled).toBe(enabled);
      expect(options.zeroRuntime).toBe(zeroRuntime);
    },
  );

  it("renders on a Node server with the native renderers", () => {
    for (const mode of ["hybrid", "ssr"] as const) {
      expect(resolveOgImage(mode, "node").compatibility).toEqual({
        runtime: { satori: "node", resvg: "node" },
      });
    }
  });
});
