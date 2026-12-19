import { describe, expect, it } from "vitest";
import { blogListing, papersListing } from "./listings";

const link = (href: string) => `${href}.md`;

describe("blogListing", () => {
  it("lists posts newest first", () => {
    const out = blogListing(
      [
        {
          path: "/blog/old",
          title: "Old",
          description: "Before.",
          meta: { date: "2025-01-01" },
        },
        { path: "/blog/undated", title: "Undated" },
        {
          path: "/blog/new",
          title: "New",
          description: "After.",
          meta: { date: "2026-01-01" },
        },
      ],
      link,
    );
    expect(out).toBe(
      "# Blog\n\n" +
        "- [New](/blog/new.md): 2026-01-01. After.\n" +
        "- [Old](/blog/old.md): 2025-01-01. Before.\n" +
        "- [Undated](/blog/undated.md)\n",
    );
  });

  it("says when there are no posts, as the HTML does", () => {
    expect(blogListing([], link)).toBe("# Blog\n\nNo posts yet.\n");
  });
});

describe("papersListing", () => {
  it("lists papers", () => {
    const out = papersListing(
      [
        {
          path: "/papers/a",
          title: "Page A",
          meta: {
            paper: {
              title: "Paper A",
              authors: [{ name: "A" }, { name: "B" }],
              venue: "V",
              date: "2024",
            },
          },
        },
        {
          path: "/papers/b",
          title: "Page B",
          meta: { paper: { title: "Paper B", venue: "W", date: "2025" } },
        },
        { path: "/papers/c", title: "Page C" },
      ],
      link,
    );
    expect(out).toBe(
      "# Papers\n\n" +
        "- [Paper B](/papers/b.md): W, 2025.\n" +
        "- [Paper A](/papers/a.md): A, B. V, 2024.\n" +
        "- [Page C](/papers/c.md)\n",
    );
  });

  // The HTML listing shows what it can of paper data of another shape.
  it("lists papers whose data has another shape", () => {
    const out = papersListing(
      [
        {
          path: "/papers/a",
          title: "A",
          meta: { paper: { authors: "x", date: 2024 } },
        },
        {
          path: "/papers/b",
          title: "B",
          meta: {
            paper: {
              authors: [null, "x", { name: "Ada" }],
              title: 5,
              venue: [],
            },
          },
        },
      ],
      link,
    );
    expect(out).toContain("[5](/papers/b.md): Ada.");
    expect(out).toContain("[A](/papers/a.md): 2024.");
    expect(out).not.toContain("undefined");
  });

  it("says when there are no papers, as the HTML does", () => {
    expect(papersListing([], link)).toBe("# Papers\n\nNo papers yet.\n");
  });
});
