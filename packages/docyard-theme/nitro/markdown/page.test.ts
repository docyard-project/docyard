import { describe, expect, it } from "vitest";
import type { MinimarkChild } from "../../app/utils/leadParagraph";
import { pageToMarkdown, type PageContext, type StoredPage } from "./page";

function context(overrides: Partial<PageContext> = {}): PageContext {
  return {
    path: "/page",
    crossrefs: new Map(),
    bibliographies: new Map(),
    csl: null,
    bibliographyPath: "",
    link: (href) => href,
    familySites: [],
    pages: undefined,
    siteName: "Site",
    repoUrl: "",
    firstPagePath: null,
    authors: { Ada: { name: "Ada" } },
    archived: null,
    ...overrides,
  };
}

function stored(
  path: string,
  body: MinimarkChild[],
  fields: Partial<StoredPage> = {},
): StoredPage {
  return { path, title: "Title", body: { value: body }, ...fields };
}

const OTHER: MinimarkChild[] = [["p", {}, "Other"]];

// The position of each part in the output, which must be increasing.
function positions(out: string, parts: string[]): number[] {
  return parts.map((part) => {
    const at = out.indexOf(part);
    expect(at, part).toBeGreaterThanOrEqual(0);
    return at;
  });
}

function inOrder(out: string, parts: string[]) {
  const at = positions(out, parts);
  expect(at).toEqual([...at].sort((a, b) => a - b));
}

