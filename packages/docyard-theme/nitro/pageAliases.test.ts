import { describe, it, expect } from "vitest";
import { pageAliases, unexpectedManifest } from "./pageAliases";

const node = { encoded: false, base: "/" };
const pages = { encoded: true, base: "/" };

describe("pageAliases", () => {
  it("finds a page written as <path>.html at its address", () => {
    expect(pageAliases(["/guide.html", "/api/pets.html"], node)).toEqual({
      "/guide": "/guide.html",
      "/guide/": "/guide.html",
      "/api/pets": "/api/pets.html",
      "/api/pets/": "/api/pets.html",
    });
  });

  it("finds a directory index at its address with and without the slash", () => {
    // No page has an address ending in "/index": a page named index has
    // "<parent>/index/" (see apiSlugHref).
    expect(
      pageAliases(["/index.html", "/api/queue/v0.1/index.html"], node),
    ).toEqual({
      "/": "/index.html",
      "/api/queue/v0.1/": "/api/queue/v0.1/index.html",
      "/api/queue/v0.1": "/api/queue/v0.1/index.html",
    });
  });

  it("finds a page named index at its address, apart from its parent", () => {
    // An API item named "index" (Python's list.index, an operationId) is
    // written as <parent>/index/index.html, next to the version's index
    // <version>/index.html. Nitro's static handler drops a trailing slash
    // before it looks a request up, so "<version>/index" must lead to the
    // item as well.
    expect(
      pageAliases(
        [
          "/api/pets/default.html",
          "/api/pets/default/index/index.html",
          "/api/q/v1/index.html",
          "/api/q/v1/index/index.html",
        ],
        node,
      ),
    ).toEqual({
      "/api/pets/default": "/api/pets/default.html",
      "/api/pets/default/": "/api/pets/default.html",
      "/api/pets/default/index/": "/api/pets/default/index/index.html",
      "/api/pets/default/index": "/api/pets/default/index/index.html",
      "/api/q/v1/": "/api/q/v1/index.html",
      "/api/q/v1": "/api/q/v1/index.html",
      "/api/q/v1/index/": "/api/q/v1/index/index.html",
      "/api/q/v1/index": "/api/q/v1/index/index.html",
    });
  });

  it("leaves files other than pages alone", () => {
    expect(
      pageAliases(
        [
          "/llms.txt",
          "/_payload.json",
          "/guide/_payload.json",
          "/_nuxt/entry.js",
          "/_og/s/o_1.png",
          "/sitemap.xml",
        ],
        node,
      ),
    ).toEqual({});
  });

  it("keeps a file that already has the address", () => {
    expect(pageAliases(["/guide", "/guide.html"], node)).toEqual({
      "/guide/": "/guide.html",
    });
  });

  it("prefers <path>.html over <path>/index.html, as a static host does", () => {
    expect(pageAliases(["/guide/index.html", "/guide.html"], node)).toEqual({
      "/guide": "/guide.html",
      "/guide/": "/guide.html",
    });
  });

  it("gives a Cloudflare function the escaped address of an escaped name", () => {
    // The prerenderer decodes a route before it names the file, so the
    // manifest holds "<" and "é", while a request keeps "%3C" and "%C3%A9".
    expect(
      pageAliases(
        ["/api/pets/default/find pets<all>.html", "/café.html"],
        pages,
      ),
    ).toEqual({
      "/api/pets/default/find pets<all>":
        "/api/pets/default/find pets<all>.html",
      "/api/pets/default/find pets<all>/":
        "/api/pets/default/find pets<all>.html",
      "/api/pets/default/find%20pets%3Call%3E":
        "/api/pets/default/find pets<all>.html",
      "/api/pets/default/find%20pets%3Call%3E/":
        "/api/pets/default/find pets<all>.html",
      "/café": "/café.html",
      "/café/": "/café.html",
      "/caf%C3%A9": "/café.html",
      "/caf%C3%A9/": "/café.html",
    });
  });

  it("spells a name as the theme's links do", () => {
    // The links spell each name as encodeURIComponent does (see
    // apiSlugHref): "()" as itself, "$" and "|" escaped. A "." between
    // segments of a version stays.
    const aliases = pageAliases(
      [
        "/api/x/v0.1/Callable/().html",
        "/api/x/v0.1/Callable/new().html",
        "/api/x/$.html",
        "/api/x/a|b.html",
      ],
      pages,
    );
    expect(aliases["/api/x/v0.1/Callable/()"]).toBe(
      "/api/x/v0.1/Callable/().html",
    );
    expect(aliases["/api/x/v0.1/Callable/new()/"]).toBe(
      "/api/x/v0.1/Callable/new().html",
    );
    expect(aliases["/api/x/%24"]).toBe("/api/x/$.html");
    expect(aliases["/api/x/a%7Cb"]).toBe("/api/x/a|b.html");
    expect(Object.keys(aliases).some((a) => /%2E|%28|%29/.test(a))).toBe(false);
  });

  it("escapes a letter outside ASCII as a browser does", () => {
    expect(pageAliases(["/api/x/café(s).html"], pages)).toHaveProperty(
      ["/api/x/caf%C3%A9(s)"],
      "/api/x/café(s).html",
    );
  });

  // The Cloudflare Pages function hands a request to the static assets only
  // when its path, as the request spells it, is a manifest key; any other
  // request reaches the server, whose Markdown middleware would answer a
  // project file at a page's Markdown address with the page's Markdown.
  it("finds a file whose name needs escapes as the request spells it", () => {
    expect(
      pageAliases(
        [
          "/api/x/find pets<all>.md",
          "/api/x/a&b.md",
          "/caf\u00e9.md",
          "/docyard/x.docs.json",
        ],
        pages,
      ),
    ).toEqual({
      "/api/x/find%20pets%3Call%3E.md": "/api/x/find pets<all>.md",
      "/api/x/a%26b.md": "/api/x/a&b.md",
      "/caf%C3%A9.md": "/caf\u00e9.md",
    });
  });

  it("adds no escaped address where the server decodes the request", () => {
    expect(pageAliases(["/café.html", "/x/().html"], node)).toEqual({
      "/café": "/café.html",
      "/café/": "/café.html",
      "/x/()": "/x/().html",
      "/x/()/": "/x/().html",
    });
  });

  it("puts every file and page below the base path where the request carries it", () => {
    // Cloudflare Pages writes the files below the base path, while the
    // manifest keys leave it out and the function looks up the request's
    // path, base included.
    expect(
      pageAliases(
        [
          "/index.html",
          "/guide.html",
          "/guide/_payload.json",
          "/docyard/pets.docs.json",
        ],
        { encoded: true, base: "/docs/" },
      ),
    ).toEqual({
      "/docs/index.html": "/index.html",
      "/docs/guide.html": "/guide.html",
      "/docs/guide/_payload.json": "/guide/_payload.json",
      "/docs/docyard/pets.docs.json": "/docyard/pets.docs.json",
      "/docs/": "/index.html",
      "/docs": "/index.html",
      "/docs/guide": "/guide.html",
      "/docs/guide/": "/guide.html",
    });
  });
});

describe("unexpectedManifest", () => {
  const entry = {
    type: "text/html; charset=utf-8",
    etag: '"1-a"',
    mtime: "2026-12-18T00:00:00.000Z",
    size: 1,
    path: "../public/guide.html",
  };

  it("accepts the manifest of the Nitro the theme is built with", () => {
    expect(unexpectedManifest({ "/guide.html": entry })).toBe(false);
  });

  it("accepts a manifest without pages", () => {
    expect(unexpectedManifest({})).toBe(false);
    expect(unexpectedManifest({ "/llms.txt": { size: 1 } })).toBe(false);
  });

  it("flags pages none of which is an entry the static handler reads", () => {
    expect(unexpectedManifest({ "/guide.html": "../public/guide.html" })).toBe(
      true,
    );
    expect(unexpectedManifest({ "/guide.html": { file: "guide.html" } })).toBe(
      true,
    );
    expect(unexpectedManifest({ "guide.html": entry })).toBe(true);
  });
});
