import { describe, it, expect } from "vitest";
import {
  apaEntry,
  apaInline,
  chicagoEntry,
  chicagoInline,
  bibliographyBlockPaths,
  citationHref,
  listedCitationKeys,
  DEFAULT_BIBLIOGRAPHY_PATH,
  formatBibEntry,
  formatInlineCite,
  ieeeEntry,
  isNumberedCslStyle,
  mlaEntry,
  mlaInline,
  vancouverEntry,
} from "./csl";
import type { BibEntry } from "./bibtex";

const article: BibEntry = {
  key: "smith2023",
  type: "article",
  author: "Smith, John and Doe, Jane",
  title: "A Study of Things",
  journal: "Journal of Science",
  volume: "12",
  number: "3",
  pages: "100–120",
  year: "2023",
  doi: "10.1234/jos.2023",
};

const single: BibEntry = {
  key: "jones2020",
  type: "article",
  author: "Jones, Alice",
  title: "Single Author Work",
  journal: "Nature",
  volume: "5",
  year: "2020",
};

const threeAuthors: BibEntry = {
  key: "multi2021",
  type: "article",
  author: "Alpha, A and Beta, B and Gamma, G",
  title: "Three Authors",
  journal: "Science",
  year: "2021",
};

const manyAuthors: BibEntry = {
  key: "crowd2022",
  type: "article",
  author: "A, X and B, Y and C, Z and D, W and E, V and F, U and G, T",
  title: "Many Authors",
  journal: "PLOS ONE",
  year: "2022",
};

const inbook: BibEntry = {
  key: "chapter2019",
  type: "inbook",
  author: "Brown, Bob",
  title: "A Chapter",
  booktitle: "Big Book",
  pages: "50–60",
  year: "2019",
  publisher: "Springer",
};

describe("APA", () => {
  it("formats article with two authors", () => {
    const result = apaEntry(article);
    expect(result).toContain("Smith, J.");
    expect(result).toContain("& Doe, J.");
    expect(result).toContain("(2023)");
    expect(result).toContain("A Study of Things");
    expect(result).toContain("Journal of Science");
    expect(result).toContain("12");
    expect(result).toContain("(3)");
    expect(result).toContain("100–120");
    expect(result).toContain("https://doi.org/10.1234/jos.2023");
  });

  it("inline: two authors → (Smith & Doe, 2023)", () => {
    expect(apaInline(article)).toBe("(Smith & Doe, 2023)");
  });

  it("inline: single author → (Jones, 2020)", () => {
    expect(apaInline(single)).toBe("(Jones, 2020)");
  });

  it("inline: 3+ authors → et al.", () => {
    expect(apaInline(threeAuthors)).toBe("(Alpha et al., 2021)");
  });

  it("formats book chapter", () => {
    const result = apaEntry(inbook);
    expect(result).toContain("In *Big Book*");
    expect(result).toContain("pp. 50–60");
  });
});

describe("Chicago author-date", () => {
  it("formats article with two authors", () => {
    const result = chicagoEntry(article);
    expect(result).toContain("Smith, John");
    expect(result).toContain("2023");
    expect(result).toContain('"A Study of Things."');
    expect(result).toContain("Journal of Science");
  });

  it("inline: (Smith and Doe 2023)", () => {
    expect(chicagoInline(article)).toBe("(Smith and Doe 2023)");
  });

  it("inline: single (Jones 2020)", () => {
    expect(chicagoInline(single)).toBe("(Jones 2020)");
  });
});

describe("IEEE", () => {
  it("formats article", () => {
    const result = ieeeEntry(article);
    // The bibliography's label shows the number, so the entry does not.
    expect(result).toMatch(/^J\. Smith/);
    expect(result).toContain("J. Smith");
    expect(result).toContain("J. Doe");
    expect(result).toContain('"A Study of Things,"');
    expect(result).toContain("vol. 12");
    expect(result).toContain("no. 3");
    expect(result).toContain("pp. 100–120");
    expect(result).toContain("2023");
  });

  it("uses et al. for 4+ authors", () => {
    const result = ieeeEntry(manyAuthors);
    expect(result).toContain("et al.");
  });

  it("inline via formatInlineCite returns [N]", () => {
    expect(formatInlineCite(article, "ieee", 3)).toBe("[3]");
  });
});

describe("Vancouver", () => {
  it("formats article", () => {
    const result = vancouverEntry(article);
    expect(result).toMatch(/^Smith J/);
    expect(result).toContain("Smith J");
    expect(result).toContain("Doe J");
    expect(result).toContain("A Study of Things");
    expect(result).toContain("Journal of Science");
    expect(result).toContain("2023");
    expect(result).toContain("12(3)");
    expect(result).toContain("100–120");
  });

  it("truncates after 6 authors with et al", () => {
    const result = vancouverEntry(manyAuthors);
    expect(result).toContain("et al");
  });

  it("inline via formatInlineCite returns [N]", () => {
    expect(formatInlineCite(article, "vancouver", 5)).toBe("[5]");
  });
});

describe("MLA", () => {
  it("formats article", () => {
    const result = mlaEntry(article);
    expect(result).toContain("Smith, John");
    expect(result).toContain("and Jane Doe");
    expect(result).toContain('"A Study of Things."');
    expect(result).toContain("vol. 12");
    expect(result).toContain("no. 3");
    expect(result).toContain("pp. 100–120");
    expect(result).toContain("2023");
  });

  it("inline: (Smith and Doe)", () => {
    expect(mlaInline(article)).toBe("(Smith and Doe)");
  });

  it("inline: single (Jones)", () => {
    expect(mlaInline(single)).toBe("(Jones)");
  });

  it("inline: 3+ → et al.", () => {
    expect(mlaInline(threeAuthors)).toBe("(Alpha et al.)");
  });
});

