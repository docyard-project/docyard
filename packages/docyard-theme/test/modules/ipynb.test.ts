import { mkdtempSync, rmSync } from "node:fs";
import { tmpdir } from "node:os";
import { join } from "node:path";
import { afterEach, beforeEach, describe, expect, it, vi } from "vitest";

vi.mock("@nuxt/kit", () => ({
  defineNuxtModule: (definition: unknown) => definition,
}));

const { default: ipynbModule } = await import("../../modules/ipynb");

type Hook = (...args: unknown[]) => unknown;

let root: string;
let hooks: Map<string, Hook[]>;

beforeEach(() => {
  root = mkdtempSync(join(tmpdir(), "docyard-ipynb-"));
  hooks = new Map();
  vi.stubEnv("DOCYARD_CONTENT_DIR", join(root, "content"));
  vi.spyOn(console, "error").mockImplementation(() => {});
  const module = ipynbModule as unknown as {
    setup: (options: object, nuxt: object) => void;
  };
  module.setup(
    {},
    {
      options: { rootDir: root, dir: { public: "public" } },
      hook: (name: string, fn: Hook) =>
        hooks.set(name, [...(hooks.get(name) ?? []), fn]),
    },
  );
});
afterEach(() => {
  vi.unstubAllEnvs();
  vi.restoreAllMocks();
  rmSync(root, { recursive: true, force: true });
});

// Runs the hooks recorded under `name`, as Nuxt does.
function run(name: string, ...args: unknown[]) {
  for (const fn of hooks.get(name) ?? []) fn(...args);
}

function parse(path: string, notebook: unknown) {
  const ctx = {
    file: {
      path,
      id: `content:${path}`,
      extension: ".ipynb",
      body: JSON.stringify(notebook),
    },
  };
  run("content:file:beforeParse", ctx);
  return ctx.file.body;
}

describe("the notebook module", () => {
  it("fails the build for docyard metadata that is not an object, naming the notebook", () => {
    expect(() =>
      parse("content/nb/a.ipynb", { metadata: { docyard: "no" }, cells: [] }),
    ).toThrow("content/nb/a.ipynb: metadata.docyard must be an object");
    expect(() =>
      parse("content/nb/b.ipynb", { metadata: { docyard: [] }, cells: [] }),
    ).toThrow("content/nb/b.ipynb");
    expect(() => run("build:before")).toThrow(
      [
        '[docyard-ipynb] content/nb/a.ipynb: metadata.docyard must be an object of page keys, such as {"markdown": false}',
        'content/nb/b.ipynb: metadata.docyard must be an object of page keys, such as {"markdown": false}',
      ].join("\n"),
    );
  });

  it("renders a notebook that is not JSON as an error on its page", () => {
    const ctx = {
      file: {
        path: "content/bad.ipynb",
        id: "content:bad.ipynb",
        extension: ".ipynb",
        body: "{",
      },
    };
    run("content:file:beforeParse", ctx);
    expect(ctx.file.body).toContain("Notebook parse error");
    expect(() => run("build:before")).not.toThrow();
  });

  it("writes the page keys of a notebook as front matter", () => {
    const body = parse("content/ok.ipynb", {
      metadata: { docyard: { markdown: false } },
      cells: [],
    });
    expect(body).toMatch(/^---\nmarkdown: false\n---/);
    expect(() => run("build:before")).not.toThrow();
  });
});
