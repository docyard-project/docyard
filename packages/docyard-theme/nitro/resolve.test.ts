import { describe, it, expect } from "vitest";
import { resolveRender, resolveRouteRules } from "./resolve";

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
