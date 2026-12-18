import { describe, it, expect } from "vitest";
import {
  pageEntries,
  robotsTxt,
  servesOnRequest,
  sitemapOptions,
  withDirectorySlashes,
} from "./sitemap";

describe("robotsTxt", () => {
  it("allows everything and names the sitemap", () => {
    const expected =
      "User-agent: *\nAllow: /\n\nSitemap: https://example.org/sitemap.xml\n";
    expect(robotsTxt("https://example.org")).toBe(expected);
    expect(robotsTxt("https://example.org/")).toBe(expected);
  });
});

describe("withDirectorySlashes", () => {
  const loc = (address: string) => `<loc>${address}</loc>`;

  it("gives the home page below a path its slash", () => {
    expect(
      withDirectorySlashes(
        loc("https://example.org/docs/sample"),
        "/docs/sample/",
        [],
      ),
    ).toBe(loc("https://example.org/docs/sample/"));
  });

  it("gives a version index its slash, at the root and below a path", () => {
    expect(
      withDirectorySlashes(loc("https://example.org/api/w/1.0"), "/", [
        "/api/w/1.0/",
      ]),
    ).toBe(loc("https://example.org/api/w/1.0/"));
    expect(
      withDirectorySlashes(
        loc("https://example.org/docs/sample/api/w/1.0"),
        "/docs/sample/",
        ["/api/w/1.0/"],
      ),
    ).toBe(loc("https://example.org/docs/sample/api/w/1.0/"));
  });

  it("leaves other addresses alone", () => {
    for (const address of [
      "https://example.org/docs/sample/guide",
      "https://example.org/docs/samples",
      "https://example.org/docs/sample/api/w/1.0/item",
      "https://example.org/docs/sample/api/w/1.01",
      "https://example.org/docs/sample/api/w/1.0/",
    ]) {
      expect(
        withDirectorySlashes(loc(address), "/docs/sample/", ["/api/w/1.0/"]),
      ).toBe(loc(address));
    }
  });

  it("changes nothing at the root without directories", () => {
    const xml = [
      loc("https://example.org"),
      loc("https://example.org/"),
      loc("https://example.org/guide"),
    ].join("\n");
    expect(withDirectorySlashes(xml, "/", [])).toBe(xml);
  });

  it("matches a directory with a non-ASCII letter in its encoded form", () => {
    expect(
      withDirectorySlashes(
        loc("https://example.org/api/w/%C3%A9t%C3%A9"),
        "/",
        ["/api/w/été/"],
      ),
    ).toBe(loc("https://example.org/api/w/%C3%A9t%C3%A9/"));
  });
});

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

describe("pageEntries", () => {
  it("lists each content page", () => {
    expect(pageEntries(["/", "/guide"], [])).toEqual([
      { loc: "/" },
      { loc: "/guide" },
    ]);
  });

  it("adds a listing that has entries", () => {
    const both = pageEntries(["/blog/first", "/papers/one"], []);
    expect(both).toContainEqual({ loc: "/blog" });
    expect(both).toContainEqual({ loc: "/papers" });

    const none = pageEntries(["/blogging"], []);
    expect(none).not.toContainEqual({ loc: "/blog" });
    expect(none).not.toContainEqual({ loc: "/papers" });

    const own = pageEntries(["/blog", "/blog/first"], []);
    expect(own.filter((e) => e.loc === "/blog")).toHaveLength(1);
  });

  // An API path keeps the escapes of its id ("%3A" is part of the name), so
  // the sitemap module must not encode it again; a non-ASCII character is
  // still encoded here.
  it("keeps API paths as escaped and encodes the rest", () => {
    expect(pageEntries([], ["/api/pkg/f%3Ag", "/api/pkg/über"])).toEqual([
      { loc: "/api/pkg/f%3Ag", _encoded: true },
      { loc: "/api/pkg/%C3%BCber", _encoded: true },
    ]);
  });

  // A hybrid build prerenders most API pages, and the sitemap module lists
  // such a page at the address it builds from the prerendered route
  // (encodePath of the decoded route). That address spells these six escapes
  // as their characters, so the entry here does the same and the module
  // merges the two into one.
  it("spells the escapes the module decodes in a prerendered route as characters", () => {
    const cases: [string, string][] = [
      ["/api/pkg/n%21", "/api/pkg/n!"],
      ["/api/pkg/q%27", "/api/pkg/q'"],
      ["/api/pkg/C/%28%29", "/api/pkg/C/()"],
      ["/api/pkg/C/new%28%29", "/api/pkg/C/new()"],
      ["/api/pkg/s%2A", "/api/pkg/s*"],
      ["/api/pkg/a%7Cb", "/api/pkg/a|b"],
    ];
    for (const [path, loc] of cases) {
      expect(pageEntries([], [path])).toEqual([{ loc, _encoded: true }]);
    }
  });

  // These escapes come out of a prerendered route unchanged, or belong to a
  // page that is never prerendered; "%7E" read as "~" would start an id's
  // tag suffix and name another item.
  it("keeps every other escape", () => {
    for (const path of [
      "/api/pkg/Queue/%5Bkey%3A%20string%5D",
      "/api/pkg/a%3Cb%3E",
      "/api/pkg/%7Edrop",
      "/api/pkg/%5BSymbol%2Eiterator%5D",
    ]) {
      expect(pageEntries([], [path])).toEqual([{ loc: path, _encoded: true }]);
    }
  });
});
