import { describe, expect, it } from "vitest";
import { apiCatalog, type ApiManifest } from "../../app/utils/apiFile";
import { parseApiRoute } from "../../app/utils/apiRoute";
import { markdownSettings } from "./settings";
import {
  apiMarkdownRedirect,
  apiMarkdownRoute,
  archivedPage,
  landingFirstPath,
  markdownPages,
  markdownTarget,
  type PageIndexEntry,
} from "./route";

// An unversioned API pkg, a versioned API w (latest 2.0), and the past site
// version v1, which has pkg too.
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
  sites: { v1: [{ name: "pkg", title: "pkg" }] },
};
const catalog = apiCatalog(manifest);

describe("markdownTarget", () => {
  it("finds a content page", () => {
    expect(markdownTarget("/guide.md", catalog)).toEqual({
      kind: "content",
      path: "/guide",
    });
    expect(markdownTarget("/index.md", catalog)).toEqual({
      kind: "content",
      path: "/",
    });
    expect(markdownTarget("/v1/references.md", catalog)).toEqual({
      kind: "content",
      path: "/v1/references",
    });
  });

  it("finds the listings", () => {
    expect(markdownTarget("/blog.md", catalog)).toEqual({ kind: "blog" });
    expect(markdownTarget("/papers.md", catalog)).toEqual({ kind: "papers" });
    expect(markdownTarget("/blog/post.md", catalog)).toEqual({
      kind: "content",
      path: "/blog/post",
    });
  });

  it("finds API pages", () => {
    const root = markdownTarget("/api/pkg.md", catalog);
    expect(root?.kind).toBe("api");
    if (root?.kind === "api") expect(root.route.slug).toEqual([]);

    const escaped = markdownTarget("/api/pkg/f%3Ag.md", catalog);
    expect(escaped?.kind).toBe("api");
    if (escaped?.kind === "api") {
      expect(escaped.route.slug).toEqual(
        parseApiRoute("/api/pkg/f%3Ag", catalog)!.slug,
      );
      expect(escaped.route.slug).toEqual(["f%3Ag"]);
    }

    const version = markdownTarget("/api/w/2.0.md", catalog);
    expect(version?.kind).toBe("api");
    if (version?.kind === "api") {
      expect(version.route.mount?.version).toBe("2.0");
    }

    // The redirect root; the middleware answers 404 because it is not the
    // Markdown address of any page (see apiMarkdownRoute).
    expect(markdownTarget("/api/w.md", catalog)?.kind).toBe("api");

    const site = markdownTarget("/v1/api/pkg.md", catalog);
    expect(site?.kind).toBe("api");
    if (site?.kind === "api") expect(site.route.mount?.site).toBe("v1");
  });

  it("finds the hand-written pages below /api", () => {
    expect(markdownTarget("/api.md", catalog)).toEqual({
      kind: "content",
      path: "/api",
    });
    expect(markdownTarget("/api/guide.md", catalog)).toEqual({
      kind: "content",
      path: "/api/guide",
    });
  });

  it("ignores other paths", () => {
    expect(markdownTarget("/guide", catalog)).toBeNull();
    expect(markdownTarget("/docyard/pkg.docs.json", catalog)).toBeNull();
    expect(markdownTarget("/docs/.md", catalog)).toBeNull();
  });
});

