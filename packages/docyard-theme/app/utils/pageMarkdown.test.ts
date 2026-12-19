import { describe, expect, it } from "vitest";
import { markdownPages } from "../../nitro/markdown/route";
import { markdownSettings } from "../../nitro/markdown/settings";
import { apiCatalog, type ApiManifest } from "./apiFile";
import { prerenderRoute } from "./apiRoute";
import {
  apiPageMarkdown,
  contentPathsOf,
  storedPageAt,
  pageActions,
  pageLinkAddress,
  pageMarkdownAddress,
  pageMarkdownLinks,
  showsPageActions,
} from "./pageMarkdown";

// An unversioned API pkg and a versioned API w (latest 2.0).
const manifest: ApiManifest = {
  apis: [
    { name: "pkg", title: "pkg", versions: null },
    {
      name: "w",
      title: "Widgets",
      versions: {
        latest: "2.0",
        versions: [
          { slug: "2.0", version: "2.0.1", unreleased: false },
          { slug: "1.0", version: "1.0.4", unreleased: false },
        ],
      },
    },
  ],
  sites: {},
};
const catalog = apiCatalog(manifest);
const site = markdownSettings({});
const page = (path: string, frontmatter: Record<string, unknown> = {}) => ({
  path,
  frontmatter,
});

describe("pageMarkdownAddress", () => {
  it("announces a content page unless it opts out", () => {
    const address = (fm: Record<string, unknown>) =>
      pageMarkdownAddress(site, catalog, "/guide", [page("/guide", fm)]);
    expect(address({})).toBe("/guide.md");
    expect(address({ markdown: false })).toBeNull();
    expect(address({ unlisted: true })).toBeNull();
    expect(address({ unlisted: true, markdown: true })).toBe("/guide.md");
    expect(pageMarkdownAddress(site, catalog, "/", [page("/")])).toBe(
      "/index.md",
    );
  });

  it("follows the site's setting, and announces nothing in a preview", () => {
    const off = markdownSettings({ DOCYARD_MARKDOWN_PAGES: "0" });
    expect(
      pageMarkdownAddress(off, catalog, "/guide", [page("/guide")]),
    ).toBeNull();
    expect(
      pageMarkdownAddress(off, catalog, "/on", [
        page("/on", { markdown: true }),
      ]),
    ).toBe("/on.md");
    const preview = markdownSettings({ DOCYARD_UNLISTED: "1" });
    expect(
      pageMarkdownAddress(preview, catalog, "/on", [
        page("/on", { markdown: true }),
      ]),
    ).toBeNull();
  });

  it("announces a listing only when it lists a page", () => {
    expect(
      pageMarkdownAddress(site, catalog, "/blog", [page("/blog/post")]),
    ).toBe("/blog.md");
    expect(pageMarkdownAddress(site, catalog, "/blog", [])).toBeNull();
    expect(
      pageMarkdownAddress(site, catalog, "/papers", [page("/papers/one")]),
    ).toBe("/papers.md");
    expect(pageMarkdownAddress(site, catalog, "/papers", [])).toBeNull();
  });

  it("announces an API page at its Markdown address", () => {
    const address = (path: string) =>
      pageMarkdownAddress(site, catalog, path, []);
    expect(address("/api/pkg")).toBe("/api/pkg.md");
    expect(address("/api/pkg/Queue")).toBe("/api/pkg/Queue.md");
    // The API page passes its canonical path, with the trailing slash of a
    // version's index and of an item named index.
    expect(address("/api/w/2.0/")).toBe("/api/w/2.0.md");
    expect(address("/api/pkg/index/")).toBe("/api/pkg/index.md");
    // No build has the page of an item that no route can reach.
    expect(address("/api/pkg/a%2Eb")).toBeNull();
    // A versioned API's own path redirects to its latest version.
    expect(address("/api/w")).toBeNull();
  });

  it("lets the hand-written page at an API address turn its Markdown off", () => {
    expect(
      pageMarkdownAddress(site, catalog, "/api/pkg", [
        page("/api/pkg", { markdown: false }),
      ]),
    ).toBeNull();
    // Only its markdown key counts: the API page ignores its unlisted.
    expect(
      pageMarkdownAddress(site, catalog, "/api/pkg", [
        page("/api/pkg", { unlisted: true }),
      ]),
    ).toBe("/api/pkg.md");
    expect(
      pageMarkdownAddress(site, catalog, "/api/w/2.0/", [
        page("/api/w/2.0", { markdown: false }),
      ]),
    ).toBeNull();
  });

  it("treats a hand-written page below /api that names no API as a content page", () => {
    expect(pageMarkdownAddress(site, catalog, "/api", [page("/api")])).toBe(
      "/api.md",
    );
    expect(
      pageMarkdownAddress(site, catalog, "/api/guide", [
        page("/api/guide", { unlisted: true }),
      ]),
    ).toBeNull();
  });

  it("announces nothing for a page that is not there", () => {
    expect(pageMarkdownAddress(site, catalog, null, [])).toBeNull();
    expect(pageMarkdownAddress(site, catalog, "/guide", [])).toBeNull();
  });
});

