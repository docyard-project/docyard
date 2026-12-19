import { describe, expect, it } from "vitest";
import type { MinimarkChild } from "../../app/utils/leadParagraph";
import { bibliographyPaths, citedKeys, linkRewriter } from "./links";
import { DEFAULT_BIBLIOGRAPHY_PATH } from "../../app/utils/csl";

// Every page but two has Markdown; /api/w redirects to /api/w/2.0.
const markdownLink = (p: string) =>
  p === "/benchmarks" || p === "/private"
    ? null
    : { path: p === "/api/w" ? "/api/w/2.0" : p, api: p.startsWith("/api/") };
// No page of these sites has an extension in its name.
const isPage = () => false;

describe("linkRewriter", () => {
  it("points page links to their Markdown", () => {
    const link = linkRewriter({ base: "/", origin: "", markdownLink, isPage });
    expect(link("/guide")).toBe("/guide.md");
    expect(link("/guide#setup")).toBe("/guide.md#setup");
    expect(link("/")).toBe("/index.md");
    expect(link("/guide?tab=1")).toBe("/guide.md");
    expect(link("/guide/")).toBe("/guide.md");
    expect(link("/guide?tab=1#setup")).toBe("/guide.md#setup");
  });

  // A card anchor is an id of the HTML page, which its Markdown lacks.
  it("drops the fragment of an API card from a Markdown address", () => {
    const link = linkRewriter({ base: "/", origin: "", markdownLink, isPage });
    expect(link("/api/pkg/A#m-_5BSymbol_2Eiterator_5D")).toBe("/api/pkg/A.md");
    expect(link("/api/pkg#m-pets_2Ev1/listV1")).toBe("/api/pkg.md");
    expect(link("/private#m-x")).toBe("/private#m-x");
  });

  // Only an API page has cards; a heading such as "M-estimators" is a
  // place in the Markdown too.
  it("keeps a fragment starting with m- of a page that is no API page", () => {
    const link = linkRewriter({ base: "/", origin: "", markdownLink, isPage });
    expect(link("/guide#m-estimators")).toBe("/guide.md#m-estimators");
  });

  it("leads to the Markdown of the page markdownLink names", () => {
    const link = linkRewriter({ base: "/", origin: "", markdownLink, isPage });
    expect(link("/api/w")).toBe("/api/w/2.0.md");
    expect(link("/api/w#m-x")).toBe("/api/w/2.0.md");
  });

  it("keeps the HTML address of a page without Markdown", () => {
    const link = linkRewriter({ base: "/", origin: "", markdownLink, isPage });
    expect(link("/benchmarks")).toBe("/benchmarks");
    expect(link("/private#x")).toBe("/private#x");
    expect(link("/benchmarks/")).toBe("/benchmarks/");
  });

  it("keeps files and other sites", () => {
    const link = linkRewriter({ base: "/", origin: "", markdownLink, isPage });
    expect(link("/references.bib")).toBe("/references.bib");
    expect(link("/_nb/ab.png")).toBe("/_nb/ab.png");
    expect(link("https://x.org/a")).toBe("https://x.org/a");
    expect(link("HTTPS://x.org/a")).toBe("HTTPS://x.org/a");
    expect(link("//x.org/a")).toBe("//x.org/a");
    expect(link("mailto:a@b.org")).toBe("mailto:a@b.org");
    expect(link("#local")).toBe("#local");
    expect(link("relative/page")).toBe("relative/page");
    expect(link("")).toBe("");
  });

  it("adds the base path and the origin", () => {
    const link = linkRewriter({
      base: "/repo/",
      origin: "https://example.org",
      markdownLink,
      isPage,
    });
    expect(link("/guide")).toBe("https://example.org/repo/guide.md");
    expect(link("/benchmarks")).toBe("https://example.org/repo/benchmarks");
    expect(link("/references.bib")).toBe(
      "https://example.org/repo/references.bib",
    );
    expect(link("/")).toBe("https://example.org/repo/index.md");
    expect(link("#local")).toBe("#local");
  });

  it("treats a known page with a dotted name as a page", () => {
    const link = linkRewriter({
      base: "/",
      origin: "",
      markdownLink,
      isPage: (p) => p === "/releases/v1.2",
    });
    expect(link("/releases/v1.2")).toBe("/releases/v1.2.md");
    expect(link("/releases/v1.2#notes")).toBe("/releases/v1.2.md#notes");
    expect(link("/releases/v1.3")).toBe("/releases/v1.3");
    expect(link("/references.bib")).toBe("/references.bib");
    // A trailing slash makes a path a page.
    expect(link("/v1.2/")).toBe("/v1.2.md");
    expect(link("/v1.2/#x")).toBe("/v1.2.md#x");
  });
});

describe("citedKeys", () => {
  it("lists cited keys once in order", () => {
    const value: MinimarkChild[] = [
      ["p", {}, "See ", ["docyard-cite", { bib: "b" }], "."],
      [
        "docyard-callout",
        { type: "note" },
        ["p", {}, ["docyard-cite", { bib: "a b" }]],
      ],
      ["p", {}, ["docyard-cite", { bib: "c, a" }]],
    ];
    expect(citedKeys(value)).toEqual(["b", "a", "c"]);
  });

  it("lists nothing for a page without citations", () => {
    expect(citedKeys([["p", {}, "text"]])).toEqual([]);
    expect(citedKeys([])).toEqual([]);
  });
});

describe("bibliographyPaths", () => {
  it("lists the bibliography files a page reads", () => {
    expect(
      bibliographyPaths([
        ["p", {}, ["docyard-cite", { bib: "a" }]],
        ["bibliography", { path: "/other.bib" }],
        ["full-bibliography", {}],
      ]),
    ).toEqual([DEFAULT_BIBLIOGRAPHY_PATH, "/other.bib"]);
    expect(bibliographyPaths([["bibliography", { path: "/x.bib" }]])).toEqual([
      "/x.bib",
    ]);
    expect(bibliographyPaths([["p", {}, "text"]])).toEqual([]);
  });
});
