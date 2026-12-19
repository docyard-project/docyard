import { describe, expect, it } from "vitest";
import type { ApiManifest } from "../../app/utils/apiFile";
import {
  linkTarget,
  llmsApis,
  llmsFiles,
  llmsFullTxt,
  llmsPageEntry,
  llmsPages,
  llmsTxt,
} from "./llms";
import { markdownSettings } from "./settings";

const on = markdownSettings({});
const off = markdownSettings({ DOCYARD_LLMS: "0" });
const preview = markdownSettings({ DOCYARD_UNLISTED: "1" });

describe("llmsTxt", () => {
  it("lists pages and APIs", () => {
    expect(
      llmsTxt({
        title: "Docs",
        description: "About",
        pages: [
          { title: "Guide", href: "/repo/guide.md", description: "How to" },
        ],
        apis: [{ title: "pkg", href: "/repo/api/pkg.md" }],
        fullHref: "/repo/llms-full.txt",
      }),
    ).toBe(
      "# Docs\n\n> About\n\n## Documentation\n\n- [Guide](/repo/guide.md): How to\n\n## API reference\n\n- [pkg](/repo/api/pkg.md)\n\n## Full text\n\n- [llms-full.txt](/repo/llms-full.txt)\n",
    );
  });

  it("leaves out an empty API section", () => {
    const text = llmsTxt({
      title: "Docs",
      description: "",
      pages: [{ title: "Guide", href: "/guide.md" }],
      apis: [],
      fullHref: "/llms-full.txt",
    });
    expect(text).not.toContain("## API reference");
    expect(text).not.toContain(">");
    expect(text).toBe(
      "# Docs\n\n## Documentation\n\n- [Guide](/guide.md)\n\n## Full text\n\n- [llms-full.txt](/llms-full.txt)\n",
    );
  });

  it("leaves out an empty page section", () => {
    const text = llmsTxt({
      title: "Docs",
      description: "",
      pages: [],
      apis: [{ title: "pkg", href: "/api/pkg.md" }],
      fullHref: "/llms-full.txt",
    });
    expect(text).not.toContain("## Documentation");
    expect(text).toContain("## API reference\n\n- [pkg](/api/pkg.md)\n");
  });

  it("lists a page at an API's address once, under the API", () => {
    const text = llmsTxt({
      title: "Docs",
      description: "",
      pages: [
        { title: "Guide", href: "/guide.md" },
        { title: "About pkg", href: "/api/pkg.md" },
      ],
      apis: [{ title: "pkg", href: "/api/pkg.md" }],
      fullHref: "/llms-full.txt",
    });
    expect(text).not.toContain("About pkg");
    expect(text.match(/\/api\/pkg\.md/g)).toHaveLength(1);
  });

  it("lists a page at a versioned API's index once, slash or not", () => {
    const text = llmsTxt({
      title: "Docs",
      description: "",
      pages: [{ title: "About w", href: "/api/w/2.0" }],
      apis: [{ title: "w", href: "/api/w/2.0/" }],
      fullHref: "/llms-full.txt",
    });
    expect(text).not.toContain("About w");
    expect(text).not.toContain("## Documentation");
  });

  it("links the full text only when a page is listed", () => {
    const text = llmsTxt({
      title: "Docs",
      description: "",
      pages: [],
      apis: [{ title: "pkg", href: "/api/pkg.md" }],
      fullHref: "/llms-full.txt",
    });
    expect(text).not.toContain("## Full text");
    expect(text).not.toContain("llms-full.txt");
    expect(text).toBe("# Docs\n\n## API reference\n\n- [pkg](/api/pkg.md)\n");
  });

  it("links the family's sites last", () => {
    const text = llmsTxt({
      title: "All projects",
      description: "",
      pages: [{ title: "Home", href: "/index.md" }],
      apis: [],
      fullHref: "/llms-full.txt",
      family: [
        { title: "Laco", href: "https://docs.khws.io/laco/llms.txt" },
        { title: "Expath", href: "https://docs.khws.io/expath/llms.txt" },
      ],
    });
    expect(text).toBe(
      "# All projects\n\n## Documentation\n\n- [Home](/index.md)\n\n## Full text\n\n- [llms-full.txt](/llms-full.txt)\n\n## Family sites\n\n- [Laco](https://docs.khws.io/laco/llms.txt)\n- [Expath](https://docs.khws.io/expath/llms.txt)\n",
    );
  });

  // A parenthesis or a space in a member's address would end the link early.
  it("escapes what would end a family link early", () => {
    const text = llmsTxt({
      title: "All projects",
      description: "",
      pages: [],
      apis: [],
      fullHref: "/llms-full.txt",
      family: [
        { title: "A", href: "https://example.org/a b/llms.txt" },
        { title: "B", href: "https://example.org/b(1)/llms.txt" },
        { title: "C", href: "https://example.org/c%20d/é/llms.txt" },
      ],
    });
    expect(text).toBe(
      "# All projects\n\n## Family sites\n\n- [A](https://example.org/a%20b/llms.txt)\n- [B](https://example.org/b%281%29/llms.txt)\n- [C](https://example.org/c%20d/%C3%A9/llms.txt)\n",
    );
  });

  it("has no family section without family sites", () => {
    for (const family of [undefined, []]) {
      const text = llmsTxt({
        title: "Docs",
        description: "",
        pages: [{ title: "Guide", href: "/guide.md" }],
        apis: [],
        fullHref: "/llms-full.txt",
        family,
      });
      expect(text).not.toContain("## Family sites");
    }
  });

  it("keeps titles and descriptions on their line", () => {
    const text = llmsTxt({
      title: "Docs",
      description: "Two\nlines",
      pages: [
        {
          title: "Arrays [1] \\ more",
          href: "/a.md",
          description: "First\n  second",
        },
      ],
      apis: [],
      fullHref: "/llms-full.txt",
    });
    expect(text).toContain("> Two lines\n");
    expect(text).toContain(
      "- [Arrays \\[1\\] \\\\ more](/a.md): First second\n",
    );
  });
});