describe("apiMarkdownRoute", () => {
  it("accepts a versioned API's index", () => {
    expect(apiMarkdownRoute("/api/w/2.0", catalog)?.path).toBe("/api/w/2.0/");
    expect(apiMarkdownRoute("/api/w/1.0", catalog)?.path).toBe("/api/w/1.0/");
  });

  it("rejects a versioned API's own path, which redirects", () => {
    expect(apiMarkdownRoute("/api/w", catalog)).toBeNull();
  });

  it("rejects a version the API does not have, which redirects", () => {
    expect(apiMarkdownRoute("/api/w/9.9", catalog)).toBeNull();
    expect(apiMarkdownRoute("/api/w/9.9/Gadget", catalog)).toBeNull();
  });

  it("accepts an unversioned API's index and its items", () => {
    expect(apiMarkdownRoute("/api/pkg", catalog)?.path).toBe("/api/pkg");
    expect(apiMarkdownRoute("/api/pkg/Queue/put", catalog)?.slug).toEqual([
      "Queue",
      "put",
    ]);
    expect(apiMarkdownRoute("/v1/api/pkg/Queue", catalog)?.path).toBe(
      "/v1/api/pkg/Queue",
    );
  });

  it("accepts a page named index, whose address ends in a slash", () => {
    expect(apiMarkdownRoute("/api/pkg/index", catalog)?.path).toBe(
      "/api/pkg/index/",
    );
  });

  it("accepts a page's address with its trailing slash", () => {
    expect(apiMarkdownRoute("/api/w/2.0/", catalog)?.path).toBe("/api/w/2.0/");
    expect(apiMarkdownRoute("/api/pkg/index/", catalog)?.path).toBe(
      "/api/pkg/index/",
    );
    expect(apiMarkdownRoute("/api/w/", catalog)).toBeNull();
  });

  it("accepts any spelling of an escape", () => {
    expect(apiMarkdownRoute("/api/pkg/f%3ag", catalog)?.slug).toEqual([
      "f%3Ag",
    ]);
    expect(apiMarkdownRoute("/api/pkg/total$", catalog)).not.toBeNull();
    expect(apiMarkdownRoute("/api/pkg/total%24", catalog)).not.toBeNull();
  });

  it("rejects the dotted form of an item", () => {
    expect(apiMarkdownRoute("/api/pkg/Queue.put", catalog)).toBeNull();
  });

  it("is null outside the API pages", () => {
    expect(apiMarkdownRoute("/api", catalog)).toBeNull();
    expect(apiMarkdownRoute("/api/guide", catalog)).toBeNull();
    expect(apiMarkdownRoute("/guide", catalog)).toBeNull();
  });
});

function index(
  entries: Record<string, Record<string, unknown>>,
): Map<string, PageIndexEntry> {
  return new Map(
    Object.entries(entries).map(([path, frontmatter]) => [
      path,
      { path, title: path, frontmatter },
    ]),
  );
}

