import { describe, it, expect } from "vitest";
import { servesOnRequest, sitemapOptions } from "./sitemap";

describe("sitemapOptions", () => {
  it("is off unless the command turns it on", () => {
    expect(sitemapOptions({}).enabled).toBe(false);
  });

  it("is on when the command turns it on", () => {
    expect(sitemapOptions({ DOCYARD_SITEMAP: "1" }).enabled).toBe(true);
  });

  it("stays off for an unlisted site", () => {
    expect(
      sitemapOptions({ DOCYARD_SITEMAP: "1", DOCYARD_UNLISTED: "1" }).enabled,
    ).toBe(false);
  });

  it("keeps only the prerender source of the module's own", () => {
    const sources = sitemapOptions({}).excludeAppSources;
    expect(sources).toEqual([
      "nuxt:pages",
      "nuxt:route-rules",
      "@nuxt/content@v3:urls",
    ]);
    expect(sources).not.toContain("nuxt:prerender");
  });

  it("writes a plain sitemap", () => {
    const options = sitemapOptions({});
    expect(options.xsl).toBe(false);
    expect(options.credits).toBe(false);
    expect(options.discoverImages).toBe(false);
    expect(options.discoverVideos).toBe(false);
  });

  it("prerenders the sitemap unless pages need it built on request", () => {
    expect(sitemapOptions({}).zeroRuntime).toBe(true);
    expect(
      sitemapOptions({
        DOCYARD_RENDER_MODE: "static",
        DOCYARD_RENDER_TARGET: "cloudflare-workers",
      }).zeroRuntime,
    ).toBe(true);
    expect(sitemapOptions({ DOCYARD_RENDER_MODE: "hybrid" }).zeroRuntime).toBe(
      true,
    );
    expect(sitemapOptions({ DOCYARD_RENDER_MODE: "ssr" }).zeroRuntime).toBe(
      false,
    );
    expect(
      sitemapOptions({
        DOCYARD_RENDER_MODE: "hybrid",
        DOCYARD_RENDER_TARGET: "cloudflare-pages",
      }).zeroRuntime,
    ).toBe(false);
  });

  it("leaves out past site versions", () => {
    expect(
      sitemapOptions({
        DOCYARD_VERSIONS:
          '[{"slug":"v1.2","tag":"v1.2.0"},{"slug":"v1.1","tag":"v1.1.3"}]',
      }).exclude,
    ).toEqual(["/v1.2", "/v1.2/**", "/v1.1", "/v1.1/**"]);
    expect(sitemapOptions({}).exclude).toEqual([]);
    expect(sitemapOptions({ DOCYARD_VERSIONS: "not json" }).exclude).toEqual(
      [],
    );
    expect(
      sitemapOptions({ DOCYARD_VERSIONS: '[{"tag":"v1"}]' }).exclude,
    ).toEqual([]);
  });

  it("renders on request in hybrid and ssr", () => {
    expect(servesOnRequest({ DOCYARD_RENDER_MODE: "hybrid" })).toBe(true);
    expect(servesOnRequest({ DOCYARD_RENDER_MODE: "ssr" })).toBe(true);
    expect(servesOnRequest({ DOCYARD_RENDER_MODE: "static" })).toBe(false);
    expect(servesOnRequest({})).toBe(false);
  });
});