describe("llmsFullTxt", () => {
  it("joins the full text", () => {
    expect(llmsFullTxt(["# A\n", "# B\n"])).toBe("# A\n\n# B\n");
  });

  it("ends each document in one newline", () => {
    expect(llmsFullTxt(["# A", "# B\n\n"])).toBe("# A\n\n# B\n");
    expect(llmsFullTxt([])).toBe("");
  });
});

describe("llmsPages", () => {
  const page = (path: string, stem: string, meta = {}) => ({
    path,
    stem,
    meta,
  });

  it("orders the pages by navigation order, then path", () => {
    const pages = [
      page("/b", "2.b"),
      page("/a", "1.a"),
      page("/c", "1.a"),
      page("/guide/x", "1.guide/1.x"),
    ];
    expect(llmsPages(on, pages, []).map((p) => p.path)).toEqual([
      "/a",
      "/c",
      "/guide/x",
      "/b",
    ]);
  });

  it("puts a section's index page first among its pages, and the root first", () => {
    const pages = [
      page("/guide/a", "guide/a"),
      page("/guide", "guide/index"),
      page("/guide/z", "guide/z"),
      page("/about", "about"),
      page("/", "index"),
    ];
    expect(llmsPages(on, pages, []).map((p) => p.path)).toEqual([
      "/",
      "/about",
      "/guide",
      "/guide/a",
      "/guide/z",
    ]);
    const numbered = [
      page("/guide/a", "2.guide/1.a"),
      page("/guide", "2.guide/1.index"),
      page("/start", "1.start"),
      page("/", "0.index"),
    ];
    expect(llmsPages(on, numbered, []).map((p) => p.path)).toEqual([
      "/",
      "/start",
      "/guide",
      "/guide/a",
    ]);
  });

  it("leaves out the pages of past site versions", () => {
    const pages = [page("/v1/guide", "v1/guide"), page("/v10", "v10")];
    expect(llmsPages(on, pages, ["v1"]).map((p) => p.path)).toEqual(["/v10"]);
    expect(
      llmsPages(on, [page("/v1/a", "v1/a", { llms: true })], ["v1"]),
    ).toEqual([]);
  });

  it("follows the page's llms key, then unlisted, then the site", () => {
    const pages = [
      page("/listed", "1"),
      page("/unlisted", "2", { unlisted: true }),
      page("/in", "3", { unlisted: true, llms: true }),
      page("/out", "4", { llms: false }),
    ];
    expect(llmsPages(on, pages, []).map((p) => p.path)).toEqual([
      "/listed",
      "/in",
    ]);
    expect(llmsPages(off, pages, []).map((p) => p.path)).toEqual(["/in"]);
  });

  it("reads front matter at the top level too", () => {
    expect(llmsPages(off, [{ path: "/a", llms: true }], [])).toHaveLength(1);
  });

  it("lists nothing in a preview", () => {
    expect(llmsPages(preview, [page("/a", "a", { llms: true })], [])).toEqual(
      [],
    );
  });
});

