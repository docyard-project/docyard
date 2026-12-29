import { beforeEach, describe, expect, it, vi } from "vitest";

// What the plugin reads, set per test: the content pages the query returns
// (or the error it throws), the API pages, and the app's page routes.
const state = vi.hoisted(() => ({
  docs: [] as unknown[] | Error,
  apiPages: [] as string[],
  appRoutes: [] as string[],
}));

vi.mock("nitropack/runtime", () => ({
  defineNitroPlugin: (plugin: unknown) => plugin,
}));
vi.mock("@nuxt/content/nitro", () => ({
  queryCollection: () => ({
    select: () => ({
      all: async () => {
        if (state.docs instanceof Error) throw state.docs;
        return state.docs;
      },
    }),
  }),
}));
vi.mock("#docyard/sitemap-api-pages.mjs", () => ({
  get default() {
    return state.apiPages;
  },
}));
vi.mock("#docyard/sitemap-app-routes.mjs", () => ({
  get default() {
    return state.appRoutes;
  },
}));

const { default: plugin } =
  await import("../../modules/runtime/server/sitemap-pages");

type Input = (ctx: { event?: object; urls: unknown[] }) => Promise<void>;

// Registers the plugin on a stand-in Nitro app and returns its
// sitemap:input hook.
function inputHook(): Input {
  let hook: Input | undefined;
  (plugin as unknown as (app: object) => void)({
    hooks: {
      hook: (name: string, fn: Input) => {
        if (name === "sitemap:input") hook = fn;
      },
    },
  });
  if (!hook) throw new Error("the plugin registers no sitemap:input hook");
  return hook;
}

beforeEach(() => {
  state.docs = [];
  state.apiPages = [];
  state.appRoutes = [];
});

describe("sitemap-pages plugin", () => {
  it("adds the content, API, and app pages to the sitemap", async () => {
    state.docs = [
      { path: "/guide", meta: {} },
      { path: "/blog/first", meta: {} },
    ];
    state.apiPages = ["/api/pkg/f"];
    state.appRoutes = ["/", "/blog", "/papers"];
    const urls: unknown[] = [{ loc: "/prerendered" }];
    await inputHook()({ event: {}, urls });
    expect(urls).toEqual([
      { loc: "/prerendered" },
      { loc: "/guide" },
      { loc: "/blog/first" },
      { loc: "/" },
      { loc: "/blog" },
      { loc: "/api/pkg/f", _encoded: true },
    ]);
  });

  // The home page route takes the robots tag of the content page at "/".
  it("leaves out an unlisted home page", async () => {
    state.docs = [
      { path: "/", meta: { unlisted: true } },
      { path: "/guide", meta: {} },
    ];
    state.appRoutes = ["/", "/blog", "/papers"];
    const urls: unknown[] = [];
    await inputHook()({ event: {}, urls });
    expect(urls).toEqual([{ loc: "/guide" }]);
  });

  // The sitemap module caches a sitemap only when building it succeeds, so a
  // failed query fails the request rather than keep a sitemap without the
  // content pages for the cache's ten minutes.
  it("fails when the content pages cannot be read", async () => {
    state.docs = new Error("the database is unavailable");
    state.apiPages = ["/api/pkg/f"];
    const urls: unknown[] = [];
    const error = vi.spyOn(console, "error").mockImplementation(() => {});
    await expect(inputHook()({ event: {}, urls })).rejects.toThrow(
      "the database is unavailable",
    );
    expect(urls).toEqual([]);
    error.mockRestore();
  });

  it("adds nothing without a request", async () => {
    state.docs = [{ path: "/guide", meta: {} }];
    const urls: unknown[] = [];
    await inputHook()({ urls });
    expect(urls).toEqual([]);
  });
});
