import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

// What the Markdown server reads, set per test: the content pages a query
// returns, and the public files the server's own fetch answers.
const state = vi.hoisted(() => ({
  rows: [] as Record<string, unknown>[],
  queries: [] as string[],
  // The error the content query throws, or none.
  queryError: null as Error | null,
  // Whether the request comes from the prerenderer.
  prerendering: false,
  // BibTeX text the parser rejects.
  malformed: "@book{unterminated",
  // The app config's docyard.family, or null on a site without a family.
  family: null as { sites: Record<string, string>[] } | null,
}));

vi.mock("../../modules/runtime/server/markdown/prerendering", () => ({
  prerendering: () => state.prerendering,
}));
vi.mock("../../app/utils/bibtex", async (importOriginal) => {
  const real = await importOriginal<typeof import("../../app/utils/bibtex")>();
  return {
    ...real,
    parseBibTeX: (text: string) => {
      if (text === state.malformed) throw new Error("unterminated entry");
      return real.parseBibTeX(text);
    },
  };
});

vi.mock("#imports", () => ({
  useAppConfig: () => ({
    docyard: { name: "Site", versions: [], family: state.family },
  }),
}));
vi.mock("nitropack/runtime", () => ({
  useRuntimeConfig: () => ({
    app: { baseURL: "/docs/" },
    public: {
      docyardMarkdown: {
        pages: true,
        llms: true,
        pageActions: true,
        preview: false,
        origin: "",
      },
    },
  }),
}));
vi.mock("@nuxt/content/nitro", () => ({
  queryCollection: () => {
    const query = {
      columns: [] as string[],
      select(...columns: string[]) {
        query.columns = columns;
        return query;
      },
      path() {
        return query;
      },
      async all() {
        if (state.queryError) throw state.queryError;
        state.queries.push(query.columns.join(",") || "*");
        return state.rows;
      },
      async first() {
        return state.rows[0] ?? null;
      },
    };
    return query;
  },
  queryCollectionNavigation: async () => [],
}));
// An unversioned API pkg and a versioned API w, whose latest version is 2.0.
vi.mock("#docyard/api-manifest.mjs", () => ({
  default: {
    apis: [
      { name: "pkg", title: "pkg", versions: null },
      {
        name: "w",
        title: "Widgets",
        versions: {
          latest: "2.0",
          versions: [{ slug: "2.0", version: "2.0.1", unreleased: false }],
        },
      },
    ],
    sites: {},
  },
}));

// The module keeps what it reads for the life of the process, so each test
// reads it afresh.
type Data = typeof import("../../modules/runtime/server/markdown/data");
let data: Data;

const BIB =
  "@book{knuth1984, author = {Donald E. Knuth}, title = {The TeXbook}, year = {1984}}\n";

// A request whose Host header names another site.
function forgedRequest() {
  return {
    method: "GET",
    path: "/guide.md",
    node: {
      req: { url: "/guide.md", headers: { host: "attacker.example" } },
      res: {},
    },
    context: {},
  } as never;
}

let cwd: string;
let fetched: string[];

beforeEach(async () => {
  vi.resetModules();
  data = await import("../../modules/runtime/server/markdown/data");
  state.rows = [];
  state.queries = [];
  state.queryError = null;
  state.prerendering = false;
  state.family = null;
  fetched = [];
  // A working directory without public/, as `docyard preview` runs a server.
  cwd = mkdtempSync(join(tmpdir(), "docyard-data-"));
  vi.spyOn(process, "cwd").mockReturnValue(cwd);
  vi.spyOn(console, "error").mockImplementation(() => {});
  vi.spyOn(console, "warn").mockImplementation(() => {});
  // The network: a fetch of an address on another host.
  vi.stubGlobal(
    "fetch",
    vi.fn(async (input: unknown) => {
      fetched.push(String(input));
      throw new Error("no network in tests");
    }),
  );
});
afterEach(() => {
  vi.unstubAllGlobals();
  vi.restoreAllMocks();
  rmSync(cwd, { recursive: true, force: true });
});

