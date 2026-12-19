import { describe, expect, it } from "vitest";
import {
  flatFrontmatter,
  invalidPageKeys,
  markdownSettings,
  pageFlag,
} from "./settings";

describe("markdownSettings", () => {
  it("turns everything on by default", () => {
    expect(markdownSettings({})).toEqual({
      pages: true,
      llms: true,
      pageActions: true,
      preview: false,
      origin: "",
      familyLlms: [],
    });
  });

  it("reads the command's switches", () => {
    expect(markdownSettings({ DOCYARD_MARKDOWN_PAGES: "0" }).pages).toBe(false);
    expect(markdownSettings({ DOCYARD_LLMS: "0" }).llms).toBe(false);
    expect(markdownSettings({ DOCYARD_PAGE_ACTIONS: "0" }).pageActions).toBe(
      false,
    );
    expect(markdownSettings({ DOCYARD_MARKDOWN_PAGES: "1" }).pages).toBe(true);
  });

  it("knows a preview build", () => {
    expect(markdownSettings({ DOCYARD_UNLISTED: "1" })).toEqual({
      pages: true,
      llms: true,
      pageActions: true,
      preview: true,
      origin: "",
      familyLlms: [],
    });
  });

  it("reads the links to the family's LLM files", () => {
    const links = [
      { label: "Laco", url: "https://docs.khws.io/laco/llms.txt" },
      { label: "Expath", url: "https://docs.khws.io/expath/llms.txt" },
    ];
    expect(
      markdownSettings({ DOCYARD_FAMILY_LLMS: JSON.stringify(links) })
        .familyLlms,
    ).toEqual(links);
    for (const value of [
      undefined,
      "",
      "[]",
      "not json",
      '{"a":1}',
      "[1]",
      '[{"label":"A"}]',
    ]) {
      expect(
        markdownSettings({ DOCYARD_FAMILY_LLMS: value }).familyLlms,
        String(value),
      ).toEqual([]);
    }
  });

  it("keeps the origin without a slash", () => {
    expect(
      markdownSettings({ NUXT_PUBLIC_SITE_URL: "https://example.org/" }).origin,
    ).toBe("https://example.org");
    expect(
      markdownSettings({ NUXT_PUBLIC_SITE_URL: "https://example.org" }).origin,
    ).toBe("https://example.org");
  });
});

describe("pageFlag", () => {
  const on = markdownSettings({});
  const off = markdownSettings({
    DOCYARD_MARKDOWN_PAGES: "0",
    DOCYARD_LLMS: "0",
  });
  const preview = markdownSettings({ DOCYARD_UNLISTED: "1" });

  it("lets a page override the site", () => {
    expect(pageFlag(on, { markdown: false }, "markdown")).toBe(false);
    expect(pageFlag(off, { markdown: true }, "markdown")).toBe(true);
    expect(pageFlag(on, {}, "markdown")).toBe(true);
    expect(pageFlag(off, undefined, "llms")).toBe(false);
    expect(pageFlag(on, { page_actions: false }, "page_actions")).toBe(false);
  });

  it("leaves an unlisted page out, of the LLM files unless it opts in", () => {
    expect(pageFlag(on, { unlisted: true }, "markdown")).toBe(false);
    expect(pageFlag(on, { unlisted: true }, "llms")).toBe(false);
    expect(pageFlag(on, { unlisted: true, llms: true }, "llms")).toBe(true);
    // The build rejects this page (unlistedWithMarkdown); it has no Markdown.
    expect(pageFlag(on, { unlisted: true, markdown: true }, "markdown")).toBe(
      false,
    );
    expect(pageFlag(on, { unlisted: true }, "page_actions")).toBe(true);
    expect(pageFlag(on, { unlisted: "yes" }, "markdown")).toBe(true);
  });

  it("publishes neither in a preview", () => {
    expect(pageFlag(preview, { markdown: true }, "markdown")).toBe(false);
    expect(pageFlag(preview, { llms: true }, "llms")).toBe(false);
    expect(pageFlag(preview, {}, "page_actions")).toBe(true);
  });

  it("ignores a value that is not a boolean", () => {
    expect(pageFlag(on, { markdown: "no" }, "markdown")).toBe(true);
    expect(pageFlag(off, { llms: 1 }, "llms")).toBe(false);
    expect(pageFlag(on, null, "page_actions")).toBe(true);
  });
});

describe("invalidPageKeys", () => {
  it("names keys that are not booleans", () => {
    expect(
      invalidPageKeys({ markdown: "no", llms: true, page_actions: 0 }),
    ).toEqual(["markdown", "page_actions"]);
  });

  it("names them in a fixed order and skips keys that are absent", () => {
    expect(invalidPageKeys({ page_actions: "x", llms: "y" })).toEqual([
      "llms",
      "page_actions",
    ]);
    expect(invalidPageKeys({ title: "T" })).toEqual([]);
  });

  it("names a key set to nothing", () => {
    expect(invalidPageKeys({ markdown: null })).toEqual(["markdown"]);
  });
});

describe("flatFrontmatter", () => {
  it("reads front matter from meta", () => {
    const flat = flatFrontmatter({ title: "T", meta: { markdown: false } });
    expect(flat.markdown).toBe(false);
    expect(flat.title).toBe("T");
  });

  it("lets meta win over the top level", () => {
    expect(flatFrontmatter({ llms: true, meta: { llms: false } }).llms).toBe(
      false,
    );
  });

  it("reads a missing page as empty", () => {
    expect(flatFrontmatter(null)).toEqual({});
    expect(flatFrontmatter(undefined)).toEqual({});
  });

  it("ignores a meta that is not a record", () => {
    expect(flatFrontmatter({ title: "T", meta: "ab" })).toEqual({
      title: "T",
      meta: "ab",
    });
  });
});
