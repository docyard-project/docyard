import { describe, it, expect } from "vitest";
import { normalizeQmdFile, stripQuartoMeta } from "./qmd";

describe("normalizeQmdFile", () => {
  it("rewrites a .qmd id and extension to .md", () => {
    const file = { id: "content:docs/intro.qmd", extension: ".qmd" };
    normalizeQmdFile(file);
    expect(file).toEqual({ id: "content:docs/intro.md", extension: ".md" });
  });

  it("leaves .md files unchanged", () => {
    const file = { id: "content:docs/intro.md", extension: ".md" };
    normalizeQmdFile(file);
    expect(file).toEqual({ id: "content:docs/intro.md", extension: ".md" });
  });

  it("only rewrites the trailing extension", () => {
    const file = { id: "content:docs/a.qmd.notes.qmd", extension: ".qmd" };
    normalizeQmdFile(file);
    expect(file.id).toBe("content:docs/a.qmd.notes.md");
  });

  it("tolerates a missing extension field", () => {
    const file: { id: string; extension?: string } = {
      id: "content:docs/x.qmd",
    };
    normalizeQmdFile(file);
    expect(file.id).toBe("content:docs/x.md");
    expect(file.extension).toBe(".md");
  });
});

describe("stripQuartoMeta", () => {
  it("removes format and execute from parsed content", () => {
    const content = {
      title: "T",
      format: { html: {} },
      execute: { echo: false },
      meta: {},
    };
    stripQuartoMeta(content);
    expect(content).toEqual({ title: "T", meta: {} });
  });

  it("removes format and execute when nested under meta", () => {
    const content = { title: "T", meta: { format: "html", execute: true } };
    stripQuartoMeta(content);
    expect(content).toEqual({ title: "T", meta: {} });
  });

  it("leaves ordinary keys untouched", () => {
    const content = { title: "T", date: "2026-01-01", meta: {} };
    stripQuartoMeta(content);
    expect(content).toEqual({ title: "T", date: "2026-01-01", meta: {} });
  });
});
