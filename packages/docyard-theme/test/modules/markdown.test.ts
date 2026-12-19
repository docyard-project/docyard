import { mkdirSync, mkdtempSync, rmSync, writeFileSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { createHooks } from "hookable";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";
import { pythonLikeFile } from "../fixtures/apiFiles";

// The module's calls into Nuxt, recorded.
const kit = vi.hoisted(() => ({
  serverHandlers: [] as {
    route?: string;
    middleware?: boolean;
    handler: string;
  }[],
  // The tags of the loggers the module asks for, and what they log.
  loggers: [] as string[],
  logged: [] as string[],
}));

vi.mock("@nuxt/kit", () => ({
  defineNuxtModule: (definition: unknown) => definition,
  createResolver: () => ({ resolve: (path: string) => path }),
  addServerHandler: (handler: (typeof kit.serverHandlers)[number]) =>
    kit.serverHandlers.push(handler),
  useLogger: (tag: string) => {
    kit.loggers.push(tag);
    return { info: (message: string) => kit.logged.push(message) };
  },
}));

// The content pages the build reads from Nuxt Content's database.
const content = vi.hoisted(() => ({
  rows: [] as { path: string; meta: Record<string, unknown> }[],
  files: [] as string[],
}));

vi.mock("../../modules/lib/contentRows", () => ({
  readContentRows: (file: string) => {
    content.files.push(file);
    return content.rows;
  },
}));

const { default: markdownModule } = await import("../../modules/markdown");

const ENV = [
  "DOCYARD_FAMILY_LLMS",
  "DOCYARD_MARKDOWN_PAGES",
  "DOCYARD_LLMS",
  "DOCYARD_PAGE_ACTIONS",
  "DOCYARD_UNLISTED",
  "NUXT_PUBLIC_SITE_URL",
];

let root: string;

beforeEach(() => {
  kit.serverHandlers.length = 0;
  kit.loggers.length = 0;
  kit.logged.length = 0;
  content.rows = [];
  content.files.length = 0;
  for (const name of ENV) vi.stubEnv(name, undefined);
  root = mkdtempSync(join(tmpdir(), "docyard-markdown-"));
});
afterEach(() => {
  vi.unstubAllEnvs();
  vi.restoreAllMocks();
  rmSync(root, { recursive: true, force: true });
});

function write(path: string, text: string) {
  const full = join(root, path);
  mkdirSync(join(full, ".."), { recursive: true });
  writeFileSync(full, text);
}

type Hook = (...args: unknown[]) => void;

function setup(options: Record<string, unknown> = {}) {
  const hooks = new Map<string, Hook[]>();
  const nuxt = {
    options: {
      rootDir: root,
      dir: { public: join(root, "public") },
      runtimeConfig: { public: {} as Record<string, unknown> },
      appConfig: {} as Record<string, unknown>,
      ...options,
    },
    hook: (name: string, fn: Hook) => {
      hooks.set(name, [...(hooks.get(name) ?? []), fn]);
    },
  };
  const module = markdownModule as unknown as {
    setup: (options: object, nuxt: object) => void;
  };
  module.setup({}, nuxt);
  // What the build adds to the prerendered routes: the build reads the
  // pages before prerendering starts.
  const prerendered = () => {
    for (const fn of hooks.get("build:before") ?? []) fn();
    const routes = new Set<string>();
    for (const fn of hooks.get("prerender:routes") ?? []) fn({ routes });
    return [...routes].sort();
  };
  // Runs the hooks recorded under `name`, as Nuxt does.
  const run = (name: string, ...args: unknown[]) => {
    for (const fn of hooks.get(name) ?? []) fn(...args);
  };
  return { nuxt, prerendered, run };
}

const routes = () =>
  kit.serverHandlers
    .filter((h) => !h.middleware)
    .map((h) => h.route)
    .sort();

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
    const { nuxt } = setup();
    expect(nuxt.options.runtimeConfig.public.docyardMarkdown).toEqual({
      pages: true,
      llms: false,
      pageActions: true,
      preview: false,
      origin: "https://example.org",
      familyLlms: [],
    });
  });

  it("passes the links to the family's LLM files to runtime code", () => {
    const links = [
      { label: "Laco", url: "https://docs.khws.io/laco/llms.txt" },
    ];
    vi.stubEnv("DOCYARD_FAMILY_LLMS", JSON.stringify(links));
    const { nuxt } = setup();
    expect(
      (
        nuxt.options.runtimeConfig.public.docyardMarkdown as {
          familyLlms: unknown;
        }
      ).familyLlms,
    ).toEqual(links);
  });

  it("serves both LLM files", () => {
    content.rows = [{ path: "/guide", meta: {} }];
    const { prerendered } = setup();
    expect(routes()).toEqual(["/llms-full.txt", "/llms.txt"]);
    expect(
      kit.serverHandlers.find((h) => h.route === "/llms.txt")!.handler,
    ).toMatch(/runtime\/server\/markdown\/llms-txt$/);
    expect(
      kit.serverHandlers.find((h) => h.route === "/llms-full.txt")!.handler,
    ).toMatch(/runtime\/server\/markdown\/llms-full-txt$/);
    expect(prerendered()).toEqual(["/llms-full.txt", "/llms.txt"]);
    expect(content.files).toEqual([
      join(root, ".data/content/contents.sqlite"),
    ]);
  });

  it("reads the database Nuxt Content is configured with", () => {
    const { prerendered } = setup({
      content: { _localDatabase: { filename: "cache/db.sqlite" } },
    });
    prerendered();
    expect(content.files).toEqual([join(root, "cache/db.sqlite")]);
  });

  it("writes no LLM files in a preview", () => {
    vi.stubEnv("DOCYARD_UNLISTED", "1");
    content.rows = [{ path: "/a", meta: { llms: true } }];
    const { prerendered } = setup();
    expect(routes()).toEqual([]);
    expect(prerendered()).toEqual([]);
  });

  it("writes the LLM files for a page that opts in", () => {
    vi.stubEnv("DOCYARD_LLMS", "0");
    content.rows = [{ path: "/a", meta: { llms: true } }];
    expect(setup().prerendered()).toEqual(["/llms-full.txt", "/llms.txt"]);
    content.rows = [{ path: "/a", meta: {} }];
    expect(setup().prerendered()).toEqual([]);
  });

  it("writes no LLM files when no page is in them", () => {
    content.rows = [{ path: "/a", meta: { unlisted: true } }];
    expect(setup().prerendered()).toEqual([]);
    content.rows = [];
    expect(setup().prerendered()).toEqual([]);
  });

  // The links to the members are a section of llms.txt, not a reason for
  // the file: a root that lists no page does not prerender it.
  it("writes no LLM files for a family root that lists no page", () => {
    vi.stubEnv(
      "DOCYARD_FAMILY_LLMS",
      JSON.stringify([
        { label: "Laco", url: "https://docs.khws.io/laco/llms.txt" },
      ]),
    );
    content.rows = [];
    expect(setup().prerendered()).toEqual([]);
    content.rows = [{ path: "/a", meta: {} }];
    expect(setup().prerendered()).toEqual(["/llms-full.txt", "/llms.txt"]);
  });

  it("leaves out the pages of past site versions", () => {
    content.rows = [{ path: "/v1/a", meta: { llms: true } }];
    const { prerendered } = setup({
      appConfig: { docyard: { versions: [{ slug: "v1", tag: "v1.0.0" }] } },
    });
    expect(prerendered()).toEqual([]);
  });

  it("writes the LLM files for a site with an API", () => {
    write("public/docyard/pkg.docs.json", JSON.stringify(pythonLikeFile()));
    // No page is listed, so there is no full text to write.
    expect(setup().prerendered()).toEqual(["/llms.txt"]);
    content.rows = [{ path: "/guide", meta: {} }];
    expect(setup().prerendered()).toEqual(["/llms-full.txt", "/llms.txt"]);
    content.rows = [];
    vi.stubEnv("DOCYARD_LLMS", "0");
    expect(setup().prerendered()).toEqual([]);
  });

  it("keeps the project's own llms.txt", () => {
    write("public/llms.txt", "# Mine\n");
    content.rows = [{ path: "/guide", meta: {} }];
    const info = vi.spyOn(console, "info").mockImplementation(() => {});
    const { prerendered } = setup();
    expect(routes()).toEqual(["/llms-full.txt"]);
    expect(prerendered()).toEqual(["/llms-full.txt"]);
    expect(info).toHaveBeenCalledWith(
      "[docyard:theme] llms.txt comes from the project's public files, so the build does not write one",
    );
  });

  it("rejects an llms block", () => {
    expect(() => setup({ llms: { domain: "x" } })).toThrow(
      "remove the llms block",
    );
    expect(() => setup({ llms: { domain: "x" } })).toThrow(
      "[docyard:theme] the llms option is not used: the theme writes llms.txt from docyard.name and docyard.description in the app config; remove the llms block from nuxt.config",
    );
  });

  describe("Markdown that fails to prerender", () => {
    // Nitro as the module sees it in `nitro:init`, with real hooks, and the
    // routes the prerenderer reports.
    function prerender(baseURL = "/") {
      const { run } = setup();
      const nitro = { hooks: createHooks(), options: { baseURL } };
      run("nitro:init", nitro);
      const route = (fields: Record<string, unknown>) =>
        nitro.hooks.callHook("prerender:route", fields as never);
      const done = () => nitro.hooks.callHook("prerender:done", {} as never);
      return { route, done };
    }

    const failed = (route: string, contents: string, type = "text/plain") => ({
      route,
      fileName: route,
      contentType: `${type}; charset=utf-8`,
      contents,
      error: { statusCode: 500, message: "[500] Server Error" },
    });

    // Nitro reports each route without the base path, which it adds only
    // to the request; a page in a content folder named like the base path
    // keeps that folder in its address.
    it("fails the build, naming each page and the cause", async () => {
      const { route, done } = prerender("/docs/");
      await route(
        failed(
          "/docs/guide.md",
          "the Markdown of /docs/guide cannot be written: unexpected node\n",
        ),
      );
      await route(failed("/llms-full.txt", "<html>error</html>", "text/html"));
      await route({
        route: "/ok.md",
        fileName: "ok.md",
        contents: "# Ok",
      });
      const error = await done().then(
        () => null,
        (err: Error) => err,
      );
      expect(error?.message).toBe(
        [
          "[docyard:theme] the Markdown of 2 pages could not be written:",
          "  /docs/guide.md: the Markdown of /docs/guide cannot be written: unexpected node",
          "  /llms-full.txt: [500] Server Error",
        ].join("\n"),
      );
    });

    // A link to a Markdown file the site does not have is a dead link, not
    // a page whose Markdown failed.
    it("passes a missing Markdown address and a failing HTML page", async () => {
      const { route, done } = prerender();
      await route({
        route: "/notes.md",
        error: { statusCode: 404, message: "[404] Not Found" },
      });
      await route(failed("/guide", "<html>error</html>", "text/html"));
      await expect(done()).resolves.toBeUndefined();
    });
  });

  describe("page keys", () => {
    const parsed = (meta: Record<string, unknown>) => ({
      file: { path: "docs/a.md" },
      content: { meta },
    });

    it("rejects a page key that is not a boolean", () => {
      const { run } = setup();
      expect(() =>
        run("content:file:afterParse", parsed({ markdown: "no" })),
      ).toThrow("docs/a.md: markdown must be true or false");
      expect(() => run("build:before")).toThrow(
        "[docyard:theme] docs/a.md: markdown must be true or false",
      );
    });

    it("reports every invalid key of every file", () => {
      const { run } = setup();
      for (const ctx of [
        parsed({ llms: null, page_actions: "yes" }),
        { file: { path: "docs/b.md" }, content: { meta: { markdown: 1 } } },
      ]) {
        expect(() => run("content:file:afterParse", ctx)).toThrow();
      }
      expect(() => run("build:before")).toThrow(
        [
          "[docyard:theme] docs/a.md: llms must be true or false",
          "docs/a.md: page_actions must be true or false",
          "docs/b.md: markdown must be true or false",
        ].join("\n"),
      );
    });

    it("accepts boolean page keys", () => {
      const { run } = setup();
      expect(() =>
        run(
          "content:file:afterParse",
          parsed({
            markdown: false,
            llms: true,
            page_actions: false,
            unlisted: true,
          }),
        ),
      ).not.toThrow();
      expect(() => run("build:before")).not.toThrow();
    });

    it("rejects markdown: true on an unlisted page, of a notebook too", () => {
      const { run } = setup();
      const line = "an unlisted page has no Markdown; remove markdown: true";
      expect(() =>
        run(
          "content:file:afterParse",
          parsed({ unlisted: true, markdown: true }),
        ),
      ).toThrow(`docs/a.md: ${line}`);
      expect(() =>
        run("content:file:afterParse", {
          file: { path: "docs/n.ipynb" },
          content: { unlisted: true, meta: { markdown: true } },
        }),
      ).toThrow(`docs/n.ipynb: ${line}`);
      expect(() => run("build:before")).toThrow(
        `[docyard:theme] docs/a.md: ${line}\ndocs/n.ipynb: ${line}`,
      );
    });

    it("accepts llms: true and markdown: false on an unlisted page", () => {
      const { run } = setup();
      expect(() =>
        run(
          "content:file:afterParse",
          parsed({ unlisted: true, llms: true, markdown: false }),
        ),
      ).not.toThrow();
      expect(() => run("build:before")).not.toThrow();
    });

    it("reads a key at the top level of the parsed page", () => {
      const { run } = setup();
      expect(() =>
        run("content:file:afterParse", {
          file: { path: "docs/a.md" },
          content: { llms: "no" },
        }),
      ).toThrow("docs/a.md: llms must be true or false");
    });
  });

  describe("public files at Markdown addresses", () => {
    const CLASH =
      "public file guide.md is at the Markdown address of the page /guide, so the site serves the file and Docyard writes no Markdown for that page";

    beforeEach(() => {
      write("public/guide.md", "# Mine\n");
      content.rows = [{ path: "/guide", meta: {} }];
    });

    it("names a public file at a page's Markdown address, in every render mode", () => {
      for (const mode of ["static", "hybrid", "ssr"]) {
        kit.logged.length = 0;
        vi.stubEnv("DOCYARD_RENDER_MODE", mode);
        const { run } = setup();
        expect(() => run("build:before")).not.toThrow();
        expect(kit.logged).toEqual([CLASH]);
      }
      expect(new Set(kit.loggers)).toEqual(new Set(["docyard:theme"]));
    });

    it("names nothing for a page without Markdown", () => {
      for (const meta of [{ markdown: false }, { unlisted: true }]) {
        content.rows = [{ path: "/guide", meta }];
        setup().run("build:before");
        expect(kit.logged).toEqual([]);
      }
      content.rows = [{ path: "/guide", meta: {} }];
      vi.stubEnv("DOCYARD_UNLISTED", "1");
      setup().run("build:before");
      expect(kit.logged).toEqual([]);
    });

    it("names nothing when the site writes no Markdown", () => {
      vi.stubEnv("DOCYARD_MARKDOWN_PAGES", "0");
      setup().run("build:before");
      expect(kit.logged).toEqual([]);
      content.rows = [{ path: "/guide", meta: { markdown: true } }];
      kit.logged.length = 0;
      setup().run("build:before");
      expect(kit.logged).toEqual([CLASH]);
    });

    it("names a file in a folder of the public directory", () => {
      write("public/docs/deep/guide.md", "x");
      content.rows = [{ path: "/docs/deep/guide", meta: {} }];
      setup().run("build:before");
      expect(kit.logged).toEqual([
        "public file docs/deep/guide.md is at the Markdown address of the page /docs/deep/guide, so the site serves the file and Docyard writes no Markdown for that page",
      ]);
    });

    it("names a file at an API page's address", () => {
      write("public/api/pkg.md", "x");
      write("public/docyard/pkg.docs.json", JSON.stringify(pythonLikeFile()));
      setup().run("build:before");
      expect(kit.logged).toEqual([
        "public file api/pkg.md is at the Markdown address of the page /api/pkg, so the site serves the file and Docyard writes no Markdown for that page",
        CLASH,
      ]);
    });

    it("names a file at a listing's address when a post exists", () => {
      write("public/blog.md", "x");
      content.rows = [{ path: "/blog/hello", meta: {} }];
      setup().run("build:before");
      expect(kit.logged).toEqual([
        "public file blog.md is at the Markdown address of the page /blog, so the site serves the file and Docyard writes no Markdown for that page",
      ]);
      kit.logged.length = 0;
      content.rows = [];
      setup().run("build:before");
      expect(kit.logged).toEqual([]);
    });

    it("reads the content database once", () => {
      const { run } = setup();
      run("build:before");
      expect(content.files).toEqual([
        join(root, ".data/content/contents.sqlite"),
      ]);
    });
  });
});
