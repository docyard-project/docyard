import { beforeEach, describe, expect, it, vi } from "vitest";
import { idSlug } from "../../app/utils/apiId";
import { indexApiFile } from "../../app/utils/apiView";
import { pythonLikeFile } from "../fixtures/apiFiles";

// What the middleware reads, set per test: the page a Markdown address
// serves, the error the content query or the page's context throws, and the
// error converting the page throws (or none).
const state = vi.hoisted(() => ({
  target: null as
    | { kind: "content"; path: string }
    | { kind: "api"; route: Record<string, unknown> }
    | null,
  // The API file an API page reads.
  apiIndex: null as unknown,
  // How many times an API page's view was built.
  views: 0,
  queryError: null as Error | null,
  contextError: null as Error | null,
  convertError: null as Error | null,
  // The error reading the site's page index throws, as loadMarkdownSite
  // rethrows it while prerendering.
  siteError: null as Error | null,
  // Whether the request comes from the prerenderer.
  prerendering: false,
  // The links to the family's LLM files the settings hold.
  familyLlms: [] as { label: string; url: string }[],
  // Whether the site lists its pages (llms.txt) or lists none.
  listsPages: true,
}));

vi.mock("#imports", () => ({
  useAppConfig: () => ({ docyard: { name: "Site", description: "" } }),
}));

vi.mock("../../modules/runtime/server/markdown/prerendering", () => ({
  prerendering: () => state.prerendering,
}));

vi.mock("../../app/utils/apiView", async (importOriginal) => {
  const real = await importOriginal<typeof import("../../app/utils/apiView")>();
  return {
    ...real,
    buildApiView: (...args: Parameters<typeof real.buildApiView>) => {
      state.views++;
      return real.buildApiView(...args);
    },
  };
});

vi.mock("../../nitro/markdown/page", () => ({
  pageToMarkdown: (page: { title: string }) => {
    if (state.convertError) throw state.convertError;
    return `# ${page.title}\n`;
  },
}));

vi.mock("../../modules/runtime/server/markdown/data", () => ({
  loadMarkdownSite: async () => {
    if (state.siteError) throw state.siteError;
    return {
      settings: { origin: "", preview: false },
      base: "/",
      pages: {
        markdownOf: () => state.target,
        page: (path: string) =>
          state.target?.kind === "content"
            ? { path, title: "Guide", frontmatter: {} }
            : undefined,
      },
      catalog: { apis: ["pkg"], versions: {}, sites: {} },
      manifest: { apis: [], sites: {} },
      versionSlugs: [],
      link: (href: string) => href,
    };
  },
  loadPage: async (_event: unknown, path: string) => {
    if (state.queryError) throw state.queryError;
    return { path, title: "Guide", body: { type: "minimark", value: [] } };
  },
  buildPageContext: async () => {
    if (state.contextError) throw state.contextError;
    return {};
  },
  loadApiIndex: async () => state.apiIndex,
  loadListedPages: async (_event: unknown, listing: { pages: unknown[] }) =>
    listing.pages,
  loadLlmsListing: async () => {
    if (state.siteError) throw state.siteError;
    return {
      site: {
        settings: { origin: "", familyLlms: state.familyLlms },
        base: "/",
        link: (href: string) => href,
      },
      pages: state.listsPages
        ? [
            { path: "/a", title: "A", body: { type: "minimark", value: [] } },
            {
              path: "/guide",
              title: "Guide",
              body: { type: "minimark", value: [] },
            },
          ]
        : [],
      apis: [],
    };
  },
}));

const { default: middleware } =
  await import("../../modules/runtime/server/markdown/middleware");
const { default: llmsFull } =
  await import("../../modules/runtime/server/markdown/llms-full-txt");
const { default: llmsTxt } =
  await import("../../modules/runtime/server/markdown/llms-txt");

// A stand-in for the h3 event of a GET request, recording the response's
// status and headers.
function request(url: string) {
  const headers: Record<string, string> = {};
  const res = {
    statusCode: 200,
    statusMessage: "",
    headersSent: false,
    setHeader: (name: string, value: string) => {
      headers[name.toLowerCase()] = value;
    },
    getHeader: (name: string) => headers[name.toLowerCase()],
  };
  const event = {
    method: "GET",
    path: url,
    node: { req: { url, headers: {} }, res },
    context: {},
  };
  return { event, res, headers };
}

const handle = (event: unknown) =>
  (middleware as unknown as (event: unknown) => Promise<unknown>)(event);

