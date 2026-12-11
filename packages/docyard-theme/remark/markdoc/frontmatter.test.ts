// packages/docyard-theme/remark/markdoc/frontmatter.test.ts
import { describe, it, expect } from "vitest";
import { extractFrontmatter } from "./frontmatter";

describe("extractFrontmatter", () => {
  it("returns original body and empty frontmatter when no header", () => {
    const src = "# Hello\n\nWorld\n";
    const result = extractFrontmatter(src);
    expect(result.body).toBe(src);
    expect(result.raw).toBe("");
    expect(result.frontmatter).toEqual({});
  });

  it("strips the YAML block and returns the body without it", () => {
    const src = "---\ntitle: Hello\n---\n# Body\n";
    const result = extractFrontmatter(src);
    expect(result.body).toBe("# Body\n");
    expect(result.raw).toBe("---\ntitle: Hello\n---");
  });

  it("parses a string value (unquoted)", () => {
    const src = "---\ntitle: My Doc\n---\nbody";
    expect(extractFrontmatter(src).frontmatter).toEqual({ title: "My Doc" });
  });

  it("parses a double-quoted string value", () => {
    const src = '---\ntitle: "My Doc"\n---\nbody';
    expect(extractFrontmatter(src).frontmatter).toEqual({ title: "My Doc" });
  });

  it("parses a single-quoted string value", () => {
    const src = "---\ntitle: 'My Doc'\n---\nbody";
    expect(extractFrontmatter(src).frontmatter).toEqual({ title: "My Doc" });
  });

  it("parses true and false booleans", () => {
    const src = "---\ndraft: true\npublished: false\n---\nbody";
    const fm = extractFrontmatter(src).frontmatter;
    expect(fm.draft).toBe(true);
    expect(fm.published).toBe(false);
  });

  it("parses integer and float numbers", () => {
    const src = "---\nversion: 2\nweight: 1.5\n---\nbody";
    const fm = extractFrontmatter(src).frontmatter;
    expect(fm.version).toBe(2);
    expect(fm.weight).toBe(1.5);
  });

  it("ignores indented lines (not top-level keys)", () => {
    const src = "---\ntitle: Hello\n  nested: ignored\n---\nbody";
    expect(extractFrontmatter(src).frontmatter).toEqual({ title: "Hello" });
  });

  it("returns body unchanged and empty frontmatter when closing --- is missing", () => {
    const src = "---\ntitle: Hello\nbody without close";
    const result = extractFrontmatter(src);
    expect(result.body).toBe(src);
    expect(result.frontmatter).toEqual({});
  });
});
