// packages/docyard-theme/remark/markdoc/normalize.test.ts
import { describe, it, expect } from "vitest";
import { isMarkdocFile, normalizeMarkdocFile } from "./normalize";

describe("isMarkdocFile", () => {
  it("returns true for .markdoc", () => {
    expect(isMarkdocFile("content/guide.markdoc")).toBe(true);
  });
  it("returns true for .mdoc", () => {
    expect(isMarkdocFile("content/guide.mdoc")).toBe(true);
  });
  it("returns true for .markdoc.md", () => {
    expect(isMarkdocFile("content/guide.markdoc.md")).toBe(true);
  });
  it("returns false for .md", () => {
    expect(isMarkdocFile("content/guide.md")).toBe(false);
  });
  it("returns false for .qmd", () => {
    expect(isMarkdocFile("content/guide.qmd")).toBe(false);
  });
  it("returns false for undefined", () => {
    expect(isMarkdocFile(undefined)).toBe(false);
  });
});

describe("normalizeMarkdocFile", () => {
  it("rewrites .markdoc id and extension to .md", () => {
    const file = { id: "content/guide.markdoc", extension: ".markdoc" };
    normalizeMarkdocFile(file);
    expect(file.id).toBe("content/guide.md");
    expect(file.extension).toBe(".md");
  });
  it("rewrites .mdoc id and extension to .md", () => {
    const file = { id: "content/guide.mdoc", extension: ".mdoc" };
    normalizeMarkdocFile(file);
    expect(file.id).toBe("content/guide.md");
    expect(file.extension).toBe(".md");
  });
  it("rewrites .markdoc.md id and extension to .md", () => {
    const file = { id: "content/guide.markdoc.md", extension: ".md" };
    normalizeMarkdocFile(file);
    expect(file.id).toBe("content/guide.md");
    expect(file.extension).toBe(".md");
  });
  it("leaves a .md file untouched", () => {
    const file = { id: "content/guide.md", extension: ".md" };
    normalizeMarkdocFile(file);
    expect(file.id).toBe("content/guide.md");
  });
});