beforeEach(() => {
  state.target = null;
  state.queryError = null;
  state.contextError = null;
  state.convertError = null;
  state.siteError = null;
  state.prerendering = false;
  state.apiIndex = null;
  state.views = 0;
  state.familyLlms = [];
  state.listsPages = true;
  vi.spyOn(console, "error").mockImplementation(() => {});
  vi.spyOn(console, "warn").mockImplementation(() => {});
});

describe("Markdown middleware", () => {
  it("answers an address without a page with a plain-text 404", async () => {
    const { event, res, headers } = request("/missing.md");
    const body = await handle(event);
    expect(res.statusCode).toBe(404);
    expect(headers["content-type"]).toMatch(/^text\/plain/);
    expect(body).toBe("Not found: /missing.md\n");
  });

  // A server whose content cannot be read (a Cloudflare server without D1)
  // fails the query of the page itself.
  it("answers a plain-text 404 when the content query fails", async () => {
    state.target = { kind: "content", path: "/guide" };
    state.queryError = new Error("no such table: _content_content");
    const { event, res, headers } = request("/guide.md");
    const body = await handle(event);
    expect(res.statusCode).toBe(404);
    expect(headers["content-type"]).toMatch(/^text\/plain/);
    expect(body).toBe("Not found: /guide.md\n");
  });

  it("answers a plain-text 404 when the page's context cannot be read", async () => {
    state.target = { kind: "content", path: "/guide" };
    state.contextError = new Error("no such table: _content_content");
    const { event, res, headers } = request("/guide.md");
    const body = await handle(event);
    expect(res.statusCode).toBe(404);
    expect(headers["content-type"]).toMatch(/^text\/plain/);
    expect(body).toBe("Not found: /guide.md\n");
  });

  // A cause such as a missing database fails every request alike, so the
  // log names it once for each kind of read, not once per request.
  it("warns once for each kind of failed read", async () => {
    vi.resetModules();
    const { default: fresh } =
      await import("../../modules/runtime/server/markdown/middleware");
    const call = (event: unknown) =>
      (fresh as unknown as (event: unknown) => Promise<unknown>)(event);
    const warn = vi.mocked(console.warn);
    warn.mockClear();
    state.target = { kind: "content", path: "/guide" };
    state.queryError = new Error("no such table: _content_content");
    await call(request("/guide.md").event);
    await call(request("/guide.md").event);
    expect(warn).toHaveBeenCalledTimes(1);
    expect(String(warn.mock.calls[0]![0])).toContain("the page /guide");
    state.queryError = null;
    state.contextError = new Error("no such table: _content_content");
    await call(request("/guide.md").event);
    await call(request("/guide.md").event);
    expect(warn).toHaveBeenCalledTimes(2);
    expect(String(warn.mock.calls[1]![0])).toContain(
      "the context of the page /guide",
    );
  });

  it("answers a page's Markdown", async () => {
    state.target = { kind: "content", path: "/guide" };
    const { event, res, headers } = request("/guide.md");
    const body = await handle(event);
    expect(res.statusCode).toBe(200);
    expect(headers["content-type"]).toMatch(/^text\/markdown/);
    expect(body).toBe("# Guide\n");
  });

  // Only reading the site's data is caught: a page that cannot be converted
  // is a server error, not a missing page, which a server answers as it
  // answers any other.
  it("lets a failing conversion through on a server", async () => {
    state.target = { kind: "content", path: "/guide" };
    state.convertError = new Error("unexpected node");
    const { event } = request("/guide.md");
    await expect(handle(event)).rejects.toThrow("unexpected node");
  });

  // The prerenderer reads the cause from the answer, and the build fails
  // naming the page and the cause (see modules/markdown.ts).
  it("answers a failing conversion with its cause while prerendering", async () => {
    state.prerendering = true;
    state.target = { kind: "content", path: "/guide" };
    state.convertError = new Error("unexpected node");
    const { event, res, headers } = request("/guide.md");
    const body = await handle(event);
    expect(res.statusCode).toBe(500);
    expect(headers["content-type"]).toMatch(/^text\/plain/);
    expect(body).toBe(
      "the Markdown of /guide cannot be written: unexpected node\n",
    );
  });

  it("answers a failing page of llms-full.txt with its cause while prerendering", async () => {
    state.prerendering = true;
    state.convertError = new Error("unexpected node");
    const { event, res } = request("/llms-full.txt");
    const body = await (llmsFull as unknown as (e: unknown) => unknown)(event);
    expect(res.statusCode).toBe(500);
    expect(body).toBe(
      "the Markdown of /a cannot be written: unexpected node\n",
    );
  });

  // While prerendering, a page whose Markdown the site announces must not
  // answer 404 because its data could not be read: the build would pass with
  // alternate links that lead nowhere.
  it("answers a failing content query with its cause while prerendering", async () => {
    state.prerendering = true;
    state.target = { kind: "content", path: "/guide" };
    state.queryError = new Error("no such table: _content_content");
    const { event, res, headers } = request("/guide.md");
    const body = await handle(event);
    expect(res.statusCode).toBe(500);
    expect(headers["content-type"]).toMatch(/^text\/plain/);
    expect(body).toBe(
      "the Markdown of /guide cannot be written: no such table: _content_content\n",
    );
  });

  it("answers a failing context, such as its cross-references, with its cause while prerendering", async () => {
    state.prerendering = true;
    state.target = { kind: "content", path: "/guide" };
    state.contextError = new Error("cross-references cannot be collected");
    const { event, res } = request("/guide.md");
    const body = await handle(event);
    expect(res.statusCode).toBe(500);
    expect(body).toBe(
      "the Markdown of /guide cannot be written: cross-references cannot be collected\n",
    );
  });

  it("answers a failing page index with its cause while prerendering", async () => {
    state.prerendering = true;
    state.siteError = new Error("no such table: _content_content");
    const { event, res } = request("/guide.md");
    const body = await handle(event);
    expect(res.statusCode).toBe(500);
    expect(body).toBe(
      "the Markdown of /guide cannot be written: no such table: _content_content\n",
    );
    for (const [name, handler] of [
      ["/llms.txt", llmsTxt],
      ["/llms-full.txt", llmsFull],
    ] as const) {
      const { event, res } = request(name);
      const body = await (handler as unknown as (e: unknown) => unknown)(event);
      expect(res.statusCode, name).toBe(500);
      expect(body, name).toBe(
        `the Markdown of ${name} cannot be written: no such table: _content_content\n`,
      );
    }
  });

  it("links the family's LLM files in llms.txt", async () => {
    const answer = async () => {
      const { event } = request("/llms.txt");
      return (await (llmsTxt as unknown as (e: unknown) => unknown)(
        event,
      )) as string;
    };
    expect(await answer()).not.toContain("## Family sites");
    state.familyLlms = [
      { label: "Laco", url: "https://docs.khws.io/laco/llms.txt" },
    ];
    expect(await answer()).toContain(
      "## Family sites\n\n- [Laco](https://docs.khws.io/laco/llms.txt)\n",
    );
  });

  // The links to the members are a section of llms.txt, not a reason for
  // the file: a root that lists no page and no API answers 404 for it.
  it("answers 404 for the llms.txt of a family root that lists nothing", async () => {
    state.listsPages = false;
    state.familyLlms = [
      { label: "Laco", url: "https://docs.khws.io/laco/llms.txt" },
    ];
    const { event, res } = request("/llms.txt");
    const body = await (llmsTxt as unknown as (e: unknown) => unknown)(event);
    expect(res.statusCode).toBe(404);
    expect(body).toBe("Not found: /llms.txt\n");
  });

  it("lets a failing page of llms-full.txt through on a server", async () => {
    state.convertError = new Error("unexpected node");
    const { event } = request("/llms-full.txt");
    await expect(
      (llmsFull as unknown as (e: unknown) => Promise<unknown>)(event),
    ).rejects.toThrow("unexpected node");
  });

  // The view the page is written from is built once per request.
  it("builds an API page's view once", async () => {
    state.apiIndex = indexApiFile(pythonLikeFile());
    const slug = idSlug("pkg.Queue");
    state.target = {
      kind: "api",
      route: {
        mount: { name: "pkg", version: null, site: null },
        slug,
        canonical: true,
        path: `/api/pkg/${slug.join("/")}`,
      },
    };
    const { event, res } = request(`/api/pkg/${slug.join("/")}.md`);
    const body = await handle(event);
    expect(res.statusCode).toBe(200);
    expect(String(body)).toMatch(/^# .*Queue/);
    expect(state.views).toBe(1);
  });

  it("passes a request that is no Markdown address through", async () => {
    const { event } = request("/guide");
    expect(await handle(event)).toBeUndefined();
  });
});
