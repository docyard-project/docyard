import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

// What the Markdown server reads, set per test: the content pages a query
// returns, and the public files the server's own fetch answers.
const state = vi.hoisted(() => ({
  rows: [] as Record<string, unknown>[],
  queries: [] as string[],
}));

vi.mock("#imports", () => ({
  useAppConfig: () => ({ docyard: { name: "Site", versions: [] } }),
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
vi.mock("#docyard/api-manifest.mjs", () => ({
  default: { apis: [], sites: {} },
}));

const data = await import("../../modules/runtime/server/markdown/data");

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

beforeEach(() => {
  state.rows = [];
  state.queries = [];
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
});