describe("pageToMarkdown", () => {
  it("starts with the title and the description", () => {
    const out = pageToMarkdown(
      stored("/guide", OTHER, { description: "One line" }),
      context(),
    );
    expect(out.startsWith("# Title\n\n> One line\n\nOther")).toBe(true);
  });

  it("titles a page as its HTML header does", () => {
    const seo = {
      description: "One line",
      seo: { title: "SEO title", description: "SEO line" },
    };
    // The page header shows the page title and the SEO description.
    for (const path of ["/guide", "/blog/x", "/legal/terms", "/contact"]) {
      const out = pageToMarkdown(stored(path, OTHER, seo), context());
      expect(out.startsWith("# Title\n\n> SEO line\n"), path).toBe(true);
    }
    // The landing page shows the SEO title.
    expect(
      pageToMarkdown(stored("/", OTHER, seo), context()).startsWith(
        "# SEO title\n",
      ),
    ).toBe(true);
  });

  it("leaves out a description taken from the first paragraph", () => {
    const out = pageToMarkdown(
      stored("/guide", [["p", {}, "Opening"]], { description: "Opening" }),
      context(),
    );
    expect(out).not.toMatch(/^>/m);
    expect(out).toBe("# Title\n\nOpening\n");
  });

  it("writes a notebook's body only", () => {
    const out = pageToMarkdown(
      stored(
        "/notebook",
        [
          ["h1", {}, "Notebook"],
          ["p", {}, "Cell"],
        ],
        { description: "Cell", meta: { notebook: true } },
      ),
      context(),
    );
    expect(out.startsWith("# Notebook\n")).toBe(true);
    expect(out.match(/Notebook/g)).toHaveLength(1);
    expect(out).not.toContain("# Title");
  });

  it("writes a blog post's date, author, and tags", () => {
    const out = pageToMarkdown(
      stored("/blog/x", OTHER, {
        description: "Post",
        meta: { date: "2026-01-02", author: "Ada", tags: ["a", "b"] },
      }),
      context(),
    );
    expect(out).toBe(
      "# Title\n\n> Post\n\n2026-01-02 · Ada · #a #b\n\nOther\n",
    );
    // An inline author, and an author key the site does not list, which the
    // HTML byline leaves out.
    expect(
      pageToMarkdown(
        stored("/blog/x", OTHER, {
          meta: { date: "2026-01-02", author: { name: "Bea" } },
        }),
        context(),
      ),
    ).toContain("2026-01-02 · Bea\n");
    expect(
      pageToMarkdown(
        stored("/blog/x", OTHER, {
          meta: { date: "2026-01-02", author: "nobody" },
        }),
        context(),
      ),
    ).toBe("# Title\n\n2026-01-02\n\nOther\n");
  });

  it("writes a paper", () => {
    const out = pageToMarkdown(
      stored("/papers/p", OTHER, {
        meta: {
          paper: {
            title: "Paper",
            authors: [{ name: "A" }, { name: "B" }],
            venue: "V",
            date: "2025",
            abstract: "Abs",
            links: [{ label: "PDF", to: "/p.pdf" }],
            citation: { bibtex: "@misc{p}" },
          },
        },
      }),
      context({ link: (href) => `@${href}` }),
    );
    // The header (venue and date, title, authors, links), the abstract,
    // the citation, then the body, as the template shows them. The venue
    // and date sit above the title in the HTML, so they come right after
    // the heading.
    expect(out.startsWith("# Paper\n\nV · 2025\n\nA, B\n")).toBe(true);
    expect(out).not.toContain("Title");
    inOrder(out, [
      "# Paper",
      "V · 2025",
      "A, B",
      "- [PDF](@/p.pdf)",
      "## Abstract\n\nAbs",
      "```bibtex\n@misc{p}\n```",
      "Other",
    ]);
  });

  it("writes a paper without paper data as a docs page", () => {
    expect(pageToMarkdown(stored("/papers/p", OTHER), context())).toBe(
      "# Title\n\nOther\n",
    );
  });

  it("writes a legal page's date", () => {
    const out = pageToMarkdown(
      stored("/legal/terms", OTHER, { meta: { lastUpdated: "2026-03-01" } }),
      context(),
    );
    expect(out).toBe("# Title\n\nLast updated: 2026-03-01\n\nOther\n");
  });

  it("writes the about page", () => {
    const out = pageToMarkdown(
      stored("/about", OTHER, {
        description: "Desc",
        meta: {
          hero: { lead: "Lead", links: [{ label: "Join", to: "/join" }] },
          team: [{ name: "Ada", role: "Lead" }],
          timeline: [{ date: "2024", title: "Start", description: "Began." }],
        },
      }),
      context(),
    );
    // The hero's lead stands in for the description, as in the template.
    expect(out).not.toContain("Desc");
    // The template's order: header with the lead and links, team,
    // history, then the body.
    inOrder(out, [
      "# Title",
      "> Lead",
      "- [Join](/join)",
      "## Team",
      "- Ada, Lead",
      "## History",
      "- 2024: Start. Began.",
      "Other",
    ]);
    expect(out).not.toContain("Timeline");
  });

  it("writes the contact page", () => {
    const out = pageToMarkdown(
      stored("/contact", OTHER, {
        meta: {
          contact: {
            email: "a@b.org",
            address: "1 Road",
            hours: "9 to 5",
            links: [{ label: "Chat", to: "https://c" }],
          },
        },
      }),
      context(),
    );
    // The contact card comes before the body, as on the page.
    inOrder(out, [
      "# Title",
      "- Email: <a@b.org>",
      "- Address: 1 Road",
      "- Hours: 9 to 5",
      "- [Chat](https://c)",
      "Other",
    ]);
  });

  // The templates show nothing, or what they can, for template data of
  // another shape; the Markdown leaves such data out rather than failing.
  it("writes pages whose template data has another shape", () => {
    const shapes: [string, Record<string, unknown>][] = [
      [
        "/about",
        {
          hero: { lead: "Lead", links: "x", specs: "x" },
          team: "x",
          timeline: "x",
        },
      ],
      ["/about", { hero: "x", team: { name: "Ada" }, timeline: [null, 3] }],
      [
        "/about",
        {
          team: [null, "Ada", { name: "Grace", links: "x" }, { links: [1] }],
          timeline: [{ title: 5 }, { date: "2024" }],
        },
      ],
      ["/contact", { contact: "x" }],
      ["/contact", { contact: { links: "x", email: 5 } }],
      ["/contact", { contact: { links: [null, "x", { to: 5 }] } }],
      [
        "/",
        {
          hero: { links: "x", specs: "x", terminal: 5, badge: { to: "/b" } },
          features: "x",
        },
      ],
      ["/", { hero: "x", features: [null, "x", { name: 5 }] }],
      ["/", { hero: { image: "x", badge: 5, eyebrow: 5, lead: [] } }],
      ["/papers/p", { type: "paper", paper: { authors: "x", links: "x" } }],
      [
        "/papers/p",
        {
          type: "paper",
          paper: {
            title: 5,
            authors: [null, "Ada", { name: 5 }],
            links: [null],
            citation: { bibtex: 5 },
            abstract: ["x"],
          },
        },
      ],
      ["/papers/p", { type: "paper", paper: { citation: "x" } }],
      ["/blog/p", { type: "blog-post", author: 5, date: 5, tags: "x" }],
    ];
    for (const [path, meta] of shapes) {
      const out = pageToMarkdown(stored(path, OTHER, { meta }), context());
      expect(out, JSON.stringify(meta)).toContain("Other");
      expect(out, JSON.stringify(meta)).not.toContain("undefined");
      expect(out, JSON.stringify(meta)).not.toContain("[object Object]");
    }
  });

  it("keeps the template data of the expected shape beside data of another", () => {
    const out = pageToMarkdown(
      stored("/about", OTHER, {
        meta: {
          team: [null, { name: "Ada", role: "Lead" }],
          timeline: ["x", { date: "2024", title: "Start" }],
        },
      }),
      context(),
    );
    expect(out).toContain("- Ada, Lead");
    expect(out).toContain("- 2024: Start.");
  });

  it("follows the page type set in front matter and in the app config", () => {
    const legal = { meta: { lastUpdated: "2026-03-01" } };
    expect(
      pageToMarkdown(
        stored("/terms", OTHER, {
          ...legal,
          meta: { ...legal.meta, type: "legal" },
        }),
        context(),
      ),
    ).toContain("Last updated: 2026-03-01");
    expect(
      pageToMarkdown(
        stored("/terms", OTHER, legal),
        context({ pages: { "/terms": "legal" } }),
      ),
    ).toContain("Last updated: 2026-03-01");
  });

  it("writes the landing page", () => {
    const out = pageToMarkdown(
      stored("/", OTHER, {
        meta: {
          hero: {
            eyebrow: "E",
            lead: "L",
            links: [{ label: "Go", to: "/g" }],
            terminal: "$ run",
          },
          features: [{ name: "Fast", description: "Very" }],
        },
      }),
      context(),
    );
    inOrder(out, [
      "# Title",
      "E",
      "L",
      "- [Go](/g)",
      "```text\n$ run\n```",
      "- **Fast**: Very",
      "Other",
    ]);

    const fallback = pageToMarkdown(
      stored("/", OTHER, { description: "D", meta: { hero: { lead: "L" } } }),
      context({ firstPagePath: "/guide", repoUrl: "https://r" }),
    );
    expect(fallback).toContain("- [Get started](/guide)");
    expect(fallback).toContain("- [GitHub](https://r)");
    // Without an eyebrow, the site name; the lead is not repeated as a quote.
    expect(fallback.startsWith("# Title\n\nSite\n\nL\n")).toBe(true);
    expect(fallback).not.toContain("> ");

    // Without a hero lead, the description is the lead.
    expect(
      pageToMarkdown(stored("/", OTHER, { description: "D" }), context()),
    ).toBe("# Title\n\nSite\n\nD\n\nOther\n");

    // A landing page without its hero shows only its title.
    expect(
      pageToMarkdown(
        stored("/", OTHER, {
          description: "D",
          meta: { hero: { variant: "none", lead: "L" } },
        }),
        context({ firstPagePath: "/guide" }),
      ),
    ).toBe("# Title\n\nOther\n");
  });

  it("writes a paper at the site root as a paper", () => {
    const out = pageToMarkdown(
      stored("/", OTHER, {
        meta: { type: "paper", paper: { title: "P", abstract: "Abs" } },
      }),
      context(),
    );
    expect(out).toContain("## Abstract\n\nAbs");
  });

  it("names an archived version", () => {
    const out = pageToMarkdown(
      stored("/v1/guide", OTHER, { description: "One line" }),
      context({
        archived: { slug: "v1", latestPath: "/references" },
        link: (href) => (href.startsWith("/") ? `/base${href}` : href),
      }),
    );
    expect(out).toContain(
      "You are viewing archived docs for **v1**. [View latest](/base/references)",
    );
    inOrder(out, ["# Title", "> One line", "You are viewing", "Other"]);

    // In a notebook, the line follows the notebook's own title.
    const notebook = pageToMarkdown(
      stored("/v1/nb", [["h1", {}, "Notebook"], ...OTHER], {
        meta: { notebook: true },
      }),
      context({ archived: { slug: "v1", latestPath: "/" } }),
    );
    expect(
      notebook.startsWith(
        "# Notebook\n\nYou are viewing archived docs for **v1**. [View latest](/)\n",
      ),
    ).toBe(true);
  });
});
