import { describe, it, expect } from "vitest";
import { pageAliases } from "./pageAliases";

describe("pageAliases", () => {
  it("finds a page written as <path>.html at its address", () => {
    expect(pageAliases(["/guide.html", "/api/pets.html"], false)).toEqual({
      "/guide": "/guide.html",
      "/guide/": "/guide.html",
      "/api/pets": "/api/pets.html",
      "/api/pets/": "/api/pets.html",
    });
  });

  it("finds a directory index at its address with and without the slash", () => {
    expect(
      pageAliases(["/index.html", "/api/queue/v0.1/index.html"], false),
    ).toEqual({
      "/": "/index.html",
      "/api/queue/v0.1/": "/api/queue/v0.1/index.html",
      "/api/queue/v0.1": "/api/queue/v0.1/index.html",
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
        false,
      ),
    ).toEqual({});
  });

  it("keeps a file that already has the address", () => {
    expect(pageAliases(["/guide", "/guide.html"], false)).toEqual({
      "/guide/": "/guide.html",
    });
  });

  it("prefers <path>.html over <path>/index.html, as a static host does", () => {
    expect(pageAliases(["/guide/index.html", "/guide.html"], false)).toEqual({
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
        true,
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

  it("adds no escaped address where the server decodes the request", () => {
    expect(pageAliases(["/café.html"], false)).toEqual({
      "/café": "/café.html",
      "/café/": "/café.html",
    });
  });
});