describe("pageMarkdownLinks", () => {
  it("puts the base path before the address", () => {
    expect(pageMarkdownLinks("/guide.md", "/repo/", "")).toEqual({
      markdownHref: "/repo/guide.md",
      alternateHref: "/repo/guide.md",
    });
  });

  it("gives the alternate link the site's URL, and keeps the actions on this site", () => {
    expect(
      pageMarkdownLinks("/guide.md", "/repo/", "https://example.org"),
    ).toEqual({
      markdownHref: "/repo/guide.md",
      alternateHref: "https://example.org/repo/guide.md",
    });
  });

  it("gives no links to a page without Markdown", () => {
    expect(pageMarkdownLinks(null, "/", "https://example.org")).toEqual({
      markdownHref: null,
      alternateHref: null,
    });
  });
});

describe("prerenderRoute of a page's Markdown address", () => {
  // The request Nitro's prerenderer makes for addresses a page announces.
  // Nuxt's prerenderRoutes escapes each with encodeURIComponent and joins
  // them with ", " into x-nitro-prerender. Nitro splits the header at
  // commas, decodes each entry with decodeURIComponent and then with
  // decodeURI, and requests encodeURI of that.
  const requested = (...addresses: string[]) =>
    addresses
      .map((address) => encodeURIComponent(prerenderRoute(address)!))
      .join(", ")
      .split(",")
      .map((entry) => encodeURI(decodeURI(decodeURIComponent(entry.trim()))));

  it("has Nitro request the address", () => {
    expect(requested("/guide.md")).toEqual(["/guide.md"]);
    expect(requested("/index.md")).toEqual(["/index.md"]);
  });

  it("keeps an escaped percent sign escaped", () => {
    expect(requested("/api/pkg/100%25.md")).toEqual(["/api/pkg/100%25.md"]);
  });

  it("spells an escape as the API page routes do", () => {
    // decodeURI turns "%21" into "!", and the API page's own route is
    // requested the same way.
    expect(requested("/api/pkg/a%21b.md")).toEqual(["/api/pkg/a!b.md"]);
    // "%24" would stay escaped and match the prerenderer's ignore list, so
    // it goes as "$", as apiPageRoutes sends it.
    expect(requested("/api/pkg/a%24b.md")).toEqual(["/api/pkg/a$b.md"]);
    // So do the other reserved characters a request path may hold, such as
    // the ":" of an index signature.
    expect(requested("/api/pkg/JsonObject/%5Bkey%3A%20string%5D.md")).toEqual([
      "/api/pkg/JsonObject/%5Bkey:%20string%5D.md",
    ]);
    expect(requested("/api/pkg/a%26b%40c.md")).toEqual(["/api/pkg/a&b@c.md"]);
  });

  it("announces nothing for an address no request can carry", () => {
    expect(prerenderRoute("/api/pkg/%5BSymbol%2Eiterator%5D.md")).toBeNull();
    expect(prerenderRoute("/api/pkg/a%7Eb.md")).toBeNull();
  });

  it("keeps a comma or a non-ASCII letter in one entry", () => {
    expect(requested("/a,b.md", "/c.md")).toEqual(["/a,b.md", "/c.md"]);
    expect(requested("/über.md")).toEqual(["/%C3%BCber.md"]);
  });
});

describe("showsPageActions", () => {
  it("follows the page, then the site", () => {
    expect(showsPageActions(site, {})).toBe(true);
    expect(showsPageActions(site, undefined)).toBe(true);
    expect(showsPageActions(site, { page_actions: false })).toBe(false);
    const off = markdownSettings({ DOCYARD_PAGE_ACTIONS: "0" });
    expect(showsPageActions(off, {})).toBe(false);
    expect(showsPageActions(off, { page_actions: true })).toBe(true);
  });

  it("keeps the row on an unlisted page and in a preview", () => {
    expect(showsPageActions(site, { unlisted: true })).toBe(true);
    expect(
      showsPageActions(markdownSettings({ DOCYARD_UNLISTED: "1" }), {}),
    ).toBe(true);
  });
});

