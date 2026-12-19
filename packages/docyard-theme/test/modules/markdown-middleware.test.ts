import { beforeEach, describe, expect, it, vi } from "vitest";

// What the middleware reads, set per test: the page a Markdown address
// serves, and the error the content query throws (or none).
const state = vi.hoisted(() => ({
  target: null as { kind: "content"; path: string } | null,
  queryError: null as Error | null,
  contextError: null as Error | null,
}));

vi.mock("../../modules/runtime/server/markdown/data", () => ({
  loadMarkdownSite: async () => ({
    settings: { origin: "", preview: false },
    base: "/",
    pages: {
      markdownOf: () => state.target,
      page: (path: string) => ({ path, title: "Guide", frontmatter: {} }),
    },
    link: (href: string) => href,
  }),
  loadPage: async (_event: unknown, path: string) => {
    if (state.queryError) throw state.queryError;
    return { path, title: "Guide", body: { type: "minimark", value: [] } };
  },
  buildPageContext: async () => {
    if (state.contextError) throw state.contextError;
    throw new Error("not reached in these tests");
  },
  loadApiIndex: async () => null,
}));

const { default: middleware } =
  await import("../../modules/runtime/server/markdown/middleware");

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

  it("passes a request that is no Markdown address through", async () => {
    const { event } = request("/guide");
    expect(await handle(event)).toBeUndefined();
  });
});