// Nitro's $fetch: a path is answered in the process (the site's own static
// files), an address with an origin goes to the network.
function serveFiles(files: Record<string, string | Error>) {
  vi.stubGlobal(
    "$fetch",
    vi.fn(async (path: string, options: { baseURL?: string } = {}) => {
      const base = options.baseURL ?? "";
      const url = /^[a-z]+:\/\//i.test(base)
        ? new URL(path.replace(/^\//, ""), base.replace(/\/?$/, "/")).href
        : `${base.replace(/\/$/, "")}${path}`;
      fetched.push(url);
      if (!url.startsWith("/")) throw new Error(`network: ${url}`);
      const body = files[url];
      if (body === undefined) throw new Error(`404 ${url}`);
      if (body instanceof Error) throw body;
      return body;
    }),
  );
}

describe("the context a page is converted in", () => {
  const context = async () => {
    const event = forgedRequest();
    const site = await data.loadMarkdownSite(event);
    return data.buildPageContext(event, site, { path: "/x", body: undefined });
  };

  it("holds the sites of the family, in the app config's order", async () => {
    state.family = {
      sites: [
        { label: "Laco", to: "https://docs.khws.io/laco/", description: "D" },
        { label: "Expath", to: "https://docs.khws.io/expath/" },
      ],
    };
    expect((await context()).familySites).toEqual(state.family.sites);
  });

  // The app config of a member at /docs/: its root's members, this site
  // among them. The cards on a member list the whole family, as on the root.
  it("holds every member on a member's page, the member's own site too", async () => {
    state.family = {
      sites: [
        { label: "Docs", to: "https://example.org/docs/", description: "D" },
        { label: "Other", to: "https://example.org/other" },
      ],
    };
    expect((await context()).familySites).toEqual([
      { label: "Docs", to: "https://example.org/docs/", description: "D" },
      { label: "Other", to: "https://example.org/other" },
    ]);
  });

  it("holds no site without a family", async () => {
    expect((await context()).familySites).toEqual([]);
  });
});

describe("the Markdown server's public files", () => {
  it("never fetches from the origin a request's Host header names", async () => {
    serveFiles({ "/docs/references.bib": BIB });
    const entries = await data.loadBibliography(forgedRequest(), "/forged.bib");
    expect(fetched.some((url) => url.includes("attacker.example"))).toBe(false);
    expect(entries).toBeNull();
    const kept = await data.loadBibliography(
      forgedRequest(),
      "/references.bib",
    );
    expect(kept?.map((e) => e.title)).toEqual(["The TeXbook"]);
    expect(fetched).toContain("/docs/references.bib");
  });

  it("reads a bibliography again after a failed read", async () => {
    const files: Record<string, string | Error> = {
      "/docs/flaky.bib": new Error("unavailable"),
    };
    serveFiles(files);
    expect(await data.loadBibliography(forgedRequest(), "/flaky.bib")).toBe(
      null,
    );
    files["/docs/flaky.bib"] = BIB;
    const entries = await data.loadBibliography(forgedRequest(), "/flaky.bib");
    expect(entries?.map((e) => e.title)).toEqual(["The TeXbook"]);
  });

  // A file that was read but cannot be parsed stays so: it is read, parsed,
  // and reported once, not on every request.
  it("keeps a bibliography that cannot be parsed", async () => {
    serveFiles({ "/docs/broken.bib": state.malformed });
    const error = vi.mocked(console.error);
    expect(await data.loadBibliography(forgedRequest(), "/broken.bib")).toBe(
      null,
    );
    expect(await data.loadBibliography(forgedRequest(), "/broken.bib")).toBe(
      null,
    );
    expect(fetched.filter((url) => url === "/docs/broken.bib")).toHaveLength(1);
    expect(error).toHaveBeenCalledTimes(1);
  });

  // A server outside development and prerendering has its public files in
  // its own output; a public folder in its working directory is not read.
  it("reads no public folder in the working directory on a server", async () => {
    mkdirSync(join(cwd, "public"));
    writeFileSync(join(cwd, "public", "references.bib"), "@misc{stale}\n");
    serveFiles({ "/docs/references.bib": BIB });
    const entries = await data.loadBibliography(
      forgedRequest(),
      "/references.bib",
    );
    expect(entries?.map((e) => e.title)).toEqual(["The TeXbook"]);
  });

  it("reads the public folder in the working directory while prerendering", async () => {
    state.prerendering = true;
    mkdirSync(join(cwd, "public"));
    writeFileSync(join(cwd, "public", "references.bib"), BIB);
    serveFiles({});
    const entries = await data.loadBibliography(
      forgedRequest(),
      "/references.bib",
    );
    expect(entries?.map((e) => e.title)).toEqual(["The TeXbook"]);
    expect(fetched).toEqual([]);
  });
});

describe("the LLM files' pages", () => {
  const event = () => forgedRequest();
  const rows = () => [
    {
      path: "/b",
      stem: "2.b",
      title: "B",
      description: "Bee",
      meta: {},
      body: { value: [["p", {}, "B body"]] },
    },
    {
      path: "/a",
      stem: "1.a",
      title: "A",
      description: "Ay",
      seo: { description: "Ay for search" },
      meta: {},
      body: { value: [["p", {}, "A body"]] },
    },
    {
      path: "/off",
      stem: "0.off",
      title: "Off",
      meta: { llms: false },
      body: { value: [] },
    },
  ];

  // llms.txt and an LLM file that lists nothing read no page's body.
  it("lists the pages from the page index, without their bodies", async () => {
    state.rows = rows();
    const listing = await data.loadLlmsListing(event());
    expect(listing.pages.map((page) => page.path)).toEqual(["/a", "/b"]);
    expect(listing.pages[0]).toMatchObject({
      title: "A",
      description: "Ay",
      seo: { description: "Ay for search" },
    });
    expect(state.queries.every((columns) => columns !== "*")).toBe(true);
  });

  it("reads no body when no page is listed", async () => {
    state.rows = [rows()[2]!];
    const listing = await data.loadLlmsListing(event());
    expect(listing.pages).toEqual([]);
    expect(state.queries.every((columns) => columns !== "*")).toBe(true);
  });

  it("reads the bodies of the listed pages for llms-full.txt, in their order", async () => {
    state.rows = rows();
    const listing = await data.loadLlmsListing(event());
    const pages = await data.loadListedPages(event(), listing);
    expect(pages.map((page) => page.path)).toEqual(["/a", "/b"]);
    expect(pages[0]!.body?.value).toEqual([["p", {}, "A body"]]);
  });
});

describe("a failing content query", () => {
  // A server without its content (a Cloudflare server without D1) serves
  // the API pages' Markdown and none of the content pages'.
  it("leaves the content pages without Markdown on a server", async () => {
    state.queryError = new Error("no such table: _content_content");
    const site = await data.loadMarkdownSite(forgedRequest());
    expect(site.index.size).toBe(0);
    const listing = await data.loadLlmsListing(forgedRequest());
    expect(
      await data.loadListedPages(forgedRequest(), {
        ...listing,
        pages: [{ path: "/a", title: "A" }],
      } as never),
    ).toEqual([]);
  });

  // While prerendering, the build must fail rather than write a site whose
  // pages announce Markdown that answers 404.
  it("rejects while prerendering", async () => {
    state.prerendering = true;
    state.queryError = new Error("no such table: _content_content");
    await expect(data.loadMarkdownSite(forgedRequest())).rejects.toThrow(
      "no such table",
    );
    await expect(
      data.loadListedPages(forgedRequest(), {
        pages: [{ path: "/a", title: "A" }],
      } as never),
    ).rejects.toThrow("no such table");
  });
});

describe("the Markdown site", () => {
  // Every page's Markdown shares it, and it depends only on the page index,
  // which does not change while the process runs.
  it("is built once for the page index", async () => {
    state.rows = [{ path: "/blog/post", title: "Post", meta: {} }];
    const first = await data.loadMarkdownSite(forgedRequest());
    const second = await data.loadMarkdownSite(forgedRequest());
    expect(second).toBe(first);
    expect(first.pages.listings.blog).toBe(true);
  });
});

describe("the links of a page's Markdown", () => {
  // Only the cards of an API page have ids starting with "m-", which its
  // Markdown lacks; a heading such as "M-estimators" keeps its fragment.
  it("keeps a content heading's fragment that starts with m-", async () => {
    state.rows = [{ path: "/guide", title: "Guide", meta: {} }];
    const site = await data.loadMarkdownSite(forgedRequest());
    expect(site.link("/guide#m-estimators")).toBe(
      "/docs/guide.md#m-estimators",
    );
    expect(site.link("/api/pkg/Queue#m-put")).toBe("/docs/api/pkg/Queue.md");
  });

  // A versioned API's own path redirects to its latest version's index,
  // whose Markdown a link leads to.
  it("leads a link to a versioned API's own path to its latest version's Markdown", async () => {
    const site = await data.loadMarkdownSite(forgedRequest());
    expect(site.link("/api/w")).toBe("/docs/api/w/2.0.md");
    expect(site.link("/api/w/")).toBe("/docs/api/w/2.0.md");
    expect(site.link("/api/w#m-x")).toBe("/docs/api/w/2.0.md");
    expect(site.link("/api/w/2.0/")).toBe("/docs/api/w/2.0.md");
  });
});