describe("pageActions", () => {
  it("offers the Markdown actions and the link when the page has Markdown", () => {
    expect(pageActions("/guide.md")).toEqual([
      { kind: "copy-page", label: "Copy page", icon: "i-lucide-copy" },
      {
        kind: "view-markdown",
        label: "View as Markdown",
        icon: "i-lucide-file-text",
      },
      { kind: "copy-link", label: "Copy link", icon: "i-lucide-link" },
    ]);
  });

  it("offers only the link without Markdown", () => {
    expect(pageActions(null)).toEqual([
      { kind: "copy-link", label: "Copy link", icon: "i-lucide-link" },
    ]);
  });
});

describe("pageLinkAddress", () => {
  it("drops the fragment and keeps the query", () => {
    expect(pageLinkAddress("https://example.org/guide#setup")).toBe(
      "https://example.org/guide",
    );
    expect(pageLinkAddress("https://example.org/blog?tag=a#x")).toBe(
      "https://example.org/blog?tag=a",
    );
    expect(pageLinkAddress("https://example.org/guide")).toBe(
      "https://example.org/guide",
    );
  });
});

describe("apiPageMarkdown", () => {
  const shown = { path: "/api/pkg", meta: { markdown: false, x: 1 } };
  const own = (input: Partial<Parameters<typeof apiPageMarkdown>[0]>) =>
    apiPageMarkdown({
      pageKey: "/api/pkg/Queue",
      mounted: true,
      generated: true,
      contentPage: null,
      hiddenPage: null,
      ...input,
    });
  const address = (input: Parameters<typeof own>[0]) => {
    const source = own(input);
    return pageMarkdownAddress(site, catalog, source.path, source.pages);
  };

  it("announces a generated page at its canonical address", () => {
    expect(own({})).toEqual({
      path: "/api/pkg/Queue",
      frontmatter: undefined,
      pages: [],
    });
    expect(address({ pageKey: "/api/w/2.0/" })).toBe("/api/w/2.0.md");
  });

  it("announces nothing for a page that shows nothing", () => {
    expect(own({ generated: false }).path).toBeNull();
  });

  it("reads the hand-written page it shows, and its page actions", () => {
    const source = own({ pageKey: "/api/pkg", contentPage: shown });
    expect(source.pages).toEqual([
      {
        path: "/api/pkg",
        frontmatter: {
          path: "/api/pkg",
          markdown: false,
          x: 1,
          meta: shown.meta,
        },
      },
    ]);
    expect(source.frontmatter).toMatchObject({ markdown: false, x: 1 });
    expect(address({ pageKey: "/api/pkg", contentPage: shown })).toBeNull();
  });

  it("reads a hand-written page it does not show, for its Markdown only", () => {
    const hidden = { path: "/api/pkg/Queue", meta: { markdown: false } };
    const source = own({ hiddenPage: hidden });
    expect(source.frontmatter).toBeUndefined();
    expect(address({ hiddenPage: hidden })).toBeNull();
    expect(
      address({
        hiddenPage: { path: "/api/pkg/Queue", meta: { unlisted: true } },
      }),
    ).toBe("/api/pkg/Queue.md");
  });

  it("treats /api and a page naming no API as content pages", () => {
    const page = (path: string, meta: Record<string, unknown>) => ({
      pageKey: path,
      mounted: false,
      generated: false,
      contentPage: { path, meta },
    });
    expect(address(page("/api", {}))).toBe("/api.md");
    expect(address(page("/api/guide", { unlisted: true }))).toBeNull();
    expect(own(page("/api/guide", {})).path).toBe("/api/guide");
  });
});

describe("storedPageAt", () => {
  const rows = (...paths: string[]) => paths.map((path) => ({ path }));

  it("asks for the path as written and as decoded", () => {
    expect(contentPathsOf("/api/pkg/Queue")).toEqual(["/api/pkg/Queue"]);
    expect(contentPathsOf("/api/pkg/f%3Ag")).toEqual([
      "/api/pkg/f%3Ag",
      "/api/pkg/f:g",
    ]);
    expect(contentPathsOf("/api/pkg/%E0")).toEqual(["/api/pkg/%E0"]);
  });

  it("finds the page the Markdown server finds", () => {
    const index = (paths: string[]) =>
      new Map(
        paths.map((path) => [path, { path, title: "", frontmatter: {} }]),
      );
    for (const stored of [
      ["/api/pkg/f:g"],
      ["/api/pkg/f%3Ag"],
      ["/api/pkg/f:g", "/api/pkg/f%3Ag"],
      [],
    ]) {
      const server = markdownPages(site, catalog, index(stored)).page(
        "/api/pkg/f%3Ag",
      );
      expect(
        storedPageAt("/api/pkg/f%3Ag", rows(...stored))?.path,
        stored.join(" "),
      ).toBe(server?.path);
    }
  });
});