describe("llmsApis", () => {
  const manifest: ApiManifest = {
    apis: [
      { name: "pkg", title: "Package", versions: null },
      {
        name: "w",
        title: "Widgets",
        versions: {
          latest: "2.0",
          versions: [
            { slug: "2.0", version: "2.0.1", unreleased: false },
            { slug: "1.0", version: "1.0.4", unreleased: false },
          ],
        },
      },
    ],
    sites: { v1: [{ name: "old", title: "Old" }] },
  };

  it("names the index of each API, the latest version of a versioned one", () => {
    expect(llmsApis(on, manifest)).toEqual([
      { title: "Package", path: "/api/pkg" },
      { title: "Widgets", path: "/api/w/2.0/" },
    ]);
  });

  it("follows the site's setting alone", () => {
    expect(llmsApis(off, manifest)).toEqual([]);
    expect(llmsApis(preview, manifest)).toEqual([]);
  });
});

describe("llmsPageEntry", () => {
  const link = (href: string) => `/repo${href}.md`;

  it("links the page through the rewriter", () => {
    expect(
      llmsPageEntry(
        { path: "/guide", title: "Guide", description: "How to" },
        link,
      ),
    ).toEqual({
      title: "Guide",
      href: "/repo/guide.md",
      description: "How to",
    });
  });

  it("escapes a path a Markdown link cannot hold", () => {
    expect(llmsPageEntry({ path: "/a b/ü", title: "A" }, link).href).toBe(
      "/repo/a%20b/%C3%BC.md",
    );
  });

  it("prefers the SEO description, and names an untitled page by its path", () => {
    expect(
      llmsPageEntry(
        {
          path: "/x",
          title: "",
          description: "Plain",
          seo: { description: "Search" },
        },
        link,
      ),
    ).toEqual({ title: "/x", href: "/repo/x.md", description: "Search" });
    expect(
      llmsPageEntry({ path: "/x", title: "X" }, link).description,
    ).toBeUndefined();
  });
});

describe("llmsFiles", () => {
  it("writes llms-full.txt only when a page is listed", () => {
    expect(llmsFiles(true, false)).toEqual(["llms.txt", "llms-full.txt"]);
    expect(llmsFiles(true, true)).toEqual(["llms.txt", "llms-full.txt"]);
    expect(llmsFiles(false, true)).toEqual(["llms.txt"]);
    expect(llmsFiles(false, false)).toEqual([]);
  });
});

describe("linkTarget", () => {
  it("leaves an address as written when it needs no escape", () => {
    for (const address of [
      "https://docs.khws.io/laco/llms.txt",
      "https://example.org/a?b=1&c=2#d",
      "/repo/guide.md",
      "https://example.org/a~b_c-d.e/",
    ]) {
      expect(linkTarget(address)).toBe(address);
    }
  });

  it("encodes what would end the target or is no part of a URL", () => {
    expect(linkTarget('https://x.org/a b/(c)/<d>/e\\f/g`h/i"j/k{l}|m^n')).toBe(
      "https://x.org/a%20b/%28c%29/%3Cd%3E/e%5Cf/g%60h/i%22j/k%7Bl%7D%7Cm%5En",
    );
    expect(linkTarget("https://x.org/a\tb\nc")).toBe("https://x.org/a%09b%0Ac");
    expect(linkTarget("https://x.org/é/😀")).toBe(
      "https://x.org/%C3%A9/%F0%9F%98%80",
    );
  });

  it("does not encode an escape twice", () => {
    expect(linkTarget("https://x.org/a%20b/%C3%A9/c d")).toBe(
      "https://x.org/a%20b/%C3%A9/c%20d",
    );
  });

  it("keeps the brackets of an IPv6 host", () => {
    expect(linkTarget("http://[::1]:8000/a b/")).toBe(
      "http://[::1]:8000/a%20b/",
    );
  });

  it("replaces a lone surrogate instead of throwing", () => {
    expect(linkTarget("https://x.org/a\ud800b")).toBe(
      "https://x.org/a%EF%BF%BDb",
    );
  });
});