describe("formatBibEntry dispatch", () => {
  it("null style returns the default format", () => {
    const result = formatBibEntry(article, null);
    expect(result).toContain("Smith, John and Doe, Jane");
    expect(result).toContain('"A Study of Things."');
  });

  it("apa style dispatches correctly", () => {
    expect(formatBibEntry(article, "apa")).toContain("Smith, J.");
  });

  it("ieee style dispatches without a number", () => {
    expect(formatBibEntry(article, "ieee")).toBe(ieeeEntry(article));
    expect(formatBibEntry(article, "vancouver")).toBe(vancouverEntry(article));
  });
});

describe("numbered styles", () => {
  it("numbers IEEE and Vancouver only", () => {
    expect(isNumberedCslStyle("ieee")).toBe(true);
    expect(isNumberedCslStyle("vancouver")).toBe(true);
    for (const style of ["apa", "chicago", "mla", null, undefined] as const) {
      expect(isNumberedCslStyle(style)).toBe(false);
    }
  });

  it("reads citations from /references.bib by default", () => {
    expect(DEFAULT_BIBLIOGRAPHY_PATH).toBe("/references.bib");
  });
});

describe("formatInlineCite dispatch", () => {
  it("null style returns [key]", () => {
    expect(formatInlineCite(article, null, 1)).toBe("[smith2023]");
  });

  it("apa returns (Last, Year)", () => {
    expect(formatInlineCite(article, "apa", 1)).toBe("(Smith & Doe, 2023)");
  });

  it("chicago returns (Last Year)", () => {
    expect(formatInlineCite(article, "chicago", 1)).toBe(
      "(Smith and Doe 2023)",
    );
  });

  it("mla returns (Last)", () => {
    expect(formatInlineCite(article, "mla", 1)).toBe("(Smith and Doe)");
  });
});

describe("missing-field fallbacks", () => {
  const minimal: BibEntry = { key: "anon2000", type: "misc" };

  it("APA entry with no fields produces non-empty string", () => {
    const result = apaEntry(minimal);
    expect(result).toContain("[Author unknown]");
  });

  it("APA inline with no author/year uses fallback", () => {
    expect(apaInline(minimal)).toBe("(?, n.d.)");
  });

  it("Chicago inline with no author/year uses fallback", () => {
    expect(chicagoInline(minimal)).toBe("(? n.d.)");
  });

  it("MLA inline with no author returns (?)", () => {
    expect(mlaInline(minimal)).toBe("(?)");
  });

  it("IEEE and Vancouver entries with no fields are empty", () => {
    expect(ieeeEntry(minimal)).toBe("");
    expect(vancouverEntry(minimal)).toBe("");
  });

  it("institution-only Chicago entry includes institution", () => {
    const e: BibEntry = {
      key: "tr2020",
      type: "techreport",
      author: "Doe, Jane",
      title: "Tech Report",
      institution: "MIT",
      year: "2020",
    };
    expect(chicagoEntry(e)).toContain("MIT");
  });
});

describe("citationHref", () => {
  // A page that lists its own entries (a bibliography or full bibliography
  // block) links each citation to a same-page anchor.
  it("links to a same-page anchor when the page lists its entries", () => {
    expect(citationHref("", "vaswani2017", true)).toBe("#ref-vaswani2017");
  });

  // Without a block and without a references page, `#ref-<key>` would have
  // no target, so the citation is a plain label.
  it("gives no link when nothing lists the entry", () => {
    expect(citationHref("", "vaswani2017", false)).toBeNull();
  });

  it("prefixes a configured bibliography page", () => {
    expect(citationHref("/references", "vaswani2017", false)).toBe(
      "/references#ref-vaswani2017",
    );
    expect(citationHref("/references", "vaswani2017", true)).toBe(
      "/references#ref-vaswani2017",
    );
  });

  it("supports a nested bibliography route", () => {
    expect(citationHref("/docs/authoring/citations", "knuth1984", false)).toBe(
      "/docs/authoring/citations#ref-knuth1984",
    );
  });

  it("does not double the separator on a trailing slash", () => {
    expect(citationHref("/references/", "a", false)).toBe("/references#ref-a");
  });

  // Keys may contain hyphens and underscores (documented in the authoring
  // guide); they must survive into the anchor untouched so they match the
  // id="ref-<key>" the bibliography components render.
  it("preserves hyphens and underscores in keys", () => {
    expect(citationHref("", "van-der-waals_2020", true)).toBe(
      "#ref-van-der-waals_2020",
    );
  });
});

describe("listedCitationKeys", () => {
  it("collects the keys of every loaded bibliography", () => {
    expect([
      ...listedCitationKeys([
        [{ key: "a", type: "misc" }],
        undefined,
        null,
        [
          { key: "b", type: "misc" },
          { key: "a", type: "misc" },
        ],
      ]),
    ]).toEqual(["a", "b"]);
    expect(listedCitationKeys([]).size).toBe(0);
  });
});

describe("bibliographyBlockPaths", () => {
  it("lists the file of each bibliography block in a body", () => {
    expect(
      bibliographyBlockPaths([
        ["p", {}, ["docyard-cite", { bib: "a" }]],
        ["div", {}, ["bibliography", { path: "/other.bib" }]],
        ["full-bibliography", {}],
      ]),
    ).toEqual(["/other.bib", DEFAULT_BIBLIOGRAPHY_PATH]);
    expect(
      bibliographyBlockPaths([["p", {}, ["docyard-cite", { bib: "a" }]]]),
    ).toEqual([]);
  });
});
