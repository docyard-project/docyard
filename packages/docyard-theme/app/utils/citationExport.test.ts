import { describe, expect, it } from "vitest";
import { toBibtex, toRis } from "./citationExport";
import type { BibEntry } from "../composables/useBibliography";

const entry: BibEntry = {
  key: "doe2026paper",
  type: "inproceedings",
  author: "Doe, Jane and Smith, John",
  title: "A Study of Things",
  booktitle: "Proceedings of NeurIPS",
  year: "2026",
  pages: "1–10",
  doi: "10.1234/neurips.2026",
  url: "https://example.org/paper",
};

describe("toBibtex", () => {
  it("serializes an entry back to BibTeX", () => {
    const out = toBibtex(entry);
    expect(out).toContain("@inproceedings{doe2026paper,");
    expect(out).toContain('author = "Doe, Jane and Smith, John"');
    expect(out).toContain('title = "A Study of Things"');
    expect(out).toContain('booktitle = "Proceedings of NeurIPS"');
    expect(out).toContain('year = "2026"');
    expect(out).toContain('doi = "10.1234/neurips.2026"');
    expect(out.trim().endsWith("}")).toBe(true);
  });

  it("omits undefined fields", () => {
    const out = toBibtex({ key: "k", type: "misc", title: "Just a title" });
    expect(out).not.toContain("author");
    expect(out).toContain('title = "Just a title"');
  });
});

describe("toRis", () => {
  it("serializes an entry to RIS tags", () => {
    const out = toRis(entry);
    expect(out).toContain("TY  - CONF");
    expect(out).toContain("AU  - Doe, Jane");
    expect(out).toContain("AU  - Smith, John");
    expect(out).toContain("TI  - A Study of Things");
    expect(out).toContain("PY  - 2026");
    expect(out).toContain("DO  - 10.1234/neurips.2026");
    expect(out).toContain("SP  - 1");
    expect(out).toContain("EP  - 10");
    expect(out.trim().endsWith("ER  -")).toBe(true);
  });

  it("splits a plain-hyphen page range the same as an en dash", () => {
    const out = toRis({ key: "k", type: "article", pages: "100-120" });
    expect(out).toContain("SP  - 100");
    expect(out).toContain("EP  - 120");
  });

  it("maps journal-article entries to TY  - JOUR", () => {
    const out = toRis({ key: "k", type: "article", title: "T" });
    expect(out).toContain("TY  - JOUR");
  });
});
