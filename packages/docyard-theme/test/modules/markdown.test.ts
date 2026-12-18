import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

// The module's calls into Nuxt, recorded.
const kit = vi.hoisted(() => ({
  serverHandlers: [] as {
    route?: string;
    middleware?: boolean;
    handler: string;
  }[],
}));

vi.mock("@nuxt/kit", () => ({
  defineNuxtModule: (definition: unknown) => definition,
  createResolver: () => ({ resolve: (path: string) => path }),
  addServerHandler: (handler: (typeof kit.serverHandlers)[number]) =>
    kit.serverHandlers.push(handler),
}));

const { default: markdownModule } = await import("../../modules/markdown");

const ENV = [
  "DOCYARD_MARKDOWN_PAGES",
  "DOCYARD_LLMS",
  "DOCYARD_PAGE_ACTIONS",
  "DOCYARD_UNLISTED",
  "NUXT_PUBLIC_SITE_URL",
];

beforeEach(() => {
  kit.serverHandlers.length = 0;
  for (const name of ENV) vi.stubEnv(name, undefined);
});
afterEach(() => {
  vi.unstubAllEnvs();
});

function setup() {
  const nuxt = {
    options: { runtimeConfig: { public: {} as Record<string, unknown> } },
    hook: () => {},
  };
  const module = markdownModule as unknown as {
    setup: (options: object, nuxt: object) => void;
  };
  module.setup({}, nuxt);
  return nuxt;
}

describe("the Markdown module", () => {
  it("registers the middleware", () => {
    for (const pages of [undefined, "0"]) {
      kit.serverHandlers.length = 0;
      vi.stubEnv("DOCYARD_MARKDOWN_PAGES", pages);
      setup();
      const middleware = kit.serverHandlers.filter((h) => h.middleware);
      expect(middleware).toHaveLength(1);
      expect(middleware[0]!.middleware).toBe(true);
      expect(middleware[0]!.handler).toMatch(
        /runtime\/server\/markdown\/middleware$/,
      );
    }
  });

  it("passes the settings to runtime code", () => {
    vi.stubEnv("DOCYARD_LLMS", "0");
    vi.stubEnv("NUXT_PUBLIC_SITE_URL", "https://example.org");
    const nuxt = setup();
    expect(nuxt.options.runtimeConfig.public.docyardMarkdown).toEqual({
      pages: true,
      llms: false,
      pageActions: true,
      preview: false,
      origin: "https://example.org",
    });
  });
});
