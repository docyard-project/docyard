import { afterEach, describe, expect, it, vi } from "vitest";
import { resolvePageType } from "./pageType";

describe("resolvePageType", () => {
  it("resolves the root path to homepage", () => {
    expect(resolvePageType("/")).toBe("homepage");
  });

  it("defaults an ordinary docs page to docs", () => {
    expect(resolvePageType("/getting-started")).toBe("docs");
    expect(resolvePageType("/authoring/callouts")).toBe("docs");
  });

  it("does not let convention matching hijack an unrelated page", () => {
    // A docs page that happens to be *about* blogging, living outside /blog/,
    // must not be swept into the blog-post template.
    expect(resolvePageType("/blog-roundup")).toBe("docs");
    expect(resolvePageType("/about-face")).toBe("docs");
  });

  it("matches /about and /contact exactly", () => {
    expect(resolvePageType("/about")).toBe("about");
    expect(resolvePageType("/contact")).toBe("contact");
  });

  it("matches /legal/, /blog/, /papers/ by prefix", () => {
    expect(resolvePageType("/legal/privacy")).toBe("legal");
    expect(resolvePageType("/blog/my-post")).toBe("blog-post");
    expect(resolvePageType("/papers/my-paper")).toBe("paper");
  });

  it("lets explicit frontmatter override any path", () => {
    expect(resolvePageType("/getting-started", "paper")).toBe("paper");
    expect(resolvePageType("/", "paper")).toBe("paper");
  });

  it("lets a config path map override convention but not frontmatter", () => {
    expect(resolvePageType("/team", undefined, { "/team": "about" })).toBe(
      "about",
    );
    expect(resolvePageType("/team", "docs", { "/team": "about" })).toBe("docs");
  });

  it("lets a config path map override an active path convention, not just the default", () => {
    expect(resolvePageType("/blog/x", undefined, { "/blog/x": "docs" })).toBe(
      "docs",
    );
  });

  describe("with an invalid frontmatter type", () => {
    afterEach(() => vi.restoreAllMocks());

    it("warns and falls back to config/convention resolution instead of trusting the typo", () => {
      const warn = vi.spyOn(console, "warn").mockImplementation(() => {});
      expect(resolvePageType("/blog/my-post", "papre")).toBe("blog-post");
      expect(warn).toHaveBeenCalledOnce();
    });
  });
});