describe("markdownPages", () => {
  const settings = markdownSettings({});

  it("gives a content page Markdown unless it opts out", () => {
    const pages = markdownPages(
      settings,
      catalog,
      index({
        "/": {},
        "/guide": {},
        "/off": { markdown: false },
        "/hidden": { unlisted: true },
        "/hidden-on": { unlisted: true, markdown: true },
      }),
    );
    expect(pages.hasMarkdown("/")).toBe(true);
    expect(pages.hasMarkdown("/guide")).toBe(true);
    expect(pages.hasMarkdown("/off")).toBe(false);
    expect(pages.hasMarkdown("/hidden")).toBe(false);
    expect(pages.hasMarkdown("/hidden-on")).toBe(false);
    expect(pages.hasMarkdown("/missing")).toBe(false);
  });

  it("follows the site's setting", () => {
    const pages = markdownPages(
      markdownSettings({ DOCYARD_MARKDOWN_PAGES: "0" }),
      catalog,
      index({ "/guide": {}, "/on": { markdown: true } }),
    );
    expect(pages.hasMarkdown("/guide")).toBe(false);
    expect(pages.hasMarkdown("/on")).toBe(true);
    expect(pages.hasMarkdown("/api/pkg")).toBe(false);
  });

  it("publishes nothing in a preview", () => {
    const pages = markdownPages(
      markdownSettings({ DOCYARD_UNLISTED: "1" }),
      catalog,
      index({ "/on": { markdown: true }, "/blog/post": {} }),
    );
    expect(pages.hasMarkdown("/on")).toBe(false);
    expect(pages.hasMarkdown("/blog")).toBe(false);
    expect(pages.hasMarkdown("/api/pkg")).toBe(false);
  });

  it("gives a listing Markdown when it lists a page", () => {
    const pages = markdownPages(settings, catalog, index({ "/blog/post": {} }));
    expect(pages.hasMarkdown("/blog")).toBe(true);
    expect(pages.hasMarkdown("/papers")).toBe(false);
    expect(pages.listings).toEqual({ blog: true, papers: false });
  });

  it("gives the API pages Markdown at their Markdown addresses", () => {
    const pages = markdownPages(settings, catalog, index({}));
    expect(pages.hasMarkdown("/api/pkg")).toBe(true);
    expect(pages.hasMarkdown("/api/pkg/Queue")).toBe(true);
    expect(pages.hasMarkdown("/api/pkg/index")).toBe(true);
    expect(pages.hasMarkdown("/api/w/2.0")).toBe(true);
    expect(pages.hasMarkdown("/api/w")).toBe(false);
    expect(pages.hasMarkdown("/api/w/9.9")).toBe(false);
    // An announcement passes the page's address, slash included.
    expect(pages.hasMarkdown("/api/w/2.0/")).toBe(true);
    expect(pages.hasMarkdown("/api/pkg/index/")).toBe(true);
    expect(pages.markdownOf("/api/w/2.0/")).toEqual({
      kind: "api",
      route: apiMarkdownRoute("/api/w/2.0", catalog),
    });
    expect(pages.hasMarkdown("/api/pkg/Queue.put")).toBe(false);
    expect(pages.hasMarkdown("/api")).toBe(false);
  });

  it("lets a hand-written API page opt out through markdown alone", () => {
    const pages = markdownPages(
      settings,
      catalog,
      index({
        "/api": { unlisted: true },
        "/api/pkg": { markdown: false },
        "/api/w/2.0": { unlisted: true },
      }),
    );
    expect(pages.hasMarkdown("/api/pkg")).toBe(false);
    expect(pages.hasMarkdown("/api/pkg/Queue")).toBe(true);
    // The API page ignores a hand-written page's `unlisted`, as its HTML and
    // the sitemap do; /api itself is a content page.
    expect(pages.hasMarkdown("/api/w/2.0")).toBe(true);
    expect(pages.hasMarkdown("/api")).toBe(false);
  });

  it("lets a hand-written page at an API item's address opt out", () => {
    // The page shows there when the API's file cannot be read; its
    // `markdown: false` turns off the address either way, as the
    // middleware does.
    const pages = markdownPages(
      settings,
      catalog,
      index({ "/api/pkg/Queue": { markdown: false } }),
    );
    expect(pages.hasMarkdown("/api/pkg/Queue")).toBe(false);
    expect(pages.hasMarkdown("/api/pkg/Other")).toBe(true);
  });

  it("finds a page by its escaped address", () => {
    const pages = markdownPages(settings, catalog, index({ "/über": {} }));
    expect(pages.hasMarkdown("/%C3%BCber")).toBe(true);
    expect(pages.page("/%C3%BCber")?.path).toBe("/über");
  });

  it("knows the pages whose name has a dot", () => {
    const pages = markdownPages(
      settings,
      catalog,
      index({ "/releases/v1.2": {} }),
    );
    expect(pages.isPage("/releases/v1.2")).toBe(true);
    expect(pages.isPage("/api/w/2.0")).toBe(true);
    expect(pages.isPage("/files/a.pdf")).toBe(false);
  });

  it("names the page a Markdown address serves", () => {
    const pages = markdownPages(settings, catalog, index({ "/guide": {} }));
    expect(pages.markdownOf("/guide")).toEqual({
      kind: "content",
      path: "/guide",
    });
    const version = pages.markdownOf("/api/w/2.0");
    expect(version?.kind === "api" && version.route.path).toBe("/api/w/2.0/");
    expect(pages.markdownOf("/api/w")).toBeNull();
    expect(pages.markdownOf("/nope")).toBeNull();
  });
});

