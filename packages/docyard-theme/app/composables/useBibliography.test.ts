import { describe, expect, it } from "vitest";
import { parseBibTeX } from "./useBibliography";

describe("parseBibTeX", () => {
  it("parses a single entry with the common fields", () => {
    const [entry] = parseBibTeX(`
      @article{smith2023,
        author = "Smith, John and Doe, Jane",
        title = "A Study of Things",
        journal = "Journal of Science",
        volume = "12",
        number = "3",
        pages = "100--120",
        year = "2023",
        doi = "10.1234/jos.2023"
      }
    `);
    expect(entry).toMatchObject({
      key: "smith2023",
      type: "article",
      author: "Smith, John and Doe, Jane",
      title: "A Study of Things",
      journal: "Journal of Science",
      volume: "12",
      number: "3",
      year: "2023",
      doi: "10.1234/jos.2023",
    });
    expect(entry!.pages).toBe("100–120");
  });

  it("does not truncate titles with brace-protected acronyms", () => {
    const [entry] = parseBibTeX(`
      @inproceedings{devlin2019bert,
        title = {{BERT}: Pre-training of Deep Bidirectional Transformers},
        booktitle = "Proceedings of NAACL",
        year = "2019"
      }
    `);
    expect(entry!.title).toBe(
      "BERT: Pre-training of Deep Bidirectional Transformers",
    );
    expect(entry!.booktitle).toBe("Proceedings of NAACL");
  });

  it("does not confuse booktitle with title when both are present", () => {
    const [entry] = parseBibTeX(`
      @inproceedings{doe2026paper,
        booktitle = "Proceedings of NeurIPS",
        title = "A Study of Things"
      }
    `);
    expect(entry!.title).toBe("A Study of Things");
    expect(entry!.booktitle).toBe("Proceedings of NeurIPS");
  });

  it("parses publisher, institution, edition, and note", () => {
    const [entry] = parseBibTeX(`
      @book{doe2020,
        title = "A Book",
        publisher = "Fixture Press",
        institution = "Fixture Institute",
        edition = "2nd",
        note = "A note"
      }
    `);
    expect(entry).toMatchObject({
      publisher: "Fixture Press",
      institution: "Fixture Institute",
      edition: "2nd",
      note: "A note",
    });
  });
});
