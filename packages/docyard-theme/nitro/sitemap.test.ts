import { describe, it, expect } from "vitest";
import { readdirSync, readFileSync } from "node:fs";
import { join } from "node:path";
import {
  CONTENT_ROBOTS_ROUTES,
  LISTING_ROUTES,
  pageEntries,
  pageRoutes,
  familySitemaps,
  robotsTxt,
  servesOnRequest,
  sitemapIndexXml,
  sitemapOptions,
  withAssetSpelling,
  withBaseFreeHome,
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

describe("sitemapIndexXml", () => {
  it("lists each sitemap, escaped", () => {
    expect(
      sitemapIndexXml([
        "https://example.org/sitemap.xml",
        "https://example.org/a/sitemap.xml?x=1&y=2",
      ]),
    ).toBe(
      '<?xml version="1.0" encoding="UTF-8"?>\n' +
        '<sitemapindex xmlns="http://www.sitemaps.org/schemas/sitemap/0.9">\n' +
        "  <sitemap><loc>https://example.org/sitemap.xml</loc></sitemap>\n" +
        "  <sitemap><loc>https://example.org/a/sitemap.xml?x=1&amp;y=2</loc></sitemap>\n" +
        "</sitemapindex>\n",
    );
  });

  it("escapes the other characters XML reserves", () => {
    // Angle brackets and quotes cannot stand in an address, so they are
    // percent-encoded; the apostrophe can, and is escaped for XML.
    expect(sitemapIndexXml([`https://example.org/<a>"b"'c'`])).toContain(
      "<loc>https://example.org/%3Ca%3E%22b%22&apos;c&apos;</loc>",
    );
  });

  // The sitemap protocol needs RFC 3986 addresses, which a member's
  // address with a space or a non-ASCII character is not as written.
  it("percent-encodes what an address cannot hold, once", () => {
    const xml = sitemapIndexXml([
      "https://example.org/my docs/sitemap.xml",
      "https://example.org/dócs/sitemap.xml",
      "https://example.org/a%20b/sitemap.xml",
    ]);
    expect(xml).toContain(
      "<loc>https://example.org/my%20docs/sitemap.xml</loc>",
    );
    expect(xml).toContain(
      "<loc>https://example.org/d%C3%B3cs/sitemap.xml</loc>",
    );
    expect(xml).toContain("<loc>https://example.org/a%20b/sitemap.xml</loc>");
  });
});

describe("familySitemaps", () => {
  it("reads the list of the family's sitemaps", () => {
    const list = [
      "https://example.org/sitemap.xml",
      "https://example.org/a/sitemap.xml",
    ];
    expect(
      familySitemaps({ DOCYARD_SITEMAP_INDEX: JSON.stringify(list) }),
    ).toEqual(list);
  });

  it("is empty without a list, or when the list is malformed", () => {
    for (const value of [
      undefined,
      "",
      "not json",
      '{"a":1}',
      "[1]",
      '["a",1]',
      "[]",
    ]) {
      expect(
        familySitemaps({ DOCYARD_SITEMAP_INDEX: value }),
        String(value),
      ).toEqual([]);
    }
    expect(familySitemaps({})).toEqual([]);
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

// Cloudflare's static assets redirect a request for a file to the spelling
// encodeURIComponent gives each decoded segment of its path, which the
// sitemap module's "$" and "|" are not.
describe("withAssetSpelling", () => {
  const loc = (address: string) => `<loc>${address}</loc>`;

  it("escapes a dollar sign and a vertical bar in an address", () => {
    expect(
      withAssetSpelling(
        [
          loc("https://example.org/api/pkg/$"),
          loc("https://example.org/api/pkg/a|b/c$d"),
        ].join("\n"),
      ),
    ).toBe(
      [
        loc("https://example.org/api/pkg/%24"),
        loc("https://example.org/api/pkg/a%7Cb/c%24d"),
      ].join("\n"),
    );
  });

  it("changes the path only, not the origin", () => {
    expect(withAssetSpelling(loc("https://user$x@example.org/$"))).toBe(
      loc("https://user$x@example.org/%24"),
    );
  });

  // The route of a page with an index signature spells its ":" as itself
  // (see prerenderRoute), and so does the module's address of that page.
  it("escapes the other reserved characters encodePath keeps", () => {
    expect(
      withAssetSpelling(
        loc("https://example.org:8080/api/pkg/J/%5Bkey:%20string%5D"),
      ),
    ).toBe(loc("https://example.org:8080/api/pkg/J/%5Bkey%3A%20string%5D"));
    expect(
      withAssetSpelling(loc("https://example.org/api/pkg/a,b;c=d@e")),
    ).toBe(loc("https://example.org/api/pkg/a%2Cb%3Bc%3Dd%40e"));
  });

  it("keeps an XML character reference", () => {
    const xml = loc("https://example.org/api/pkg/a&amp;b&#38;c&#x26;d");
    expect(withAssetSpelling(xml)).toBe(xml);
  });

  it("leaves the characters encodeURIComponent keeps, and the rest of the file", () => {
    const xml = [
      "<urlset>",
      loc("https://example.org/api/pkg/C/()"),
      loc("https://example.org/api/pkg/n!/q'/s*"),
      loc("https://example.org/api/pkg/%3Cb%3E"),
      "<lastmod>$|</lastmod>",
      "</urlset>",
    ].join("\n");
    expect(withAssetSpelling(xml)).toBe(xml);
  });
});

describe("sitemapOptions", () => {
  it("is off unless the command turns it on", () => {
    expect(sitemapOptions({}).enabled).toBe(false);
  });

  it("is on when the command turns it on", () => {
    expect(sitemapOptions({ DOCYARD_SITEMAP: "1" }).enabled).toBe(true);
  });

  it("gives the pages of a family root a file next to its index", () => {
    const root = JSON.stringify(["https://example.org/sitemap_pages.xml"]);
    expect(sitemapOptions({}).sitemapName).toBe("sitemap.xml");
    expect(sitemapOptions({ DOCYARD_SITEMAP_INDEX: root }).sitemapName).toBe(
      "sitemap_pages.xml",
    );
    // Without a readable list no index is written, so the pages keep the name.
    expect(
      sitemapOptions({ DOCYARD_SITEMAP_INDEX: "not json" }).sitemapName,
    ).toBe("sitemap.xml");
  });

  it("stays off for a design preview", () => {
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
    // A hybrid site on Cloudflare renders content pages on request only
    // with D1; without it every content page is prerendered, and the
    // sitemap with them.
    expect(
      sitemapOptions({
        DOCYARD_RENDER_MODE: "hybrid",
        DOCYARD_RENDER_TARGET: "cloudflare-pages",
        DOCYARD_CONTENT_RUNTIME: "d1",
      }).zeroRuntime,
    ).toBe(false);
    expect(
      sitemapOptions({
        DOCYARD_RENDER_MODE: "hybrid",
        DOCYARD_RENDER_TARGET: "cloudflare-workers",
        DOCYARD_CONTENT_RUNTIME: "d1",
      }).zeroRuntime,
    ).toBe(false);
    expect(
      sitemapOptions({
        DOCYARD_RENDER_MODE: "hybrid",
        DOCYARD_RENDER_TARGET: "cloudflare-pages",
        DOCYARD_CONTENT_RUNTIME: "build",
      }).zeroRuntime,
    ).toBe(true);
    expect(
      sitemapOptions({
        DOCYARD_RENDER_MODE: "hybrid",
        DOCYARD_RENDER_TARGET: "cloudflare-workers",
      }).zeroRuntime,
    ).toBe(true);
  });

  it("leaves out past site versions", () => {
    const md = expect.any(RegExp);
    expect(
      sitemapOptions({
        DOCYARD_VERSIONS:
          '[{"slug":"v1.2","tag":"v1.2.0"},{"slug":"v1.1","tag":"v1.1.3"}]',
      }).exclude,
    ).toEqual(["/v1.2", "/v1.2/**", "/v1.1", "/v1.1/**", md]);
    expect(sitemapOptions({}).exclude).toEqual([md]);
    expect(sitemapOptions({ DOCYARD_VERSIONS: "not json" }).exclude).toEqual([
      md,
    ]);
    expect(
      sitemapOptions({ DOCYARD_VERSIONS: '[{"tag":"v1"}]' }).exclude,
    ).toEqual([md]);
  });

  it("leaves out Markdown addresses", () => {
    const rule = sitemapOptions({ DOCYARD_SITEMAP: "1" }).exclude.at(-1);
    expect(rule).toBeInstanceOf(RegExp);
    const pattern = rule as RegExp;
    expect(pattern.test("/docs.md")).toBe(true);
    expect(pattern.test("/index.md")).toBe(true);
    expect(pattern.test("/docs")).toBe(false);
    expect(pattern.test("/md")).toBe(false);
  });

  it("renders on request in hybrid and ssr", () => {
    expect(servesOnRequest({ DOCYARD_RENDER_MODE: "hybrid" })).toBe(true);
    expect(servesOnRequest({ DOCYARD_RENDER_MODE: "ssr" })).toBe(true);
    expect(servesOnRequest({ DOCYARD_RENDER_MODE: "static" })).toBe(false);
    expect(servesOnRequest({})).toBe(false);
  });
});

describe("pageEntries", () => {
  // Content pages as the on-request sitemap reads them, without front matter.
  const pages = (...paths: string[]) => paths.map((path) => ({ path }));

  it("lists each content page", () => {
    expect(pageEntries(pages("/", "/guide"), [], [])).toEqual([
      { loc: "/" },
      { loc: "/guide" },
    ]);
  });

  it("lists each page route of the app, a listing once it has entries", () => {
    const entries = pageEntries(
      pages("/", "/guide", "/blog/first"),
      [],
      ["/", "/blog", "/papers", "/about"],
    );
    expect(entries).toEqual([
      { loc: "/" },
      { loc: "/guide" },
      { loc: "/blog/first" },
      { loc: "/blog" },
      { loc: "/about" },
    ]);

    const own = pageEntries(pages("/blog", "/blog/first"), [], ["/blog"]);
    expect(own.filter((e) => e.loc === "/blog")).toHaveLength(1);
  });

  // Nothing but the app's page routes adds a listing.
  it("adds no listing for content below it", () => {
    expect(pageEntries(pages("/blog/first"), [], [])).toEqual([
      { loc: "/blog/first" },
    ]);
  });

  // A page with `unlisted: true` in its front matter carries a robots noindex
  // tag and is left out, as the prerendered sitemap leaves it out.
  it("leaves out an unlisted page", () => {
    expect(
      pageEntries(
        [
          { path: "/guide", meta: {} },
          { path: "/draft", meta: { unlisted: true } },
          { path: "/notes", meta: { unlisted: false } },
        ],
        [],
        [],
      ),
    ).toEqual([{ loc: "/guide" }, { loc: "/notes" }]);
  });

  // Only the boolean true unlists a page, as only true sets the robots tag.
  it("lists a page whose unlisted value is not the boolean true", () => {
    for (const unlisted of ["true", "yes", 1, null]) {
      expect(
        pageEntries([{ path: "/guide", meta: { unlisted } }], [], []),
      ).toEqual([{ loc: "/guide" }]);
    }
  });

  // A listing is a page of its own without the robots tag, so it stays
  // listed when its entries are unlisted.
  it("keeps a listing whose entries are all unlisted", () => {
    const entries = pageEntries(
      [{ path: "/blog/draft", meta: { unlisted: true } }],
      [],
      ["/blog"],
    );
    expect(entries).toEqual([{ loc: "/blog" }]);
  });

  // The home page route renders the content page at "/" and takes its robots
  // tag, so an unlisted home page is left out, as a static build leaves it out.
  it("leaves out an app route whose content page is unlisted", () => {
    const entries = pageEntries(
      [
        { path: "/", meta: { unlisted: true } },
        { path: "/guide", meta: {} },
      ],
      [],
      ["/"],
    );
    expect(entries).toEqual([{ loc: "/guide" }]);
  });

  // The blog and papers listings are pages of their own, without the robots
  // tag of a content page at their address, which they shadow; a static build
  // lists them too.
  it("keeps a listing at the address of an unlisted content page", () => {
    const entries = pageEntries(
      [
        { path: "/blog", meta: { unlisted: true } },
        { path: "/papers", meta: { unlisted: true } },
        { path: "/blog/first", meta: {} },
        { path: "/papers/first", meta: {} },
      ],
      [],
      ["/", "/blog", "/papers"],
    );
    expect(entries).toEqual([
      { loc: "/blog/first" },
      { loc: "/papers/first" },
      { loc: "/" },
      { loc: "/blog" },
      { loc: "/papers" },
    ]);
  });

  // A listing without entries carries a robots noindex tag, so a static
  // build leaves it out as well, whatever content page lies at its address.
  it("leaves out a listing without entries", () => {
    expect(
      pageEntries(pages("/guide", "/blogs/first"), [], ["/blog", "/papers"]),
    ).toEqual([{ loc: "/guide" }, { loc: "/blogs/first" }]);
    expect(
      pageEntries([{ path: "/blog", meta: { unlisted: true } }], [], ["/blog"]),
    ).toEqual([]);
  });

  it("knows each listing page, and each asks not to be indexed when empty", () => {
    for (const listing of LISTING_ROUTES) {
      const src = readFileSync(
        join(__dirname, `../app/pages${listing}/index.vue`),
        "utf8",
      );
      expect(src).toContain("emptyListingHead(");
    }
    expect([...LISTING_ROUTES].sort()).toEqual(["/blog", "/papers"]);
  });

  // The pages of the app without a parameter that apply a content page's
  // robots tag are the ones CONTENT_ROBOTS_ROUTES names.
  it("names each app route that applies a content page's robots tag", () => {
    // The route of a page file below app/pages; a page named index is its
    // folder's.
    const routeOf = (file: string) =>
      `/${file.replace(/\\/g, "/").replace(/\.vue$/, "")}`.replace(
        /(^|\/)index$/,
        "",
      ) || "/";
    expect(["index.vue", "blog/index.vue", "reindex.vue"].map(routeOf)).toEqual(
      ["/", "/blog", "/reindex"],
    );

    const pagesDir = join(__dirname, "../app/pages");
    const routes = readdirSync(pagesDir, { recursive: true })
      .map(String)
      .filter((file) => file.endsWith(".vue") && !file.includes("["))
      .filter((file) =>
        readFileSync(join(pagesDir, file), "utf8").includes("unlistedHead("),
      )
      .map(routeOf);
    expect(routes.sort()).toEqual([...CONTENT_ROBOTS_ROUTES].sort());
  });

  // An API path keeps the escapes of its id ("%26" is part of the name), so
  // the sitemap module must not encode it again; a non-ASCII character is
  // still encoded here.
  it("keeps API paths as escaped and encodes the rest", () => {
    expect(pageEntries([], ["/api/pkg/f%26g", "/api/pkg/über"], [])).toEqual([
      { loc: "/api/pkg/f%26g", _encoded: true },
      { loc: "/api/pkg/%C3%BCber", _encoded: true },
    ]);
  });

  // A hybrid build prerenders most API pages, and the sitemap module lists
  // such a page at the address it builds from the prerendered route
  // (encodePath of the decoded route). That address spells "$" and "|" as
  // themselves, so the entry here does the same and the module merges the
  // two into one; withAssetSpelling escapes them again in the sitemap.
  it("spells the escapes the module decodes in a prerendered route as characters", () => {
    const cases: [string, string][] = [
      ["/api/pkg/n!", "/api/pkg/n!"],
      ["/api/pkg/C/()", "/api/pkg/C/()"],
      ["/api/pkg/%24", "/api/pkg/$"],
      ["/api/pkg/a%24b~2", "/api/pkg/a$b~2"],
      ["/api/pkg/a%7Cb", "/api/pkg/a|b"],
      [
        "/api/pkg/Queue/%5Bkey%3A%20string%5D",
        "/api/pkg/Queue/%5Bkey:%20string%5D",
      ],
      ["/api/pkg/a%2Cb%3Bc%3Dd%40e", "/api/pkg/a,b;c=d@e"],
      ["/api/pkg/index/", "/api/pkg/index/"],
    ];
    for (const [path, loc] of cases) {
      expect(pageEntries([], [path], [])).toEqual([{ loc, _encoded: true }]);
    }
  });

  // These escapes come out of a prerendered route unchanged ("%26", "%2B"),
  // or belong to a page that is never prerendered ("%2E", "%7E").
  it("keeps every other escape", () => {
    for (const path of [
      "/api/pkg/a%26b%2Bc",
      "/api/pkg/a%3Cb%3E",
      "/api/pkg/%7Edrop",
      "/api/pkg/Queue/a%7Eb",
      "/api/pkg/%5BSymbol%2Eiterator%5D",
    ]) {
      expect(pageEntries([], [path], [])).toEqual([
        { loc: path, _encoded: true },
      ]);
    }
  });
});

// Nuxt's prerender plugin (pages/runtime/plugins/prerender.server.js) hands
// the prerenderer every page route without a parameter, and the path a
// catch-all route at its level stands for.
describe("pageRoutes", () => {
  it("lists the page routes a crawling build prerenders", () => {
    expect(
      pageRoutes([
        { path: "/" },
        { path: "/:slug(.*)*" },
        { path: "/api/:slug(.*)*" },
        { path: "/v1.0/api/pkg/:slug(.*)*" },
        { path: "/blog" },
        { path: "/papers" },
      ]),
    ).toEqual(["/", "/blog", "/papers"]);
  });

  it("joins child routes to their parent", () => {
    expect(
      pageRoutes([
        {
          path: "/guide",
          children: [
            { path: "" },
            { path: "intro" },
            { path: ":id" },
            { path: "deep", children: [{ path: ":rest(.*)*" }] },
          ],
        },
        { path: "/opt", children: [{ path: ":tab?" }] },
      ]),
    ).toEqual(["/guide", "/guide/intro", "/guide/deep", "/opt"]);
  });
});

// The on-request sitemap reads each content page's front matter, which the
// content collection keeps in `meta` (it has no schema of its own), and hands
// the pages to pageEntries as they are.
describe("the on-request sitemap's content query", () => {
  const src = readFileSync(
    join(__dirname, "../modules/runtime/server/sitemap-pages.ts"),
    "utf8",
  );

  it("selects the front matter along with the path", () => {
    expect(src).toMatch(/\.select\("path", "meta"\)/);
  });

  it("passes the pages on with their front matter", () => {
    expect(src).toMatch(/pageEntries\(docs, apiPages, appRoutes\)/);
  });
});

describe("withBaseFreeHome", () => {
  // Nitro's crawler prerenders the home page below a path a second time at
  // the base-prefixed link it finds in the pages ("/docs/sample/"). The
  // sitemap module drops that route's trailing slash before it strips the
  // base, which it recognizes only with the slash, so it put the base in
  // front a second time: https://example.org/docs/sample/docs/sample.
  it("lists the base-prefixed home page at the base-free home", () => {
    expect(
      withBaseFreeHome(
        [
          { loc: "/" },
          { loc: "/docs/sample/", lastmod: "2026-12-18" },
          "/docs/sample/",
        ],
        "/docs/sample/",
      ),
    ).toEqual([{ loc: "/" }, { loc: "/", lastmod: "2026-12-18" }, "/"]);
  });

  // Every other base-prefixed route keeps the base's slash after the module
  // drops its own, so the module strips the base itself. A page's own path
  // has no trailing slash, even one that equals the base without it.
  it("leaves every other entry alone", () => {
    const urls = [
      { loc: "/docs/sample/api" },
      { loc: "/docs/sample" },
      { loc: "/guide" },
      { loc: "/api/w/1.0/" },
      "/docs/sample/guide",
    ];
    expect(withBaseFreeHome(urls, "/docs/sample/")).toEqual(urls);
  });

  it("changes nothing at the root", () => {
    const urls = [{ loc: "/" }, "/", { loc: "/guide" }];
    expect(withBaseFreeHome(urls, "/")).toEqual(urls);
  });
});