describe("markdownLink", () => {
  const settings = markdownSettings({});
  const pages = markdownPages(
    settings,
    catalog,
    index({ "/guide": {}, "/off": { markdown: false } }),
  );

  it("names a page with Markdown itself", () => {
    expect(pages.markdownLink("/guide")).toEqual({
      path: "/guide",
      api: false,
    });
    expect(pages.markdownLink("/guide/")).toEqual({
      path: "/guide",
      api: false,
    });
    expect(pages.markdownLink("/api/pkg")).toEqual({
      path: "/api/pkg",
      api: true,
    });
    expect(pages.markdownLink("/api/w/2.0/")).toEqual({
      path: "/api/w/2.0",
      api: true,
    });
  });

  it("names the page an API path redirects to", () => {
    expect(pages.markdownLink("/api/w")).toEqual({
      path: "/api/w/2.0",
      api: true,
    });
    expect(pages.markdownLink("/api/w/9.9")).toEqual({
      path: "/api/w/2.0",
      api: true,
    });
  });

  it("names nothing for a page without Markdown", () => {
    expect(pages.markdownLink("/off")).toBeNull();
    expect(pages.markdownLink("/missing")).toBeNull();
    const off = markdownPages(
      markdownSettings({ DOCYARD_MARKDOWN_PAGES: "0" }),
      catalog,
      index({}),
    );
    expect(off.markdownLink("/api/w")).toBeNull();
  });
});

describe("archivedPage", () => {
  const slugs = ["v1"];

  it("is null on the current site version", () => {
    expect(archivedPage("/guide", slugs, manifest)).toBeNull();
    expect(archivedPage("/", slugs, manifest)).toBeNull();
    expect(archivedPage("/v1x/guide", slugs, manifest)).toBeNull();
  });

  it("leads a past version's page to the same page of the current one", () => {
    expect(archivedPage("/v1/guide", slugs, manifest)).toEqual({
      slug: "v1",
      latestPath: "/guide",
    });
    expect(archivedPage("/v1", slugs, manifest)).toEqual({
      slug: "v1",
      latestPath: "/",
    });
  });

  it("leads a past version's API page to the API's index", () => {
    expect(archivedPage("/v1/api/pkg/Queue", slugs, manifest)).toEqual({
      slug: "v1",
      latestPath: "/api/pkg",
    });
  });
});

describe("landingFirstPath", () => {
  it("takes the first page of the navigation without the landing page", () => {
    expect(
      landingFirstPath(
        [{ path: "/" }, { path: "/guide" }, { path: "/more" }],
        manifest,
        [],
      ),
    ).toBe("/guide");
  });

  it("leaves out the past site versions", () => {
    expect(
      landingFirstPath([{ path: "/v1" }, { path: "/guide" }], manifest, ["v1"]),
    ).toBe("/guide");
  });

  it("leads a site with only APIs to its first API", () => {
    expect(landingFirstPath([{ path: "/" }], manifest, [])).toBe("/api/pkg");
  });

  it("leads an /api group without a page to the first API below it", () => {
    expect(
      landingFirstPath(
        [{ path: "/api", page: false, children: [] }, { path: "/guide" }],
        manifest,
        [],
      ),
    ).toBe("/api/pkg");
  });

  it("is null for a site with nothing to read", () => {
    expect(landingFirstPath([], { apis: [], sites: {} }, [])).toBeNull();
  });
});

// No build has the page of an API item that no route can reach (see
// apiRedirect); its Markdown address leads to the Markdown of the page that
// links to the item lead to.
describe("apiMarkdownRedirect", () => {
  it("leads an item without a page to its parent's Markdown", () => {
    expect(apiMarkdownRedirect("/api/pkg/Queue/a%2Eb", catalog)).toBe(
      "/api/pkg/Queue.md",
    );
    expect(apiMarkdownRedirect("/api/pkg/a%7Eb/c", catalog)).toBe(
      "/api/pkg.md",
    );
    expect(apiMarkdownRedirect("/api/w/2.0/a%2Fb", catalog)).toBe(
      "/api/w/2.0.md",
    );
    expect(apiMarkdownRoute("/api/pkg/Queue/a%2Eb", catalog)).toBeNull();
  });

  it("leaves every other address to the Markdown middleware", () => {
    expect(apiMarkdownRedirect("/api/pkg/Queue", catalog)).toBeNull();
    expect(apiMarkdownRedirect("/api/pkg/a%3Ab", catalog)).toBeNull();
    expect(apiMarkdownRedirect("/api/w", catalog)).toBeNull();
    expect(apiMarkdownRedirect("/guide", catalog)).toBeNull();
  });
});
